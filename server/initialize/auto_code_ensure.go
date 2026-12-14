package initialize

import (
	"github.com/LightningRAG/LightningRAG/server/global"
	"github.com/LightningRAG/LightningRAG/server/model/system"
	adapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
)

// autoCodeApis 返回需要登录与 Casbin 授权的代码生成器接口，以及挂载在主路由上的 MCP 接口（路径取自配置）
func autoCodeApis() []system.SysApi {
	apis := []system.SysApi{
		{ApiGroup: "Code generator", Method: "POST", Path: "/autoCode/llmAuto", Description: "AI-assisted code generation"},
		{ApiGroup: "Code generator", Method: "POST", Path: "/autoCode/initMenu", Description: "Sync plugin menus"},
		{ApiGroup: "Code generator", Method: "POST", Path: "/autoCode/initAPI", Description: "Sync plugin APIs"},
		{ApiGroup: "Code generator", Method: "POST", Path: "/autoCode/initDictionary", Description: "Sync plugin dictionaries"},
	}
	if mcp := global.LRAG_CONFIG.MCP; !mcp.Separate {
		apis = append(apis,
			system.SysApi{ApiGroup: "MCP", Method: "GET", Path: mcp.SSEPath, Description: "MCP SSE connection"},
			system.SysApi{ApiGroup: "MCP", Method: "POST", Path: mcp.MessagePath, Description: "MCP messages"},
		)
	}
	return apis
}

// EnsureAutoCodeAccess 确保上述接口已写入 sys_apis，并授权给超级管理员(888)。其他角色可在角色管理中授权。
func EnsureAutoCodeAccess() {
	if global.LRAG_DB == nil {
		return
	}
	// llmAuto 曾是公开接口，历史库中被标记为忽略
	if err := global.LRAG_DB.Unscoped().Where("path = ? AND method = ?", "/autoCode/llmAuto", "POST").
		Delete(&system.SysIgnoreApi{}).Error; err != nil {
		global.LRAG_LOG.Warn("EnsureAutoCodeAccess: delete ignored api failed", zap.Error(err))
	}
	for _, api := range autoCodeApis() {
		rule := adapter.CasbinRule{Ptype: "p", V0: "888", V1: api.Path, V2: api.Method}
		if err := global.LRAG_DB.Where("path = ? AND method = ?", api.Path, api.Method).
			FirstOrCreate(&api).Error; err != nil {
			global.LRAG_LOG.Warn("EnsureAutoCodeAccess: create api failed", zap.String("path", api.Path), zap.Error(err))
		}
		if err := global.LRAG_DB.
			Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", rule.Ptype, rule.V0, rule.V1, rule.V2).
			FirstOrCreate(&rule).Error; err != nil {
			global.LRAG_LOG.Error("EnsureAutoCodeAccess: create rule failed", zap.String("path", rule.V1), zap.Error(err))
		}
	}
}
