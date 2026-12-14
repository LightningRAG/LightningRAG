package initialize

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LightningRAG/LightningRAG/server/config"
	"github.com/LightningRAG/LightningRAG/server/global"
	"github.com/LightningRAG/LightningRAG/server/mcp/client"
	"github.com/LightningRAG/LightningRAG/server/model/system"
	"github.com/LightningRAG/LightningRAG/server/model/system/request"
	"github.com/LightningRAG/LightningRAG/server/utils"
	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func setupMcpAuthTest(t *testing.T) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	oldDB, oldLog, oldCfg, oldCache := global.LRAG_DB, global.LRAG_LOG, global.LRAG_CONFIG, global.BlackCache
	t.Cleanup(func() {
		global.LRAG_DB, global.LRAG_LOG, global.LRAG_CONFIG, global.BlackCache = oldDB, oldLog, oldCfg, oldCache
		utils.ResetCasbinEnforcer()
	})

	db, err := gorm.Open(sqlite.Open("file:"+t.TempDir()+"/test.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := db.DB(); err == nil {
		t.Cleanup(func() { _ = sqlDB.Close() })
	}
	if err := db.AutoMigrate(&system.SysApi{}, &system.SysIgnoreApi{}, &adapter.CasbinRule{}); err != nil {
		t.Fatal(err)
	}
	global.LRAG_DB = db
	global.LRAG_LOG = zap.NewNop()
	global.BlackCache = local_cache.NewCache()
	global.LRAG_CONFIG.JWT = config.JWT{SigningKey: "unit-test", ExpiresTime: "1h", BufferTime: "1m", Issuer: "test"}
	global.LRAG_CONFIG.MCP = config.MCP{Name: "test-mcp", Version: "v1", SSEPath: "/sse", MessagePath: "/message"}
	utils.ResetCasbinEnforcer()

	// An existing database: llmAuto is still marked as ignored and no rule exists yet. The second call must change nothing.
	if err := db.Create(&system.SysIgnoreApi{Method: "POST", Path: "/autoCode/llmAuto"}).Error; err != nil {
		t.Fatal(err)
	}
	EnsureAutoCodeAccess()
	EnsureAutoCodeAccess()

	r := gin.New()
	mountMcp(r, McpRun())
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func tokenFor(t *testing.T, authorityID uint) string {
	t.Helper()
	j := utils.NewJWT()
	token, err := j.CreateToken(j.CreateClaims(request.BaseClaims{ID: 1, Username: "test", AuthorityId: authorityID}))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestMcpRequiresLogin(t *testing.T) {
	srv := setupMcpAuthTest(t)
	for _, tc := range []struct{ method, path string }{{http.MethodGet, "/sse"}, {http.MethodPost, "/message"}} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, _ := http.NewRequestWithContext(ctx, tc.method, srv.URL+tc.path, strings.NewReader("{}"))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		cancel()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s without a token: got %d, want 401", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func TestMcpRequiresCasbinRule(t *testing.T) {
	srv := setupMcpAuthTest(t)
	for _, tc := range []struct{ method, path string }{{http.MethodGet, "/sse"}, {http.MethodPost, "/message"}} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, _ := http.NewRequestWithContext(ctx, tc.method, srv.URL+tc.path, strings.NewReader("{}"))
		req.Header.Set("x-token", tokenFor(t, 9528))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		// CasbinHandler answers 200 with a JSON error body
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s %s as role 9528: got content type %q, want the JSON refusal", tc.method, tc.path, ct)
		}
		_ = resp.Body.Close()
		cancel()
	}
}

func TestMcpWorksForSuperAdmin(t *testing.T) {
	srv := setupMcpAuthTest(t)
	c, err := client.NewClient(srv.URL+"/sse", "test", "v1", "test-mcp", tokenFor(t, 888))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	list, err := c.ListTools(context.Background(), mcp.ListToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) == 0 {
		t.Error("no tools listed")
	}
}

func TestEnsureAutoCodeAccess(t *testing.T) {
	setupMcpAuthTest(t)
	var ignored, apis, rules int64
	global.LRAG_DB.Unscoped().Model(&system.SysIgnoreApi{}).Count(&ignored)
	global.LRAG_DB.Model(&system.SysApi{}).Count(&apis)
	global.LRAG_DB.Model(&adapter.CasbinRule{}).Count(&rules)
	if ignored != 0 || apis != 6 || rules != 6 {
		t.Errorf("ignored=%d apis=%d rules=%d, want 0, 6, 6", ignored, apis, rules)
	}
	e := utils.GetCasbin()
	for _, api := range autoCodeApis() {
		if ok, _ := e.Enforce("888", api.Path, api.Method); !ok {
			t.Errorf("888 cannot use %s %s", api.Method, api.Path)
		}
		if ok, _ := e.Enforce("9528", api.Path, api.Method); ok {
			t.Errorf("9528 can use %s %s without a rule", api.Method, api.Path)
		}
	}
}
