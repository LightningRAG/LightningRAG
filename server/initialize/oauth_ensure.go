package initialize

import (
	"errors"
	"strconv"

	"github.com/LightningRAG/LightningRAG/server/global"
	"github.com/LightningRAG/LightningRAG/server/model/system"
	"github.com/LightningRAG/LightningRAG/server/utils"
	adapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// oauthApis 与 source/system/api.go 中 OAuth 条目一致，供已有库补全 sys_apis
var oauthApis = []system.SysApi{
	{ApiGroup: "OAuth provider", Method: "POST", Path: "/sysOAuthProvider/createOAuthProvider", Description: "Create OAuth provider"},
	{ApiGroup: "OAuth provider", Method: "DELETE", Path: "/sysOAuthProvider/deleteOAuthProvider", Description: "Delete OAuth provider"},
	{ApiGroup: "OAuth provider", Method: "DELETE", Path: "/sysOAuthProvider/deleteOAuthProviderByIds", Description: "Batch delete OAuth providers"},
	{ApiGroup: "OAuth provider", Method: "PUT", Path: "/sysOAuthProvider/updateOAuthProvider", Description: "Update OAuth provider"},
	{ApiGroup: "OAuth provider", Method: "GET", Path: "/sysOAuthProvider/findOAuthProvider", Description: "Get OAuth provider by ID"},
	{ApiGroup: "OAuth provider", Method: "GET", Path: "/sysOAuthProvider/getOAuthProviderList", Description: "OAuth provider list"},
	{ApiGroup: "OAuth provider", Method: "GET", Path: "/sysOAuthProvider/getRegisteredOAuthKinds", Description: "Registered OAuth kinds"},
	{ApiGroup: "OAuth setting", Method: "GET", Path: "/sysOAuthSetting/getOAuthSetting", Description: "Get OAuth global settings"},
	{ApiGroup: "OAuth setting", Method: "PUT", Path: "/sysOAuthSetting/updateOAuthSetting", Description: "Update OAuth global settings"},
}

// oauthCasbinRules 与 source/system/casbin.go 中 OAuth 策略一致，并补全测试角色 9528（其菜单含系统工具子项时应对应 API 权限）
var oauthCasbinRules = []adapter.CasbinRule{
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/createOAuthProvider", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/deleteOAuthProvider", V2: "DELETE"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/deleteOAuthProviderByIds", V2: "DELETE"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/updateOAuthProvider", V2: "PUT"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/findOAuthProvider", V2: "GET"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/getOAuthProviderList", V2: "GET"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthProvider/getRegisteredOAuthKinds", V2: "GET"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthSetting/getOAuthSetting", V2: "GET"},
	{Ptype: "p", V0: "888", V1: "/sysOAuthSetting/updateOAuthSetting", V2: "PUT"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/createOAuthProvider", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/deleteOAuthProvider", V2: "DELETE"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/deleteOAuthProviderByIds", V2: "DELETE"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/updateOAuthProvider", V2: "PUT"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/findOAuthProvider", V2: "GET"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/getOAuthProviderList", V2: "GET"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthProvider/getRegisteredOAuthKinds", V2: "GET"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthSetting/getOAuthSetting", V2: "GET"},
	{Ptype: "p", V0: "9528", V1: "/sysOAuthSetting/updateOAuthSetting", V2: "PUT"},
}

// EnsureOAuthApis 确保 OAuth 管理 API 已写入 sys_apis（已有库未跑过含 OAuth 的 init 时补齐）
func EnsureOAuthApis() {
	if global.LRAG_DB == nil {
		return
	}
	for _, api := range oauthApis {
		apiCopy := api
		if err := global.LRAG_DB.Where("path = ? AND method = ?", apiCopy.Path, apiCopy.Method).
			FirstOrCreate(&apiCopy).Error; err != nil {
			global.LRAG_LOG.Warn("EnsureOAuthApis: FirstOrCreate failed",
				zap.String("path", apiCopy.Path),
				zap.String("method", apiCopy.Method),
				zap.Error(err))
		}
	}
}

// EnsureOAuthCasbin 确保 OAuth 相关 Casbin 规则存在（888 与 9528）
func EnsureOAuthCasbin() {
	if global.LRAG_DB == nil {
		return
	}
	deduplicateCasbinRules()
	for _, rule := range oauthCasbinRules {
		ruleCopy := rule
		if err := global.LRAG_DB.
			Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", rule.Ptype, rule.V0, rule.V1, rule.V2).
			FirstOrCreate(&ruleCopy).Error; err != nil {
			global.LRAG_LOG.Error("EnsureOAuthCasbin: create rule failed", zap.String("path", rule.V1), zap.Error(err))
		}
	}
}

// EnsureOAuthQuickLoginMenu 确保「第三方快捷登录」菜单挂在系统工具下、组件路径正确，并关联超级管理员(888)；测试角色(9528)若存在则一并关联。
// 解决：代码已合并但历史库未插入菜单、或菜单仍挂在超级管理员下、或 component 仍为旧路径。
func EnsureOAuthQuickLoginMenu() {
	if global.LRAG_DB == nil {
		return
	}
	db := global.LRAG_DB
	deduplicateAuthorityMenus(db, 888)

	var tools system.SysBaseMenu
	if err := db.Where("name = ? AND parent_id = 0", "systemTools").First(&tools).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			global.LRAG_LOG.Debug("EnsureOAuthQuickLoginMenu: systemTools parent missing, skip")
		}
		return
	}

	meta := system.Meta{
		Title:    system.DefaultMenuTitleEnglish("oauthProvider"),
		TitleKey: system.MenuTitleKeyForRouteName("oauthProvider"),
		Icon:     "key",
	}

	var m system.SysBaseMenu
	err := db.Where("name = ?", "oauthProvider").First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		m = system.SysBaseMenu{
			MenuLevel: 1,
			ParentId:  tools.ID,
			Path:      "oauthProvider",
			Name:      "oauthProvider",
			Hidden:    false,
			Component: "view/oauth/settings.vue",
			Sort:      10,
			Meta:      meta,
		}
		if err := db.Create(&m).Error; err != nil {
			global.LRAG_LOG.Warn("EnsureOAuthQuickLoginMenu: create menu failed", zap.Error(err))
			return
		}
	} else if err != nil {
		global.LRAG_LOG.Warn("EnsureOAuthQuickLoginMenu: query menu failed", zap.Error(err))
		return
	} else {
		up := map[string]interface{}{
			"parent_id":  tools.ID,
			"path":       "oauthProvider",
			"name":       "oauthProvider",
			"hidden":     false,
			"component":  "view/oauth/settings.vue",
			"sort":       10,
			"title":      meta.Title,
			"title_key":  meta.TitleKey,
			"icon":       meta.Icon,
		}
		if err := db.Model(&m).Updates(up).Error; err != nil {
			global.LRAG_LOG.Warn("EnsureOAuthQuickLoginMenu: update menu failed", zap.Error(err))
		}
	}

	appendMenuToAuthorities(db, m, []uint{888, 9528})
}

func appendMenuToAuthorities(db *gorm.DB, menu system.SysBaseMenu, authorityIDs []uint) {
	for _, aid := range authorityIDs {
		var authority system.SysAuthority
		if err := db.Where("authority_id = ?", aid).Preload("SysBaseMenus").First(&authority).Error; err != nil {
			continue
		}
		has := false
		for _, existing := range authority.SysBaseMenus {
			if existing.ID == menu.ID {
				has = true
				break
			}
		}
		if has {
			continue
		}
		if err := db.Model(&authority).Association("SysBaseMenus").Append(&menu); err != nil {
			global.LRAG_LOG.Warn("EnsureOAuthQuickLoginMenu: append menu to authority failed",
				zap.Uint("authority_id", aid), zap.Error(err))
		}
	}
}

// oauthDefaultUserCasbinRules 标准普通用户角色（DefaultOAuthAuthorityID = 8882）的最小权限 Casbin 规则：
// 仅包含登录会话、个人资料及用户作用域的 RAG 接口，严禁包含任何系统管理、用户/角色/权限/配置管理接口。
var oauthDefaultUserCasbinRules = []adapter.CasbinRule{
	// 基础会话与个人资料
	{Ptype: "p", V0: "8882", V1: "/menu/getMenu", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/user/getUserInfo", V2: "GET"},
	{Ptype: "p", V0: "8882", V1: "/user/setSelfInfo", V2: "PUT"},
	{Ptype: "p", V0: "8882", V1: "/user/setSelfSetting", V2: "PUT"},
	{Ptype: "p", V0: "8882", V1: "/user/changePassword", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/user/setUserAuthority", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/jwt/jsonInBlacklist", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/sysDictionary/findSysDictionary", V2: "GET"},
	// 用户作用域 RAG 知识库
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/create", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/list", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/get", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/update", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/delete", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/listDocuments", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/uploadDocument", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/getDocument", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/deleteDocument", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/batchDeleteDocuments", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/batchReindexDocuments", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/batchCancelDocumentIndexing", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/batchSetDocumentRetrieval", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/batchSetDocumentPriority", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/retryDocument", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/downloadDocument", V2: "GET"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/listChunks", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/retrieve", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/knowledgeGraph", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/updateChunk", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/share", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/transfer", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/listEmbeddingProviders", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/listVectorStoreConfigs", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/knowledgeBase/listFileStorageConfigs", V2: "POST"},
	// 用户作用域 RAG 对话
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/create", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/chat", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/chatStream", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/queryData", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/list", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/get", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/update", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/listMessages", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/listTools", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/conversation/delete", V2: "POST"},
	// 用户作用域 RAG Agent
	{Ptype: "p", V0: "8882", V1: "/rag/agent/run", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/runStream", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/templates", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/loadTemplate", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/create", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/list", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/get", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/update", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/delete", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/agent/createFromTemplate", V2: "POST"},
	// 用户作用域个人模型与联网搜索配置（不含角色级/系统级管理接口）
	{Ptype: "p", V0: "8882", V1: "/rag/llm/listProviders", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/listAvailableProviders", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/listUserModels", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/addUserModel", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/updateUserModel", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/deleteUserModel", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/setUserDefaultLLM", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/getUserDefaultLLMs", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/clearUserDefaultLLM", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/listWebSearchProviders", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/getWebSearchConfig", V2: "POST"},
	{Ptype: "p", V0: "8882", V1: "/rag/llm/setWebSearchConfig", V2: "POST"},
}

// EnsureOAuthDefaultUserRole 确保无管理权限的标准用户角色（8882）及其基础菜单与最小 Casbin 策略存在，
// 供新建及升级部署中的 OAuth 自动注册使用；同时检查是否存在仍指向超级管理员(888)的 OAuth 提供商并输出安全告警。
func EnsureOAuthDefaultUserRole() {
	if global.LRAG_DB == nil {
		return
	}
	ensureOAuthDefaultUserRoleInDB(global.LRAG_DB)
}

func ensureOAuthDefaultUserRoleInDB(db *gorm.DB) {
	if db == nil {
		return
	}
	// 尚未初始化角色表时（如首次启动向导前）跳过，避免提前写入不完整数据
	var totalAuth int64
	if err := db.Model(&system.SysAuthority{}).Count(&totalAuth).Error; err != nil || totalAuth == 0 {
		return
	}

	var role system.SysAuthority
	err := db.Where("authority_id = ?", system.DefaultOAuthAuthorityID).First(&role).Error
	created := false
	if errors.Is(err, gorm.ErrRecordNotFound) {
		role = system.SysAuthority{
			AuthorityId:   system.DefaultOAuthAuthorityID,
			AuthorityName: "Standard user",
			ParentId:      utils.Pointer[uint](0),
			DefaultRouter: "dashboard",
		}
		if createErr := db.Create(&role).Error; createErr != nil {
			if global.LRAG_LOG != nil {
				global.LRAG_LOG.Warn("EnsureOAuthDefaultUserRole: create role failed", zap.Error(createErr))
			}
			return
		}
		created = true
		_ = db.Model(&role).Association("DataAuthorityId").Replace([]*system.SysAuthority{
			{AuthorityId: system.DefaultOAuthAuthorityID},
		})
	} else if err != nil {
		if global.LRAG_LOG != nil {
			global.LRAG_LOG.Warn("EnsureOAuthDefaultUserRole: query role failed", zap.Error(err))
		}
		return
	}

	// 仅在新建角色或尚未配置任何菜单时写入默认非管理菜单，避免覆盖管理员后续自定义
	var menuCount int64
	_ = db.Table("sys_authority_menus").Where("sys_authority_authority_id = ?", system.DefaultOAuthAuthorityID).Count(&menuCount).Error
	if created || menuCount == 0 {
		var allMenus []system.SysBaseMenu
		if err := db.Find(&allMenus).Error; err == nil && len(allMenus) > 0 {
			menuByID := make(map[uint]system.SysBaseMenu, len(allMenus))
			for _, m := range allMenus {
				menuByID[m.ID] = m
			}
			standardRagChildren := map[string]bool{
				"knowledgeBase":        true,
				"ragDocumentRetrieval": true,
				"ragDocuments":         true,
				"ragKnowledgeGraph":    true,
				"conversation":         true,
				"ragAgent":             true,
				"ragAgentEditor":       true,
				"ragModel":             true,
			}
			var menus []system.SysBaseMenu
			for _, m := range allMenus {
				if m.ParentId == 0 && (m.Name == "dashboard" || m.Name == "about" || m.Name == "person" || m.Name == "rag") {
					menus = append(menus, m)
				} else if m.ParentId > 0 && menuByID[m.ParentId].Name == "rag" && standardRagChildren[m.Name] {
					menus = append(menus, m)
				}
			}
			if len(menus) > 0 {
				if assocErr := db.Model(&role).Association("SysBaseMenus").Replace(menus); assocErr != nil && global.LRAG_LOG != nil {
					global.LRAG_LOG.Warn("EnsureOAuthDefaultUserRole: assign menus failed", zap.Error(assocErr))
				}
			}
		}
	}

	// 仅在新建角色或尚未配置任何 Casbin 规则时写入最小权限策略，避免覆盖管理员后续自定义
	roleStr := strconv.FormatUint(uint64(system.DefaultOAuthAuthorityID), 10)
	var casbinCount int64
	_ = db.Model(&adapter.CasbinRule{}).Where("ptype = ? AND v0 = ?", "p", roleStr).Count(&casbinCount).Error
	if created || casbinCount == 0 {
		for _, rule := range oauthDefaultUserCasbinRules {
			ruleCopy := rule
			ruleCopy.V0 = roleStr
			if err := db.Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", ruleCopy.Ptype, ruleCopy.V0, ruleCopy.V1, ruleCopy.V2).
				FirstOrCreate(&ruleCopy).Error; err != nil && global.LRAG_LOG != nil {
				global.LRAG_LOG.Warn("EnsureOAuthDefaultUserRole: create casbin rule failed", zap.String("path", ruleCopy.V1), zap.Error(err))
			}
		}
	}

	// 对历史库中仍配置为超级管理员(888)的已启用 OAuth 提供商发出日志告警
	var riskyProviders []system.SysOAuthProvider
	if err := db.Where("enabled = ? AND default_authority_id = ?", true, system.SuperAdminAuthorityID).Find(&riskyProviders).Error; err == nil && len(riskyProviders) > 0 {
		if global.LRAG_LOG != nil {
			for _, p := range riskyProviders {
				global.LRAG_LOG.Warn("SECURITY: OAuth provider is configured with super admin default role 888; automatic sign-up is blocked until updated to a non-admin role (e.g. 8882). Review existing oauth_* users.",
					zap.String("provider_kind", p.Kind),
					zap.Uint("provider_id", p.ID),
					zap.Uint("default_authority_id", p.DefaultAuthorityID))
			}
		}
	}
}
