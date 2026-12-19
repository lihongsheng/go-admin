package plugin

import (
	"testing"

	"github.com/lihongsheng/go-admin/server/enum"
	"github.com/lihongsheng/go-admin/server/model/system"
	"github.com/lihongsheng/go-admin/server/utils/casbin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type menuPlugin struct {
	Plugin
	menus []system.SysMenu
}

func (p menuPlugin) Menus() []system.SysMenu { return p.menus }

func TestSyncPlatformMenuPolicies(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.AutoMigrate(&system.SysRole{}, &system.SysMenu{}); err != nil {
		t.Fatal(err)
	}
	if err := casbin.Setup(db); err != nil {
		t.Fatal(err)
	}
	super := system.SysRole{Name: "超级管理员"}
	if err := db.Create(&super).Error; err != nil {
		t.Fatal(err)
	}

	p := menuPlugin{menus: []system.SysMenu{{
		Name: "目录", Type: system.MenuTypeCatalog,
		Children: []system.SysMenu{{
			Name: "笔记", Type: system.MenuTypeMenu,
			ApiRules: `[{"path":"/private/v1/plugin/test/notes","method":"GET"}]`,
			Children: []system.SysMenu{
				{Name: "新增", Type: system.MenuTypeButton, ApiRules: `[{"path":"/private/v1/plugin/test/notes","method":"POST"}]`},
				{Name: "商户删除", Type: system.MenuTypeButton, SystemType: enum.SystemTypeMch,
					ApiRules: `[{"path":"/private/v1/plugin/test/notes/:id","method":"DELETE"}]`},
			},
		}},
	}}}

	for _, attach := range []bool{false, true, true} {
		if err := upsertMenusAndApis(db, p, attach); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			method, path string
			want         bool
		}{
			{"GET", "/private/v1/plugin/test/notes", attach},
			{"POST", "/private/v1/plugin/test/notes", attach},
			{"DELETE", "/private/v1/plugin/test/notes/1", false},
		} {
			got, err := casbin.Enforce(super.ID, tc.path, tc.method)
			if err != nil || got != tc.want {
				t.Errorf("attachSuper=%v %s %s: got %v, want %v, err=%v", attach, tc.method, tc.path, got, tc.want, err)
			}
		}
	}
}
