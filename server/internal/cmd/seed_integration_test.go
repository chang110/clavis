package cmd

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/bootstrap/seed"
	"github.com/chang110/clavis/internal/consts"
)

// TestSeedSystem 验证系统种子幂等、内置角色/菜单/按钮权限/字典/管理员账号与文档权限码一致。
func TestSeedSystem(t *testing.T) {
	ctx := context.Background()

	foundSystem := false
	for _, m := range seed.All {
		if m.Name == "system" && m.Seed != nil {
			foundSystem = true
		}
	}
	if !foundSystem {
		t.Fatal("seed.All 未登记 system 模块")
	}

	// 先记录当前计数，再连续执行两次 db:init，验证幂等且无重复。
	tables := []string{"cl_user", "cl_role", "cl_menu", "cl_role_menu", "cl_dict_type", "cl_dict_data", "cl_user_role"}
	before := make(map[string]int, len(tables))
	for _, table := range tables {
		n, err := g.DB().Model(table).Count()
		if err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		before[table] = n
	}
	for i := 0; i < 2; i++ {
		if err := dbinit.Run(ctx); err != nil {
			t.Fatalf("第 %d 次 dbinit.Run 失败: %v", i+1, err)
		}
	}
	for _, table := range tables {
		n, err := g.DB().Model(table).Count()
		if err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if n != before[table] {
			t.Fatalf("重复执行种子后 %s 计数从 %d 变为 %d", table, before[table], n)
		}
	}

	// 角色：super_admin / admin / user，且 super_admin 为内置角色。
	roleIDs := map[string]int64{}
	roles, err := g.DB().Model("cl_role").WhereIn("code", g.Slice{consts.RoleSuperAdmin, consts.RoleAdmin, consts.RoleUser}).All()
	if err != nil {
		t.Fatalf("query roles: %v", err)
	}
	for _, r := range roles {
		code := r["code"].String()
		roleIDs[code] = r["id"].Int64()
		if r["status"].Int() != 1 {
			t.Fatalf("角色 %s status = %d, want 1", code, r["status"].Int())
		}
	}
	for _, code := range []string{consts.RoleSuperAdmin, consts.RoleAdmin, consts.RoleUser} {
		if roleIDs[code] == 0 {
			t.Fatalf("缺少内置角色 %s", code)
		}
	}
	superAdmin, err := g.DB().Model("cl_role").Where("code", consts.RoleSuperAdmin).One()
	if err != nil || superAdmin.IsEmpty() {
		t.Fatalf("query super_admin: %v", err)
	}
	if superAdmin["name"].String() != "超级管理员" {
		t.Fatalf("super_admin 名称 = %q, want 超级管理员", superAdmin["name"].String())
	}

	// 管理员账号 admin / 123456，昵称超级管理员，绑定 super_admin。
	adminUser, err := g.DB().Model("cl_user").Where("username", consts.BuiltinAdminUsername).One()
	if err != nil || adminUser.IsEmpty() {
		t.Fatalf("query admin user: %v", err)
	}
	if adminUser["nickname"].String() != "超级管理员" {
		t.Fatalf("admin 昵称 = %q, want 超级管理员", adminUser["nickname"].String())
	}
	if adminUser["status"].Int() != 1 {
		t.Fatalf("admin status = %d, want 1", adminUser["status"].Int())
	}
	if err := bcrypt.CompareHashAndPassword([]byte(adminUser["password"].String()), []byte("123456")); err != nil {
		t.Fatalf("admin 密码不是 123456 的 bcrypt 哈希: %v", err)
	}
	bound, err := g.DB().Model("cl_user_role").Where("user_id", adminUser["id"].Int64()).Where("role_id", roleIDs[consts.RoleSuperAdmin]).Count()
	if err != nil || bound != 1 {
		t.Fatalf("admin 绑定 super_admin 数量 = %d, err = %v", bound, err)
	}

	// 菜单树与按钮。
	menuRows, err := g.DB().Model("cl_menu").All()
	if err != nil {
		t.Fatalf("query menus: %v", err)
	}
	menus := map[string]map[string]any{}
	for _, row := range menuRows {
		name := row["name"].String()
		if _, exists := menus[name]; exists {
			t.Fatalf("菜单 name 重复: %s", name)
		}
		menus[name] = map[string]any{
			"id": row["id"].Int64(), "parent_id": row["parent_id"].Int64(), "type": row["type"].String(),
			"path": row["path"].String(), "component": row["component"].String(), "redirect": row["redirect"].String(),
			"icon": row["icon"].String(), "order_no": row["order_no"].Int(), "permission": row["permission"].String(),
			"status": row["status"].Int(), "hidden": row["hidden"].Int(), "keep_alive": row["keep_alive"].Int(),
			"affix_tab": row["affix_tab"].Int(), "forbidden_visible": row["forbidden_visible"].Int(),
		}
	}
	expectMenu := func(name, typ, path, component, redirect, icon string, orderNo int, parentName string) map[string]any {
		t.Helper()
		m, ok := menus[name]
		if !ok {
			t.Fatalf("缺少菜单 %s", name)
		}
		if m["type"] != typ || m["path"] != path || m["component"] != component || m["redirect"] != redirect || m["icon"] != icon || m["order_no"] != orderNo {
			t.Fatalf("菜单 %s 字段不符: %#v", name, m)
		}
		if m["status"] != 1 {
			t.Fatalf("菜单 %s status = %v, want 1", name, m["status"])
		}
		var wantParent int64
		if parentName != "" {
			p, ok := menus[parentName]
			if !ok {
				t.Fatalf("缺少父菜单 %s", parentName)
			}
			wantParent = p["id"].(int64)
		}
		if m["parent_id"] != wantParent {
			t.Fatalf("菜单 %s parent_id = %v, want %d", name, m["parent_id"], wantParent)
		}
		return m
	}
	expectMenu("Dashboard", "catalog", "/dashboard", "", "/dashboard/index", "", 0, "")
	dashboardHome := expectMenu("DashboardHome", "menu", "index", "/dashboard/index", "", "", 0, "Dashboard")
	if dashboardHome["affix_tab"] != 1 || dashboardHome["keep_alive"] != 1 {
		t.Fatalf("DashboardHome affix/keepAlive 不符: %#v", dashboardHome)
	}
	expectMenu("System", "catalog", "/system", "", "/system/user", "", 10, "")
	expectMenu("SystemUser", "menu", "user", "/system/user/index", "", "lucide:users", 1, "System")
	expectMenu("SystemRole", "menu", "role", "/system/role/index", "", "lucide:shield", 2, "System")
	expectMenu("SystemMenu", "menu", "menu", "/system/menu/index", "", "lucide:menu", 3, "System")
	expectMenu("SystemApi", "menu", "api", "/system/api/index", "", "lucide:plug", 4, "System")
	expectMenu("SystemDict", "menu", "dict", "/system/dict/index", "", "lucide:book-open", 5, "System")
	expectMenu("Example", "catalog", "/example", "", "/example/article", "", 20, "")
	expectMenu("ExampleArticle", "menu", "article", "/example/article/index", "", "", 1, "Example")

	expectedButtons := map[string]string{
		"SystemUserList":          "system:user:list",
		"SystemUserCreate":        "system:user:create",
		"SystemUserUpdate":        "system:user:update",
		"SystemUserDelete":        "system:user:delete",
		"SystemUserResetPassword": "system:user:reset-password",
		"SystemRoleList":          "system:role:list",
		"SystemRoleCreate":        "system:role:create",
		"SystemRoleUpdate":        "system:role:update",
		"SystemRoleDelete":        "system:role:delete",
		"SystemRoleAssign":        "system:role:assign",
		"SystemMenuList":          "system:menu:list",
		"SystemMenuCreate":        "system:menu:create",
		"SystemMenuUpdate":        "system:menu:update",
		"SystemMenuDelete":        "system:menu:delete",
		"SystemApiList":           "system:api:list",
		"SystemApiCreate":         "system:api:create",
		"SystemApiUpdate":         "system:api:update",
		"SystemApiDelete":         "system:api:delete",
		"SystemApiSync":           "system:api:sync",
		"SystemDictList":          "system:dict:list",
		"SystemDictCreate":        "system:dict:create",
		"SystemDictUpdate":        "system:dict:update",
		"SystemDictDelete":        "system:dict:delete",
		"ExampleArticleList":      "example:article:list",
		"ExampleArticleCreate":    "example:article:create",
		"ExampleArticleUpdate":    "example:article:update",
		"ExampleArticleDelete":    "example:article:delete",
	}
	buttonPermissions := map[string]bool{}
	for name, perm := range expectedButtons {
		m, ok := menus[name]
		if !ok {
			t.Fatalf("缺少按钮 %s", name)
		}
		if m["type"] != "button" || m["permission"] != perm {
			t.Fatalf("按钮 %s 类型/权限不符: %#v, want %s", name, m, perm)
		}
		if _, exists := menus[m["permission"].(string)]; exists {
			t.Fatalf("按钮 name 与权限码冲突: %s", name)
		}
		buttonPermissions[perm] = true
	}
	for name, m := range menus {
		if m["type"] == "button" {
			continue
		}
		if m["permission"] != "" {
			t.Fatalf("非按钮菜单 %s 不应带权限码: %q", name, m["permission"])
		}
	}

	// 与 docs/permissions.md 的权限码完全一致（27 个）。
	docBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "permissions.md"))
	if err != nil {
		t.Fatalf("读取 docs/permissions.md: %v", err)
	}
	codeRe := regexp.MustCompile(`[a-z][a-z0-9_-]*:[a-z0-9][a-z0-9_-]*:[a-z][a-z0-9_-]*`)
	docCodes := map[string]bool{}
	for _, raw := range codeRe.FindAllString(string(docBytes), -1) {
		docCodes[raw] = true
	}
	if len(docCodes) != 27 {
		t.Fatalf("docs/permissions.md 权限码数量 = %d, want 27", len(docCodes))
	}
	seedPerms := map[string]bool{}
	for _, row := range menuRows {
		if perm := row["permission"].String(); perm != "" {
			seedPerms[perm] = true
		}
	}
	if !sameSet(seedPerms, docCodes) || !sameSet(buttonPermissions, docCodes) {
		t.Fatalf("权限码不一致: seed=%v button=%v doc=%v", sortedKeys(seedPerms), sortedKeys(buttonPermissions), sortedKeys(docCodes))
	}

	// admin 与 super_admin 绑定全部菜单；user 只绑定 Dashboard 与示例文章只读。
	totalMenus, err := g.DB().Model("cl_menu").Count()
	if err != nil {
		t.Fatalf("count menus: %v", err)
	}
	for _, roleCode := range []string{consts.RoleSuperAdmin, consts.RoleAdmin} {
		n, err := g.DB().Model("cl_role_menu").Where("role_id", roleIDs[roleCode]).Count()
		if err != nil {
			t.Fatalf("count role_menu %s: %v", roleCode, err)
		}
		if n != totalMenus {
			t.Fatalf("角色 %s 绑定菜单数 = %d, want %d", roleCode, n, totalMenus)
		}
	}
	userBoundRows, err := g.DB().Model("cl_role_menu rm").LeftJoin("cl_menu m", "m.id = rm.menu_id").Fields("m.name", "m.permission").Where("rm.role_id", roleIDs[consts.RoleUser]).All()
	if err != nil {
		t.Fatalf("query user menus: %v", err)
	}
	userBound := map[string]bool{}
	userPerms := map[string]bool{}
	for _, row := range userBoundRows {
		userBound[row["name"].String()] = true
		if perm := row["permission"].String(); perm != "" {
			userPerms[perm] = true
		}
	}
	wantUserBound := map[string]bool{"Dashboard": true, "DashboardHome": true, "Example": true, "ExampleArticle": true, "ExampleArticleList": true}
	if !sameSet(userBound, wantUserBound) {
		t.Fatalf("user 绑定菜单 = %v, want %v", sortedKeys(userBound), sortedKeys(wantUserBound))
	}
	wantUserPerms := map[string]bool{"example:article:list": true}
	if !sameSet(userPerms, wantUserPerms) {
		t.Fatalf("user 权限码 = %v, want %v", sortedKeys(userPerms), sortedKeys(wantUserPerms))
	}

	// 字典类型与数据。
	dictTypes := map[string]map[string]any{}
	typeRows, err := g.DB().Model("cl_dict_type").All()
	if err != nil {
		t.Fatalf("query dict types: %v", err)
	}
	for _, row := range typeRows {
		dictTypes[row["code"].String()] = map[string]any{"name": row["name"].String(), "status": row["status"].Int()}
	}
	for code, name := range map[string]string{"article_category": "文章分类", "common_status": "通用状态"} {
		dt, ok := dictTypes[code]
		if !ok {
			t.Fatalf("缺少字典类型 %s", code)
		}
		if dt["name"] != name || dt["status"] != 1 {
			t.Fatalf("字典类型 %s 不符: %#v", code, dt)
		}
	}
	expectDict := map[string]map[string]string{
		"article_category": {"tech": "技术", "product": "产品", "essay": "随笔"},
		"common_status":    {"1": "启用", "0": "禁用"},
	}
	for typeCode, wants := range expectDict {
		rows, err := g.DB().Model("cl_dict_data").Where("type_code", typeCode).All()
		if err != nil {
			t.Fatalf("query dict data %s: %v", typeCode, err)
		}
		got := map[string]string{}
		for _, row := range rows {
			got[row["value"].String()] = row["label"].String()
			if row["status"].Int() != 1 {
				t.Fatalf("字典数据 %s/%s status = %d", typeCode, row["value"].String(), row["status"].Int())
			}
		}
		if len(got) != len(wants) {
			t.Fatalf("字典 %s 数据 = %v, want %v", typeCode, got, wants)
		}
		for value, label := range wants {
			if got[value] != label {
				t.Fatalf("字典 %s 值 %s 标签 = %q, want %q", typeCode, value, got[value], label)
			}
		}
	}
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
