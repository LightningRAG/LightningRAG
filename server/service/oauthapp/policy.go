package oauthapp

import (
	"errors"
	"strconv"
	"strings"

	"github.com/LightningRAG/LightningRAG/server/i18n"
	"github.com/LightningRAG/LightningRAG/server/model/system"
	adapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

// privilegedOAuthCasbinPaths 具备系统管理或权限提升能力的接口路径；
// 任何拥有以下任一 Casbin 规则的角色均禁止作为 OAuth 自动注册的默认角色。
var privilegedOAuthCasbinPaths = []string{
	"/casbin/updateCasbin",
	"/authority/createAuthority",
	"/authority/updateAuthority",
	"/authority/deleteAuthority",
	"/authority/copyAuthority",
	"/authority/setDataAuthority",
	"/authority/setRoleUsers",
	"/user/admin_register",
	"/user/deleteUser",
	"/user/setUserInfo",
	"/user/setUserAuthorities",
	"/user/resetPassword",
	"/api/createApi",
	"/api/updateApi",
	"/api/deleteApi",
	"/api/deleteApisByIds",
	"/menu/addBaseMenu",
	"/menu/updateBaseMenu",
	"/menu/deleteBaseMenu",
	"/menu/addMenuAuthority",
	"/system/setSystemConfig",
	"/sysOAuthProvider/createOAuthProvider",
	"/sysOAuthProvider/updateOAuthProvider",
	"/sysOAuthProvider/deleteOAuthProvider",
	"/sysOAuthProvider/deleteOAuthProviderByIds",
	"/sysOAuthSetting/updateOAuthSetting",
	"/rag/systemModel/createAdminModel",
	"/rag/systemModel/updateAdminModel",
	"/rag/systemModel/deleteAdminModel",
	"/rag/systemModel/setSystemDefault",
	"/rag/settings/vectorStore/create",
	"/rag/settings/vectorStore/update",
	"/rag/settings/vectorStore/delete",
	"/rag/settings/fileStorage/create",
	"/rag/settings/fileStorage/update",
	"/rag/settings/fileStorage/delete",
	"/rag/llm/setAuthorityDefaultLLM",
	"/rag/llm/clearAuthorityDefaultLLM",
	"/autoCode/createPlug",
	"/autoCode/installPlugin",
	"/autoCode/addFunc",
}

// ValidateDefaultAuthorityID 校验用于 OAuth 自动注册的角色 ID：
// 1. 严禁超级管理员角色（888）及空值（0）
// 2. 角色必须在 sys_authorities 中存在
// 3. 角色不得拥有系统管理/权限提升类 Casbin 规则
func ValidateDefaultAuthorityID(db *gorm.DB, aid uint) error {
	if aid == 0 || aid == system.SuperAdminAuthorityID {
		return i18n.NewError("svc.oauth.super_admin_role_forbidden")
	}
	if db == nil {
		return i18n.NewError("svc.oauth.db_not_initialized")
	}
	var auth system.SysAuthority
	if err := db.Where("authority_id = ?", aid).First(&auth).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return i18n.NewError("svc.oauth.default_role_not_found")
		}
		return err
	}
	roleStr := strconv.FormatUint(uint64(aid), 10)
	var privCount int64
	if err := db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v0 = ? AND v1 IN ?", "p", roleStr, privilegedOAuthCasbinPaths).
		Count(&privCount).Error; err != nil {
		return err
	}
	if privCount > 0 {
		return i18n.NewError("svc.oauth.privileged_role_forbidden")
	}
	return nil
}

// IsForbiddenOAuthRoleError 判断错误是否来自 OAuth 默认角色校验拒绝
func IsForbiddenOAuthRoleError(err error) bool {
	var le *i18n.LocaleError
	if !errors.As(err, &le) {
		return false
	}
	switch le.Key {
	case "svc.oauth.super_admin_role_forbidden",
		"svc.oauth.privileged_role_forbidden",
		"svc.oauth.default_role_not_found":
		return true
	default:
		return false
	}
}

// NormalizeAllowedEmailDomains 规范化并校验允许登录的邮箱域名列表（逗号、分号或空白分隔）。
// 留空表示不限制邮箱域名；合法项转为小写、去除前导 @ 并去重，以英文逗号连接。
func NormalizeAllowedEmailDomains(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		switch r {
		case ',', ';', ' ', '\t', '\n', '\r':
			return true
		default:
			return false
		}
	})
	seen := make(map[string]struct{}, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		d := strings.ToLower(strings.TrimSpace(tok))
		d = strings.TrimPrefix(d, "@")
		if d == "" {
			continue
		}
		if !isValidEmailDomain(d) {
			return "", i18n.NewError("svc.oauth.invalid_allowed_email_domains")
		}
		if _, exists := seen[d]; exists {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	return strings.Join(out, ","), nil
}

func isValidEmailDomain(d string) bool {
	if len(d) < 3 || len(d) > 253 {
		return false
	}
	if strings.ContainsAny(d, " \t\r\n@/:") {
		return false
	}
	labels := strings.Split(d, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		n := len(label)
		if n == 0 || n > 63 {
			return false
		}
		if label[0] == '-' || label[n-1] == '-' {
			return false
		}
		for i := 0; i < n; i++ {
			c := label[i]
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 2 {
		return false
	}
	for i := 0; i < len(tld); i++ {
		c := tld[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
	}
	return true
}

// IsEmailDomainAllowed 检查邮箱是否符合提供商配置的允许域名列表（精确匹配域名，大小写不敏感）。
// 当 allowedDomains 为空时不限制；当 allowedDomains 非空时，空邮箱或非法格式邮箱一律拒绝。
func IsEmailDomainAllowed(email, allowedDomains string) bool {
	allowedDomains = strings.TrimSpace(allowedDomains)
	if allowedDomains == "" {
		return true
	}
	e := strings.TrimSpace(strings.ToLower(email))
	if e == "" || strings.ContainsAny(e, " \t\r\n") {
		return false
	}
	parts := strings.Split(e, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	emailDomain := parts[1]
	if !isValidEmailDomain(emailDomain) {
		return false
	}
	tokens := strings.FieldsFunc(allowedDomains, func(r rune) bool {
		switch r {
		case ',', ';', ' ', '\t', '\n', '\r':
			return true
		default:
			return false
		}
	})
	for _, tok := range tokens {
		d := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tok), "@"))
		if d != "" && emailDomain == d {
			return true
		}
	}
	return false
}
