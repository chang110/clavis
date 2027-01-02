package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

func listMenus(t *testing.T, base, access, query string) []*model.MenuItem {
	t.Helper()
	url := base + "/api/v1/system/menus"
	if query != "" {
		url += "?" + query
	}
	status, _, res := doSystemRequest(t, http.MethodGet, url, nil, authHeader(access))
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("list menus query=%q status=%d res=%+v data=%s", query, status, res, res.Data)
	}
	var items []*model.MenuItem
	if strings.TrimSpace(string(res.Data)) != "null" {
		if err := json.Unmarshal(res.Data, &items); err != nil {
			t.Fatalf("decode menu tree %s: %v", res.Data, err)
		}
	}
	return items
}

func findMenuByID(items []*model.MenuItem, id int64) *model.MenuItem {
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.Id == id {
			return item
		}
		if found := findMenuByID(item.Children, id); found != nil {
			return found
		}
	}
	return nil
}

func findMenuByName(items []*model.MenuItem, name string) *model.MenuItem {
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.Name == name {
			return item
		}
		if found := findMenuByName(item.Children, name); found != nil {
			return found
		}
	}
	return nil
}

func menuNames(items []*model.MenuItem) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		if item != nil {
			names = append(names, item.Name)
		}
	}
	return names
}

func assertMenuNames(t *testing.T, items []*model.MenuItem, want ...string) {
	t.Helper()
	got := menuNames(items)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("menu names = %v, want %v", got, want)
	}
}

func decodeMenuItem(t *testing.T, data json.RawMessage) model.MenuItem {
	t.Helper()
	var item model.MenuItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode menu item %s: %v", data, err)
	}
	return item
}

func createMenuRequest(t *testing.T, base, access string, payload map[string]any) model.MenuItem {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/menus", payload, authHeader(access))
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create menu payload=%v status=%d res=%+v data=%s", payload, status, res, res.Data)
	}
	return decodeMenuItem(t, res.Data)
}

func updateMenuRequest(t *testing.T, base, access string, id int64, payload map[string]any) model.MenuItem {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/menus/%d", base, id), payload, authHeader(access))
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("update menu id=%d payload=%v status=%d res=%+v data=%s", id, payload, status, res, res.Data)
	}
	return decodeMenuItem(t, res.Data)
}

func deleteMenuRequest(t *testing.T, base, access string, id int64) {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/menus/%d", base, id), nil, authHeader(access))
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("delete menu id=%d status=%d res=%+v data=%s", id, status, res, res.Data)
	}
	if strings.TrimSpace(string(res.Data)) != "{}" {
		t.Fatalf("delete menu data = %s, want {}", res.Data)
	}
}

func assertAPIError(t *testing.T, status int, res apiResponse, wantStatus, wantCode int) {
	t.Helper()
	if status != wantStatus || res.Code != wantCode {
		t.Fatalf("status=%d code=%d message=%q, want status=%d code=%d", status, res.Code, res.Message, wantStatus, wantCode)
	}
	hasChineseMessage(t, res.Message)
}

func TestSystemMenu(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	var systemID, systemMenuID, systemRoleID, exampleID, testCatalogID, testMenuID, testButtonID, otherCatalogID int64

	t.Run("tree returns ordered top-level menus and children", func(t *testing.T) {
		all := listMenus(t, base, adminAccess, "")
		assertMenuNames(t, all, "Dashboard", "System", "Example")

		dashboard := findMenuByName(all, "Dashboard")
		if dashboard == nil || dashboard.ParentId != 0 || dashboard.Type != "catalog" || dashboard.Path != "/dashboard" {
			t.Fatalf("unexpected dashboard node: %+v", dashboard)
		}
		assertMenuNames(t, dashboard.Children, "DashboardHome")
		home := dashboard.Children[0]
		if home.Type != "menu" || home.Path != "index" || home.Component != "/dashboard/index" || home.AffixTab != 1 || home.KeepAlive != 1 {
			t.Fatalf("unexpected DashboardHome node: %+v", home)
		}

		system := findMenuByName(all, "System")
		if system == nil {
			t.Fatal("System not found")
		}
		systemID = system.Id
		assertMenuNames(t, system.Children, "SystemUser", "SystemRole", "SystemMenu", "SystemApi", "SystemDict")
		role := findMenuByName(system.Children, "SystemRole")
		if role == nil || role.Path != "role" || role.Component != "/system/role/index" || role.Icon != "lucide:shield" || role.Status != 1 {
			t.Fatalf("unexpected SystemRole node: %+v", role)
		}
		systemRoleID = role.Id
		assertMenuNames(t, role.Children, "SystemRoleList", "SystemRoleCreate", "SystemRoleUpdate", "SystemRoleDelete", "SystemRoleAssign")
		for _, button := range role.Children {
			if button.Type != "button" || button.Permission == "" {
				t.Fatalf("unexpected role button: %+v", button)
			}
		}
		menuNode := findMenuByName(system.Children, "SystemMenu")
		if menuNode == nil {
			t.Fatal("SystemMenu not found")
		}
		systemMenuID = menuNode.Id
		assertMenuNames(t, menuNode.Children, "SystemMenuList", "SystemMenuCreate", "SystemMenuUpdate", "SystemMenuDelete")

		example := findMenuByName(all, "Example")
		if example == nil {
			t.Fatal("Example not found")
		}
		exampleID = example.Id
		assertMenuNames(t, example.Children, "ExampleArticle")
		article := example.Children[0]
		assertMenuNames(t, article.Children, "ExampleArticleList", "ExampleArticleCreate", "ExampleArticleUpdate", "ExampleArticleDelete")
	})

	t.Run("keyword filter keeps ancestors and ignores button names", func(t *testing.T) {
		roleTree := listMenus(t, base, adminAccess, "keyword=role")
		assertMenuNames(t, roleTree, "System")
		if len(roleTree) == 1 {
			assertMenuNames(t, roleTree[0].Children, "SystemRole")
			if len(roleTree[0].Children) == 1 && len(roleTree[0].Children[0].Children) != 0 {
				t.Fatalf("keyword filter should not include buttons: %+v", roleTree[0].Children[0].Children)
			}
		}
		_ = exampleID

		articleTree := listMenus(t, base, adminAccess, "keyword=article")
		assertMenuNames(t, articleTree, "Example")
		if len(articleTree) == 1 {
			assertMenuNames(t, articleTree[0].Children, "ExampleArticle")
			if len(articleTree[0].Children) == 1 && len(articleTree[0].Children[0].Children) != 0 {
				t.Fatalf("keyword article should not include buttons: %+v", articleTree[0].Children[0].Children)
			}
		}

		empty := listMenus(t, base, adminAccess, "keyword=zzz-no-such-menu")
		if len(empty) != 0 {
			t.Fatalf("expected empty tree, got %+v", menuNames(empty))
		}
	})

	t.Run("status filter returns matching nodes and ancestors", func(t *testing.T) {
		disabled := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId":  systemID,
			"type":      "menu",
			"name":      "MenuFilterDisabled",
			"path":      "filter-disabled",
			"component": "/system/filter-disabled/index",
			"status":    0,
		})
		if disabled.Status != 0 {
			t.Fatalf("expected disabled status, got %+v", disabled)
		}
		tree := listMenus(t, base, adminAccess, "status=0")
		assertMenuNames(t, tree, "System")
		if len(tree) == 1 {
			assertMenuNames(t, tree[0].Children, "MenuFilterDisabled")
		}

		enabled := listMenus(t, base, adminAccess, "status=1")
		if findMenuByName(enabled, "MenuFilterDisabled") != nil {
			t.Fatalf("status=1 tree must not include disabled node")
		}
		if findMenuByName(enabled, "SystemRole") == nil {
			t.Fatalf("status=1 tree missing SystemRole")
		}

		deleteMenuRequest(t, base, adminAccess, disabled.Id)
	})

	t.Run("get single menu and missing id", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/menus/%d", base, systemRoleID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get menu status=%d res=%+v", status, res)
		}
		item := decodeMenuItem(t, res.Data)
		if item.Id != systemRoleID || item.ParentId != systemID || item.Name != "SystemRole" || item.Type != "menu" ||
			item.Path != "role" || item.Component != "/system/role/index" || item.Icon != "lucide:shield" || item.Status != 1 {
			t.Fatalf("unexpected menu item: %+v", item)
		}

		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/menus/99999999", nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
	})

	t.Run("create catalog menu button and validations", func(t *testing.T) {
		catalog := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId":   0,
			"type":       "catalog",
			"name":       "TestCatalog",
			"path":       "/test-catalog",
			"redirect":   "/test-catalog/test-menu",
			"icon":       "lucide:folder",
			"orderNo":    50,
			"permission": "",
		})
		if catalog.ParentId != 0 || catalog.Type != "catalog" || catalog.Name != "TestCatalog" || catalog.Status != 1 ||
			catalog.Hidden != 0 || catalog.KeepAlive != 0 || catalog.AffixTab != 0 || catalog.ForbiddenVisible != 0 {
			t.Fatalf("unexpected created catalog: %+v", catalog)
		}
		testCatalogID = catalog.Id

		menu := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId":  catalog.Id,
			"type":      "menu",
			"name":      "TestMenu",
			"path":      "test-menu",
			"component": "/test/test-menu/index",
			"orderNo":   10,
			"icon":      "lucide:menu",
		})
		if menu.ParentId != catalog.Id || menu.Type != "menu" || menu.Status != 1 {
			t.Fatalf("unexpected created menu: %+v", menu)
		}
		testMenuID = menu.Id

		button := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId":   menu.Id,
			"type":       "button",
			"name":       "TestMenuButton",
			"permission": "test:menu:list",
		})
		if button.ParentId != menu.Id || button.Type != "button" || button.Permission != "test:menu:list" || button.Status != 1 {
			t.Fatalf("unexpected created button: %+v", button)
		}
		testButtonID = button.Id

		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/menus", map[string]any{
			"parentId": 0, "type": "catalog", "name": "TestCatalog", "path": "/dup",
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		if !strings.Contains(res.Message, "已存在") {
			t.Fatalf("duplicate name message = %q", res.Message)
		}

		cases := []struct {
			name    string
			payload map[string]any
		}{
			{"invalid type", map[string]any{"parentId": 0, "type": "invalid", "name": "BadType"}},
			{"missing parent", map[string]any{"parentId": 99999999, "type": "catalog", "name": "BadParent"}},
			{"invalid status", map[string]any{"parentId": 0, "type": "catalog", "name": "BadStatus", "status": 2}},
			{"invalid hidden", map[string]any{"parentId": 0, "type": "catalog", "name": "BadHidden", "hidden": 2}},
			{"invalid keepAlive", map[string]any{"parentId": 0, "type": "catalog", "name": "BadKeepAlive", "keepAlive": 2}},
			{"invalid affixTab", map[string]any{"parentId": 0, "type": "catalog", "name": "BadAffixTab", "affixTab": 2}},
			{"invalid forbiddenVisible", map[string]any{"parentId": 0, "type": "catalog", "name": "BadForbidden", "forbiddenVisible": 2}},
		}
		for _, tc := range cases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/menus", tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}
	})

	t.Run("update fields parent and cycle detection", func(t *testing.T) {
		other := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId": 0, "type": "catalog", "name": "OtherCatalog", "path": "/other-catalog", "orderNo": 70,
		})
		otherCatalogID = other.Id

		updated := updateMenuRequest(t, base, adminAccess, testCatalogID, map[string]any{
			"parentId":  other.Id,
			"type":      "catalog",
			"name":      "TestCatalogRenamed",
			"path":      "/test-catalog",
			"redirect":  "/test-catalog/test-menu",
			"icon":      "lucide:layers",
			"orderNo":   60,
			"status":    1,
			"hidden":    1,
			"keepAlive": 1,
		})
		if updated.Id != testCatalogID || updated.ParentId != other.Id || updated.Name != "TestCatalogRenamed" ||
			updated.OrderNo != 60 || updated.Icon != "lucide:layers" || updated.AffixTab != 0 ||
			updated.Hidden != 1 || updated.KeepAlive != 1 || updated.ForbiddenVisible != 0 {
			t.Fatalf("unexpected updated catalog: %+v", updated)
		}

		preserved := updateMenuRequest(t, base, adminAccess, testCatalogID, map[string]any{
			"parentId": other.Id, "type": "catalog", "name": "TestCatalogRenamed",
			"path": "/test-catalog", "redirect": "/test-catalog/test-menu", "icon": "lucide:layers",
			"orderNo": 61, "status": 1,
		})
		if preserved.OrderNo != 61 || preserved.Hidden != 1 || preserved.KeepAlive != 1 {
			t.Fatalf("omitted flags should preserve current values: %+v", preserved)
		}

		buttonRenamed := updateMenuRequest(t, base, adminAccess, testButtonID, map[string]any{
			"parentId":   testMenuID,
			"type":       "button",
			"name":       "TestMenuButtonRenamed",
			"permission": "test:menu:write",
			"status":     1,
		})
		if buttonRenamed.Name != "TestMenuButtonRenamed" || buttonRenamed.Permission != "test:menu:write" {
			t.Fatalf("unexpected updated button: %+v", buttonRenamed)
		}

		tree := listMenus(t, base, adminAccess, "")
		otherNode := findMenuByID(tree, other.Id)
		if otherNode == nil {
			t.Fatal("OtherCatalog missing from tree")
		}
		assertMenuNames(t, otherNode.Children, "TestCatalogRenamed")
		if len(otherNode.Children) == 1 {
			assertMenuNames(t, otherNode.Children[0].Children, "TestMenu")
		}

		cycleCases := []struct {
			name    string
			id      int64
			payload map[string]any
		}{
			{"self parent", other.Id, map[string]any{
				"parentId": other.Id, "type": "catalog", "name": "OtherCatalog", "path": "/other-catalog", "status": 1,
			}},
			{"descendant parent", other.Id, map[string]any{
				"parentId": testMenuID, "type": "catalog", "name": "OtherCatalog", "path": "/other-catalog", "status": 1,
			}},
			{"missing parent", other.Id, map[string]any{
				"parentId": 99999999, "type": "catalog", "name": "OtherCatalog", "path": "/other-catalog", "status": 1,
			}},
		}
		for _, tc := range cycleCases {
			status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/menus/%d", base, tc.id), tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/menus/%d", base, testMenuID), map[string]any{
			"parentId": other.Id, "type": "catalog", "name": "TestCatalogRenamed", "path": "/test-catalog", "status": 1,
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/menus/%d", base, testMenuID), map[string]any{
			"parentId": testCatalogID, "type": "menu", "name": "TestMenu", "path": "test-menu", "component": "/test/test-menu/index",
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("missing status should fail: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/menus/%d", base, testMenuID), map[string]any{
			"parentId": testCatalogID, "type": "menu", "name": "TestMenu", "path": "test-menu", "status": 2,
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("invalid status should fail: status=%d res=%+v", status, res)
		}

		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			payload := map[string]any(nil)
			if method == http.MethodPut {
				payload = map[string]any{
					"parentId": 0, "type": "catalog", "name": "NoSuchMenu", "path": "/no-such-menu", "status": 1,
				}
			}
			status, _, res := doSystemRequest(t, method, base+"/api/v1/system/menus/99999999", payload, adminHeader)
			assertAPIError(t, status, res, http.StatusNotFound, 40400)
		}
	})

	t.Run("delete guards children cleans bindings and removes node", func(t *testing.T) {
		button := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId": testMenuID, "type": "button", "name": "DeleteMeButton", "permission": "test:menu:delete",
		})
		adminRoleID := roleIDByCode(t, "admin")
		if _, err := g.DB().Model("cl_role_menu").Data(g.Map{"role_id": adminRoleID, "menu_id": button.Id}).Insert(); err != nil {
			t.Fatalf("bind menu to role: %v", err)
		}
		count, err := g.DB().Model("cl_role_menu").Where("menu_id", button.Id).Count()
		if err != nil || count != 1 {
			t.Fatalf("role_menu bind count=%d err=%v", count, err)
		}

		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/menus/%d", base, testMenuID), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		if !strings.Contains(res.Message, "请先删除子菜单") {
			t.Fatalf("delete parent message = %q", res.Message)
		}

		deleteMenuRequest(t, base, adminAccess, button.Id)
		count, err = g.DB().Model("cl_role_menu").Where("menu_id", button.Id).Count()
		if err != nil || count != 0 {
			t.Fatalf("role_menu binding not cleaned: count=%d err=%v", count, err)
		}
		menuCount, err := g.DB().Model("cl_menu").Where("id", button.Id).Count()
		if err != nil || menuCount != 0 {
			t.Fatalf("menu row not deleted: count=%d err=%v", menuCount, err)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/menus/%d", base, button.Id), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)

		deleteMenuRequest(t, base, adminAccess, testButtonID)
		for _, id := range []int64{testMenuID, testCatalogID, otherCatalogID} {
			deleteMenuRequest(t, base, adminAccess, id)
		}
	})

	t.Run("new button permission appears in auth codes", func(t *testing.T) {
		button := createMenuRequest(t, base, adminAccess, map[string]any{
			"parentId": systemMenuID, "type": "button", "name": "Task6CodesButton", "permission": "probe:menu:test", "status": 1,
		})
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/auth/codes", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("codes status=%d res=%+v", status, res)
		}
		var codes []string
		if err := json.Unmarshal(res.Data, &codes); err != nil {
			t.Fatalf("decode codes %s: %v", res.Data, err)
		}
		found := false
		for _, code := range codes {
			if code == "probe:menu:test" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("new permission not returned by /auth/codes: %v", codes)
		}
		deleteMenuRequest(t, base, adminAccess, button.Id)
	})
}
