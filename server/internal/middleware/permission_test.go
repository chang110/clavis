package middleware

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

func setupPermissionDB(t *testing.T) context.Context {
	t.Helper()
	ctx := context.Background()
	if err := dbinit.Run(ctx); err != nil {
		t.Fatalf("init db: %v", err)
	}
	apiID, err := g.DB().Model("cl_api").Ctx(ctx).Data(g.Map{
		"name": "用户列表", "method": "GET", "path": "/api/v1/system/users", "group": "system",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert api: %v", err)
	}
	adminRoleID, err := g.DB().Model("cl_role").Ctx(ctx).Where("code", consts.RoleAdmin).Value("id")
	if err != nil || adminRoleID.Int64() == 0 {
		t.Fatalf("find seeded admin role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": adminRoleID.Int64(), "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind admin api: %v", err)
	}
	disabledID, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{"code": "disabled", "name": "禁用角色", "status": 0}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert disabled role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": disabledID, "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind disabled api: %v", err)
	}
	return ctx
}

func TestCheckPermission(t *testing.T) {
	ctx := setupPermissionDB(t)
	cases := []struct {
		name   string
		user   *model.ContextUser
		method string
		route  string
		want   bool
	}{
		{"super_admin bypass", &model.ContextUser{Roles: []string{consts.RoleSuperAdmin}}, "GET", "/api/v1/system/users", true},
		{"unregistered api denied by default", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/not-registered", false},
		{"registered api bound role allowed", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/system/users", true},
		{"registered api unbound role denied", &model.ContextUser{Roles: []string{"user"}}, "GET", "/api/v1/system/users", false},
		{"registered api no roles denied", &model.ContextUser{}, "GET", "/api/v1/system/users", false},
		{"registered api disabled role denied", &model.ContextUser{Roles: []string{"disabled"}}, "GET", "/api/v1/system/users", false},
		{"other method not registered denied by default", &model.ContextUser{Roles: []string{"admin"}}, "POST", "/api/v1/system/users", false},
		{"loginOnly route allowed", &model.ContextUser{Roles: []string{"user"}}, "GET", "/api/v1/system/stats", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkPermission(ctx, c.user, c.method, c.route)
			if err != nil {
				t.Fatalf("checkPermission error = %v", err)
			}
			if got != c.want {
				t.Fatalf("checkPermission = %v, want %v", got, c.want)
			}
		})
	}
}

func TestIsLoginOnly(t *testing.T) {
	allowed := []struct{ method, route string }{
		{"GET", "/api/v1/auth/codes"},
		{"POST", "/api/v1/auth/logout"},
		{"GET", "/api/v1/user/info"},
		{"GET", "/api/v1/menu/all"},
		{"GET", "/api/v1/system/stats"},
		{"GET", "/api/v1/system/dicts/{typeCode}"},
	}
	for _, c := range allowed {
		if !isLoginOnly(c.method, c.route) {
			t.Errorf("isLoginOnly(%q, %q) = false, want true", c.method, c.route)
		}
	}
	denied := []struct{ method, route string }{
		{"POST", "/api/v1/user/info"},
		{"GET", "/api/v1/auth/logout"},
		{"GET", "/api/v1/auth/login"},
		{"POST", "/api/v1/auth/login"},
		{"GET", "/api/v1/system/users"},
		{"GET", "/api/v1/system/dicts/priority"},
		{"", ""},
	}
	for _, c := range denied {
		if isLoginOnly(c.method, c.route) {
			t.Errorf("isLoginOnly(%q, %q) = true, want false", c.method, c.route)
		}
	}
}
