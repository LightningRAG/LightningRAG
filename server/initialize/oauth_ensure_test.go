package initialize

import (
	"fmt"
	"testing"

	sysmodel "github.com/LightningRAG/LightningRAG/server/model/system"
	"github.com/LightningRAG/LightningRAG/server/service/oauthapp"
	"github.com/LightningRAG/LightningRAG/server/utils"
	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestEnsureOAuthDefaultUserRoleInDB(t *testing.T) {
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&sysmodel.SysAuthority{},
		&sysmodel.SysBaseMenu{},
		&sysmodel.SysOAuthProvider{},
		&adapter.CasbinRule{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Simulate an upgraded existing install with only 888, 9528, 8881
	if err := db.Create(&[]sysmodel.SysAuthority{
		{AuthorityId: 888, AuthorityName: "Default user", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
		{AuthorityId: 9528, AuthorityName: "Test role", ParentId: utils.Pointer[uint](0), DefaultRouter: "dashboard"},
		{AuthorityId: 8881, AuthorityName: "Default user (sub-role)", ParentId: utils.Pointer[uint](888), DefaultRouter: "dashboard"},
	}).Error; err != nil {
		t.Fatalf("seed authorities: %v", err)
	}

	menus := []sysmodel.SysBaseMenu{
		{ParentId: 0, Path: "dashboard", Name: "dashboard", Component: "view/dashboard/index.vue"},
		{ParentId: 0, Path: "person", Name: "person", Component: "view/person/person.vue"},
		{ParentId: 0, Path: "admin", Name: "superAdmin", Component: "view/superAdmin/index.vue"},
		{ParentId: 0, Path: "systemTools", Name: "systemTools", Component: "view/systemTools/index.vue"},
		{ParentId: 0, Path: "rag", Name: "rag", Component: "view/rag/index.vue"},
	}
	if err := db.Create(&menus).Error; err != nil {
		t.Fatalf("seed top menus: %v", err)
	}
	var ragParent sysmodel.SysBaseMenu
	if err := db.Where("name = ?", "rag").First(&ragParent).Error; err != nil {
		t.Fatalf("find rag menu: %v", err)
	}
	ragChildren := []sysmodel.SysBaseMenu{
		{ParentId: ragParent.ID, Path: "knowledgeBase", Name: "knowledgeBase", Component: "view/rag/knowledgeBase/knowledgeBase.vue"},
		{ParentId: ragParent.ID, Path: "systemModel", Name: "ragSystemModel", Component: "view/rag/systemModel/systemModel.vue"},
		{ParentId: ragParent.ID, Path: "channelConnector", Name: "ragChannelConnectors", Component: "view/rag/channelConnector/channelConnector.vue"},
	}
	if err := db.Create(&ragChildren).Error; err != nil {
		t.Fatalf("seed rag child menus: %v", err)
	}

	ensureOAuthDefaultUserRoleInDB(db)

	var role sysmodel.SysAuthority
	if err := db.Preload("SysBaseMenus").Where("authority_id = ?", sysmodel.DefaultOAuthAuthorityID).First(&role).Error; err != nil {
		t.Fatalf("expected standard OAuth role 8882 to be created: %v", err)
	}

	// Must pass OAuth default role security validation (no privileged Casbin rules)
	if err := oauthapp.ValidateDefaultAuthorityID(db, sysmodel.DefaultOAuthAuthorityID); err != nil {
		t.Fatalf("expected ensured role 8882 to pass ValidateDefaultAuthorityID, got: %v", err)
	}

	// Must NOT have admin menus
	menuNames := make(map[string]bool, len(role.SysBaseMenus))
	for _, m := range role.SysBaseMenus {
		menuNames[m.Name] = true
	}
	for _, forbidden := range []string{"superAdmin", "systemTools", "ragSystemModel", "ragChannelConnectors"} {
		if menuNames[forbidden] {
			t.Fatalf("role 8882 must not be assigned admin menu %q", forbidden)
		}
	}
	for _, expected := range []string{"dashboard", "person", "rag", "knowledgeBase"} {
		if !menuNames[expected] {
			t.Fatalf("role 8882 expected non-admin menu %q", expected)
		}
	}
}
