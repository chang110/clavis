// 约定（详见 docs/database.md 与 docs/extension.md）：
//   - 职责：写入系统管理内置角色、菜单/按钮权限、字典与种子管理员账号，由 db:init 调用。
//   - 该改哪里：新增菜单/按钮/权限码在 seedSystemMenus 中维护，角色绑定在 roleMenuBindings 中维护；
//     权限码必须同步 docs/permissions.md（CI 校验一致）。
//   - 禁止事项：禁止写表结构；禁止依赖固定自增 ID（父子/绑定关系一律按 name/code 查询真实 ID）；
//     所有写入必须按唯一键判重、保持幂等，并放在同一事务内。
//   - 相关文档：docs/database.md、docs/permissions.md、docs/extension.md、
//     docs/superpowers/specs/2027-01-01-clavis-design.md §4.4/§4.6。
package seed

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	"github.com/chang110/clavis/internal/consts"
)

// seedMenuItem 描述一个菜单/目录/按钮节点；Children 递归挂载，父 ID 运行时按 name 查询得到。
type seedMenuItem struct {
	Name       string
	Type       string
	Path       string
	Component  string
	Redirect   string
	Icon       string
	OrderNo    int
	Permission string
	AffixTab   int
	KeepAlive  int
	Children   []seedMenuItem
}

// seedDictItem 描述一条字典数据。
type seedDictItem struct {
	Label string
	Value string
	Sort  int
}

// seedDictType 描述一个字典类型及其数据。
type seedDictType struct {
	Code  string
	Name  string
	Items []seedDictItem
}

type seedRole struct {
	Code   string
	Name   string
	Sort   int
	Remark string
}

// SeedSystem 幂等写入系统管理种子数据：角色、菜单（含按钮权限）、字典、默认管理员。
func SeedSystem(ctx context.Context) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		roleIDs := make(map[string]int64, 3)
		for _, role := range seedSystemRoles() {
			id, err := ensureRole(ctx, tx, role)
			if err != nil {
				return err
			}
			roleIDs[role.Code] = id
		}

		menuIDs := make(map[string]int64)
		var allMenuNames []string
		for _, item := range seedSystemMenus() {
			if err := ensureMenuTree(ctx, tx, 0, item, menuIDs, &allMenuNames); err != nil {
				return err
			}
		}

		bindings := map[string][]string{
			consts.RoleSuperAdmin: allMenuNames,
			consts.RoleAdmin:      allMenuNames,
			consts.RoleUser:       {"Dashboard", "DashboardHome", "Example", "ExampleArticle", "ExampleArticleList"},
		}
		for _, roleCode := range []string{consts.RoleSuperAdmin, consts.RoleAdmin, consts.RoleUser} {
			roleID := roleIDs[roleCode]
			for _, menuName := range bindings[roleCode] {
				menuID, ok := menuIDs[menuName]
				if !ok {
					return fmt.Errorf("角色 %s 绑定的菜单 %s 未定义", roleCode, menuName)
				}
				if err := ensureRoleMenu(ctx, tx, roleID, menuID); err != nil {
					return err
				}
			}
		}

		for _, dt := range seedSystemDicts() {
			if _, err := ensureDictType(ctx, tx, dt); err != nil {
				return err
			}
			for _, item := range dt.Items {
				if err := ensureDictData(ctx, tx, dt.Code, item); err != nil {
					return err
				}
			}
		}

		userID, err := ensureAdminUser(ctx, tx)
		if err != nil {
			return err
		}
		if err := ensureUserRole(ctx, tx, userID, roleIDs[consts.RoleSuperAdmin]); err != nil {
			return err
		}
		return nil
	})
}

func seedSystemRoles() []seedRole {
	return []seedRole{
		{Code: consts.RoleSuperAdmin, Name: "超级管理员", Sort: 0, Remark: "内置超级管理员角色，绕过全部权限校验"},
		{Code: consts.RoleAdmin, Name: "管理员", Sort: 1, Remark: "管理员角色，默认拥有系统管理权限"},
		{Code: consts.RoleUser, Name: "普通用户", Sort: 2, Remark: "普通用户角色，仅示例模块只读"},
	}
}

func seedSystemMenus() []seedMenuItem {
	button := func(name, permission string) seedMenuItem {
		return seedMenuItem{Name: name, Type: "button", Permission: permission}
	}
	return []seedMenuItem{
		{
			Name: "Dashboard", Type: "catalog", Path: "/dashboard", Redirect: "/dashboard/index", OrderNo: 0,
			Children: []seedMenuItem{
				{Name: "DashboardHome", Type: "menu", Path: "index", Component: "/dashboard/index", OrderNo: 0, AffixTab: 1, KeepAlive: 1},
			},
		},
		{
			Name: "System", Type: "catalog", Path: "/system", Redirect: "/system/user", OrderNo: 10,
			Children: []seedMenuItem{
				{
					Name: "SystemUser", Type: "menu", Path: "user", Component: "/system/user/index", Icon: "lucide:users", OrderNo: 1,
					Children: []seedMenuItem{
						button("SystemUserList", "system:user:list"),
						button("SystemUserCreate", "system:user:create"),
						button("SystemUserUpdate", "system:user:update"),
						button("SystemUserDelete", "system:user:delete"),
						button("SystemUserResetPassword", "system:user:reset-password"),
					},
				},
				{
					Name: "SystemRole", Type: "menu", Path: "role", Component: "/system/role/index", Icon: "lucide:shield", OrderNo: 2,
					Children: []seedMenuItem{
						button("SystemRoleList", "system:role:list"),
						button("SystemRoleCreate", "system:role:create"),
						button("SystemRoleUpdate", "system:role:update"),
						button("SystemRoleDelete", "system:role:delete"),
						button("SystemRoleAssign", "system:role:assign"),
					},
				},
				{
					Name: "SystemMenu", Type: "menu", Path: "menu", Component: "/system/menu/index", Icon: "lucide:menu", OrderNo: 3,
					Children: []seedMenuItem{
						button("SystemMenuList", "system:menu:list"),
						button("SystemMenuCreate", "system:menu:create"),
						button("SystemMenuUpdate", "system:menu:update"),
						button("SystemMenuDelete", "system:menu:delete"),
					},
				},
				{
					Name: "SystemApi", Type: "menu", Path: "api", Component: "/system/api/index", Icon: "lucide:plug", OrderNo: 4,
					Children: []seedMenuItem{
						button("SystemApiList", "system:api:list"),
						button("SystemApiCreate", "system:api:create"),
						button("SystemApiUpdate", "system:api:update"),
						button("SystemApiDelete", "system:api:delete"),
						button("SystemApiSync", "system:api:sync"),
					},
				},
				{
					Name: "SystemDict", Type: "menu", Path: "dict", Component: "/system/dict/index", Icon: "lucide:book-open", OrderNo: 5,
					Children: []seedMenuItem{
						button("SystemDictList", "system:dict:list"),
						button("SystemDictCreate", "system:dict:create"),
						button("SystemDictUpdate", "system:dict:update"),
						button("SystemDictDelete", "system:dict:delete"),
					},
				},
			},
		},
		{
			Name: "Example", Type: "catalog", Path: "/example", Redirect: "/example/article", OrderNo: 20,
			Children: []seedMenuItem{
				{
					Name: "ExampleArticle", Type: "menu", Path: "article", Component: "/example/article/index", OrderNo: 1,
					Children: []seedMenuItem{
						button("ExampleArticleList", "example:article:list"),
						button("ExampleArticleCreate", "example:article:create"),
						button("ExampleArticleUpdate", "example:article:update"),
						button("ExampleArticleDelete", "example:article:delete"),
					},
				},
			},
		},
	}
}

func seedSystemDicts() []seedDictType {
	return []seedDictType{
		{
			Code: "article_category", Name: "文章分类",
			Items: []seedDictItem{
				{Label: "技术", Value: "tech", Sort: 1},
				{Label: "产品", Value: "product", Sort: 2},
				{Label: "随笔", Value: "essay", Sort: 3},
			},
		},
		{
			Code: "common_status", Name: "通用状态",
			Items: []seedDictItem{
				{Label: "启用", Value: "1", Sort: 1},
				{Label: "禁用", Value: "0", Sort: 2},
			},
		},
	}
}

func ensureRole(ctx context.Context, tx gdb.TX, role seedRole) (int64, error) {
	v, err := tx.Model("cl_role").Ctx(ctx).Where("code", role.Code).Value("id")
	if err != nil {
		return 0, err
	}
	if id := v.Int64(); id > 0 {
		return id, nil
	}
	res, err := tx.Model("cl_role").Ctx(ctx).Data(g.Map{
		"code": role.Code, "name": role.Name, "sort": role.Sort, "status": 1, "remark": role.Remark,
	}).Insert()
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ensureMenuTree(ctx context.Context, tx gdb.TX, parentID int64, item seedMenuItem, ids map[string]int64, order *[]string) error {
	if _, exists := ids[item.Name]; exists {
		return fmt.Errorf("菜单 name 重复: %s", item.Name)
	}
	v, err := tx.Model("cl_menu").Ctx(ctx).Where("name", item.Name).Value("id")
	if err != nil {
		return err
	}
	id := v.Int64()
	if id == 0 {
		res, err := tx.Model("cl_menu").Ctx(ctx).Data(g.Map{
			"parent_id": parentID, "type": item.Type, "name": item.Name, "path": item.Path,
			"component": item.Component, "redirect": item.Redirect, "icon": item.Icon,
			"order_no": item.OrderNo, "permission": item.Permission, "status": 1,
			"hidden": 0, "keep_alive": item.KeepAlive, "affix_tab": item.AffixTab, "forbidden_visible": 0,
		}).Insert()
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return err
		}
	}
	ids[item.Name] = id
	*order = append(*order, item.Name)
	for _, child := range item.Children {
		if err := ensureMenuTree(ctx, tx, id, child, ids, order); err != nil {
			return err
		}
	}
	return nil
}

func ensureRoleMenu(ctx context.Context, tx gdb.TX, roleID, menuID int64) error {
	n, err := tx.Model("cl_role_menu").Ctx(ctx).Where("role_id", roleID).Where("menu_id", menuID).Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err = tx.Model("cl_role_menu").Ctx(ctx).Data(g.Map{"role_id": roleID, "menu_id": menuID}).Insert()
	return err
}

func ensureDictType(ctx context.Context, tx gdb.TX, dt seedDictType) (int64, error) {
	v, err := tx.Model("cl_dict_type").Ctx(ctx).Where("code", dt.Code).Value("id")
	if err != nil {
		return 0, err
	}
	if id := v.Int64(); id > 0 {
		return id, nil
	}
	res, err := tx.Model("cl_dict_type").Ctx(ctx).Data(g.Map{"code": dt.Code, "name": dt.Name, "status": 1}).Insert()
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ensureDictData(ctx context.Context, tx gdb.TX, typeCode string, item seedDictItem) error {
	n, err := tx.Model("cl_dict_data").Ctx(ctx).Where("type_code", typeCode).Where("value", item.Value).Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err = tx.Model("cl_dict_data").Ctx(ctx).Data(g.Map{
		"type_code": typeCode, "label": item.Label, "value": item.Value, "sort": item.Sort, "status": 1,
	}).Insert()
	return err
}

func ensureAdminUser(ctx context.Context, tx gdb.TX) (int64, error) {
	username := consts.BuiltinAdminUsername
	v, err := tx.Model("cl_user").Ctx(ctx).Where("username", username).Value("id")
	if err != nil {
		return 0, err
	}
	if id := v.Int64(); id > 0 {
		return id, nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := tx.Model("cl_user").Ctx(ctx).Data(g.Map{
		"username": username, "password": string(hash), "nickname": "超级管理员", "status": 1, "remark": "内置管理员账号",
	}).Insert()
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ensureUserRole(ctx context.Context, tx gdb.TX, userID, roleID int64) error {
	n, err := tx.Model("cl_user_role").Ctx(ctx).Where("user_id", userID).Where("role_id", roleID).Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err = tx.Model("cl_user_role").Ctx(ctx).Data(g.Map{"user_id": userID, "role_id": roleID}).Insert()
	return err
}

// EnsureDefaultRoleAPIBindings 幂等补齐内置角色的默认 API 绑定：admin 绑定全部 cl_api，
// user 绑定登录即可接口与示例只读接口；尚未注册的接口跳过，重复执行不产生重复绑定。
func EnsureDefaultRoleAPIBindings(ctx context.Context) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		roleIDs := make(map[string]int64, 2)
		for _, code := range []string{consts.RoleAdmin, consts.RoleUser} {
			v, err := tx.Model("cl_role").Ctx(ctx).Where("code", code).Value("id")
			if err != nil {
				return err
			}
			id := v.Int64()
			if id == 0 {
				return fmt.Errorf("默认角色 %s 不存在", code)
			}
			roleIDs[code] = id
		}
		bind := func(roleID, apiID int64) error {
			n, err := tx.Model("cl_role_api").Ctx(ctx).Where("role_id", roleID).Where("api_id", apiID).Count()
			if err != nil {
				return err
			}
			if n > 0 {
				return nil
			}
			_, err = tx.Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": roleID, "api_id": apiID}).Insert()
			return err
		}
		adminApis, err := tx.Model("cl_api").Ctx(ctx).Fields("id").All()
		if err != nil {
			return err
		}
		for _, row := range adminApis {
			if err := bind(roleIDs[consts.RoleAdmin], row["id"].Int64()); err != nil {
				return err
			}
		}
		userAPIs := []struct {
			Method string
			Path   string
		}{
			{"GET", "/api/v1/auth/codes"},
			{"POST", "/api/v1/auth/logout"},
			{"GET", "/api/v1/user/info"},
			{"GET", "/api/v1/menu/all"},
			{"GET", "/api/v1/system/stats"},
			{"GET", "/api/v1/system/dicts/{typeCode}"},
			{"GET", "/api/v1/example/articles"},
			{"GET", "/api/v1/example/articles/{id}"},
		}
		for _, target := range userAPIs {
			v, err := tx.Model("cl_api").Ctx(ctx).Where("method", target.Method).Where("path", target.Path).Value("id")
			if err != nil {
				return err
			}
			if id := v.Int64(); id > 0 {
				if err := bind(roleIDs[consts.RoleUser], id); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
