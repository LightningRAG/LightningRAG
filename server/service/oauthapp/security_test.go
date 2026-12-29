package oauthapp

import (
	"fmt"
	"testing"

	"github.com/LightningRAG/LightningRAG/server/global"
	sysmodel "github.com/LightningRAG/LightningRAG/server/model/system"
	systemReq "github.com/LightningRAG/LightningRAG/server/model/system/request"
	idpoauth "github.com/LightningRAG/LightningRAG/server/oauth"
	"github.com/LightningRAG/LightningRAG/server/utils"
	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupOAuthSecurityTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&sysmodel.SysAuthority{},
		&sysmodel.SysUser{},
		&sysmodel.SysOAuthProvider{},
		&sysmodel.SysUserOAuthBinding{},
		&adapter.CasbinRule{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Seed roles matching production: 888 (super admin), 9528 (privileged test role), 8882 (standard non-admin user)
	roles := []sysmodel.SysAuthority{
		{AuthorityId: sysmodel.SuperAdminAuthorityID, AuthorityName: "Super Admin", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
		{AuthorityId: 9528, AuthorityName: "Test role", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
		{AuthorityId: sysmodel.DefaultOAuthAuthorityID, AuthorityName: "Standard user", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
		{AuthorityId: 2000, AuthorityName: "Custom member", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatalf("seed roles: %v", err)
	}
	rules := []adapter.CasbinRule{
		{Ptype: "p", V0: "888", V1: "/user/admin_register", V2: "POST"},
		{Ptype: "p", V0: "9528", V1: "/casbin/updateCasbin", V2: "POST"},
		{Ptype: "p", V0: "8882", V1: "/menu/getMenu", V2: "POST"},
		{Ptype: "p", V0: "8882", V1: "/user/getUserInfo", V2: "GET"},
		{Ptype: "p", V0: "2000", V1: "/menu/getMenu", V2: "POST"},
	}
	if err := db.Create(&rules).Error; err != nil {
		t.Fatalf("seed casbin: %v", err)
	}

	prevDB := global.LRAG_DB
	prevSigningKey := global.LRAG_CONFIG.JWT.SigningKey
	global.LRAG_DB = db
	global.LRAG_CONFIG.JWT.SigningKey = "test-jwt-signing-key-for-oauth-security"
	t.Cleanup(func() {
		global.LRAG_DB = prevDB
		global.LRAG_CONFIG.JWT.SigningKey = prevSigningKey
	})
	return db
}

func TestValidateDefaultAuthorityID(t *testing.T) {
	db := setupOAuthSecurityTestDB(t)

	if err := ValidateDefaultAuthorityID(db, 0); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected role 0 to be forbidden, got: %v", err)
	}
	if err := ValidateDefaultAuthorityID(db, sysmodel.SuperAdminAuthorityID); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected super admin role 888 to be forbidden, got: %v", err)
	}
	if err := ValidateDefaultAuthorityID(db, 9528); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected privileged role 9528 to be forbidden, got: %v", err)
	}
	if err := ValidateDefaultAuthorityID(db, 99999); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected nonexistent role to be forbidden, got: %v", err)
	}
	if err := ValidateDefaultAuthorityID(db, sysmodel.DefaultOAuthAuthorityID); err != nil {
		t.Fatalf("expected standard role 8882 to be allowed, got: %v", err)
	}
	if err := ValidateDefaultAuthorityID(db, 2000); err != nil {
		t.Fatalf("expected custom non-admin role 2000 to be allowed, got: %v", err)
	}
}

func TestProviderCreateAndUpdateRoleEnforcement(t *testing.T) {
	db := setupOAuthSecurityTestDB(t)
	svc := &SysOAuthProviderService{}

	// Creating with role 888 must fail
	if err := svc.Create(systemReq.SysOAuthProviderCreate{
		Kind:               "github",
		Enabled:            true,
		ClientID:           "cid",
		ClientSecret:       "csec",
		DefaultAuthorityID: sysmodel.SuperAdminAuthorityID,
	}); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected Create with role 888 to fail, got: %v", err)
	}

	// Creating with privileged role 9528 must fail
	if err := svc.Create(systemReq.SysOAuthProviderCreate{
		Kind:               "github",
		Enabled:            true,
		ClientID:           "cid",
		ClientSecret:       "csec",
		DefaultAuthorityID: 9528,
	}); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected Create with privileged role 9528 to fail, got: %v", err)
	}

	// Creating with invalid email domain must fail
	if err := svc.Create(systemReq.SysOAuthProviderCreate{
		Kind:                "github",
		Enabled:             true,
		ClientID:            "cid",
		ClientSecret:        "csec",
		AllowedEmailDomains: "not-a-domain",
	}); err == nil {
		t.Fatalf("expected Create with invalid allowedEmailDomains to fail")
	}

	// Creating with DefaultAuthorityID=0 defaults to 8882 and normalizes domains
	if err := svc.Create(systemReq.SysOAuthProviderCreate{
		Kind:                "github",
		Enabled:             true,
		ClientID:            "cid",
		ClientSecret:        "csec",
		AllowedEmailDomains: " @Example.COM ; corp.example.com, example.com ",
	}); err != nil {
		t.Fatalf("Create with default role failed: %v", err)
	}

	var row sysmodel.SysOAuthProvider
	if err := db.Where("kind = ?", "github").First(&row).Error; err != nil {
		t.Fatalf("query created provider: %v", err)
	}
	if row.DefaultAuthorityID != sysmodel.DefaultOAuthAuthorityID {
		t.Fatalf("expected default authority ID %d, got %d", sysmodel.DefaultOAuthAuthorityID, row.DefaultAuthorityID)
	}
	if row.AllowedEmailDomains != "example.com,corp.example.com" {
		t.Fatalf("unexpected normalized domains: %q", row.AllowedEmailDomains)
	}

	// Updating to role 888 must fail
	badRole := sysmodel.SuperAdminAuthorityID
	if err := svc.Update(systemReq.SysOAuthProviderUpdate{
		ID:                 row.ID,
		DefaultAuthorityID: &badRole,
	}); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected Update to role 888 to fail, got: %v", err)
	}

	// Simulate legacy DB row that still has default_authority_id = 888
	legacy := sysmodel.SysOAuthProvider{
		Kind:               "google",
		Enabled:            false,
		ClientID:           "gcid",
		ClientSecretEnc:    "enc",
		DefaultAuthorityID: sysmodel.SuperAdminAuthorityID,
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("seed legacy provider: %v", err)
	}
	enableTrue := true
	if err := svc.Update(systemReq.SysOAuthProviderUpdate{
		ID:      legacy.ID,
		Enabled: &enableTrue,
	}); !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected enabling legacy role-888 provider without fixing role to fail, got: %v", err)
	}
	safeRole := sysmodel.DefaultOAuthAuthorityID
	if err := svc.Update(systemReq.SysOAuthProviderUpdate{
		ID:                 legacy.ID,
		Enabled:            &enableTrue,
		DefaultAuthorityID: &safeRole,
	}); err != nil {
		t.Fatalf("expected updating legacy provider to role 8882 to succeed, got: %v", err)
	}
}

func TestEnsureOAuthUserRefusesSuperAdminAndUsesNonAdminDefault(t *testing.T) {
	db := setupOAuthSecurityTestDB(t)
	flow := &OAuthFlowService{}

	// Legacy provider configured with 888 must be refused during automatic sign-up
	_, err := flow.ensureOAuthUser(nil, "github", &idpoauth.NormalizedProfile{
		Subject: "attacker-888",
		Email:   "attacker@example.com",
		Name:    "Attacker",
	}, sysmodel.SysOAuthProvider{
		Kind:               "github",
		DefaultAuthorityID: sysmodel.SuperAdminAuthorityID,
	})
	if !IsForbiddenOAuthRoleError(err) {
		t.Fatalf("expected ensureOAuthUser to refuse role 888, got: %v", err)
	}
	var userCount int64
	db.Model(&sysmodel.SysUser{}).Count(&userCount)
	if userCount != 0 {
		t.Fatalf("expected no user created when role 888 refused, got %d", userCount)
	}

	// Provider with DefaultAuthorityID=0 must fall back to 8882, never 888
	u, err := flow.ensureOAuthUser(nil, "github", &idpoauth.NormalizedProfile{
		Subject: "normal-user-1",
		Email:   "alice@example.com",
		Name:    "Alice",
	}, sysmodel.SysOAuthProvider{
		Kind:               "github",
		DefaultAuthorityID: 0,
	})
	if err != nil {
		t.Fatalf("expected ensureOAuthUser with role 0 fallback to succeed, got: %v", err)
	}
	if u.AuthorityId != sysmodel.DefaultOAuthAuthorityID {
		t.Fatalf("expected new OAuth user to get authority %d, got %d", sysmodel.DefaultOAuthAuthorityID, u.AuthorityId)
	}
}

func TestAllowedEmailDomainsPolicy(t *testing.T) {
	norm, err := NormalizeAllowedEmailDomains(" @Acme.COM, corp.acme.com; acme.com\npartner.org ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm != "acme.com,corp.acme.com,partner.org" {
		t.Fatalf("unexpected normalized string: %q", norm)
	}

	for _, bad := range []string{"localhost", "https://acme.com", "user@acme.com", ".acme.com", "a..b.com", "-bad.com"} {
		if _, err := NormalizeAllowedEmailDomains(bad); err == nil {
			t.Fatalf("expected %q to be rejected as invalid domain", bad)
		}
	}

	if !IsEmailDomainAllowed("", "") {
		t.Fatal("empty allowlist should allow empty email")
	}
	if !IsEmailDomainAllowed("anyone@gmail.com", "") {
		t.Fatal("empty allowlist should allow any email")
	}
	if !IsEmailDomainAllowed("Alice@ACME.COM", norm) {
		t.Fatal("matching domain (case-insensitive) should be allowed")
	}
	if !IsEmailDomainAllowed("bob@corp.acme.com", norm) {
		t.Fatal("exact second domain should be allowed")
	}
	for _, disallowed := range []string{
		"",
		"not-an-email",
		"@acme.com",
		"alice@evil-acme.com",
		"alice@sub.acme.com",
		"alice@acme.com.evil.com",
		"alice@gmail.com",
		"alice@acme.com@evil.com",
	} {
		if IsEmailDomainAllowed(disallowed, norm) {
			t.Fatalf("expected %q to be rejected by allowlist %q", disallowed, norm)
		}
	}
}
