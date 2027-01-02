// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：系统菜单业务逻辑（树查询、详情、创建、更新、删除）与菜单 DTO 映射。
//   - 该改哪里：菜单字段/校验/树构造规则变更改本文件并同步 api/system/v1/menu.go 与 docs/extension.md；
//     菜单被 cl_role_menu 引用，删除菜单需在事务中清理绑定；父子关系与环检测在本文件维护；
//     service 接口由 gf gen service 生成，controller 由 gf gen ctrl -m 生成。
//   - 禁止事项：不要在控制器写业务/SQL；不要绕过 GoFrame ORM 写方言 SQL；
//     不要允许父节点指向自身或后代，不要在删除仍有子节点的菜单时级联删除。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package menu

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/service"
)

type sMenu struct{}

var menuService = &sMenu{}

// New 返回菜单逻辑实例；service.RegisterMenu 在 init 中注册。
func New() *sMenu {
	return menuService
}

func init() {
	service.RegisterMenu(New())
}

// List 返回菜单树；keyword 匹配非按钮节点的名称/路径/组件，status 过滤命中节点并保留祖先。
func (s *sMenu) List(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error) {
	rows, err := g.DB().Model("cl_menu").Ctx(ctx).Order("order_no ASC, id ASC").All()
	if err != nil {
		return nil, err
	}
	nodes := make([]*entity.ClMenu, 0, len(rows))
	byID := make(map[int64]*entity.ClMenu, len(rows))
	for _, row := range rows {
		var e entity.ClMenu
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		nodes = append(nodes, &e)
		byID[int64(e.Id)] = &e
	}

	keyword := strings.ToLower(strings.TrimSpace(req.Keyword))
	filtered := keyword != "" || req.Status != nil
	included := make(map[int64]bool, len(nodes))
	if !filtered {
		for _, e := range nodes {
			included[int64(e.Id)] = true
		}
	} else {
		for _, e := range nodes {
			if keyword != "" {
				// 按钮节点多以页面名加后缀命名，不参与关键字匹配，避免搜索页面时混入权限按钮。
				if e.Type == "button" {
					continue
				}
				if !strings.Contains(strings.ToLower(e.Name), keyword) &&
					!strings.Contains(strings.ToLower(e.Path), keyword) &&
					!strings.Contains(strings.ToLower(e.Component), keyword) {
					continue
				}
			}
			if req.Status != nil && e.Status != *req.Status {
				continue
			}
			cur := int64(e.Id)
			for cur != 0 && !included[cur] {
				included[cur] = true
				parent := byID[cur]
				if parent == nil {
					break
				}
				cur = parent.ParentId
			}
		}
	}

	var build func(parentID int64) []*model.MenuItem
	build = func(parentID int64) []*model.MenuItem {
		var children []*model.MenuItem
		for _, e := range nodes {
			if !included[int64(e.Id)] || e.ParentId != parentID {
				continue
			}
			item := toMenuItem(*e)
			item.Children = build(int64(e.Id))
			children = append(children, item)
		}
		return children
	}
	tree := build(0)
	if tree == nil {
		tree = []*model.MenuItem{}
	}
	result := v1.MenuListRes(tree)
	return &result, nil
}

// Get 返回单个菜单；不存在时返回 40400。
func (s *sMenu) Get(ctx context.Context, req *v1.MenuGetReq) (res *v1.MenuGetRes, err error) {
	return s.getMenuItem(ctx, req.Id)
}

// Create 校验类型/父节点/名称唯一/开关取值后创建菜单。
func (s *sMenu) Create(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error) {
	name, err := normalizeMenuName(req.Name)
	if err != nil {
		return nil, err
	}
	menuType, err := normalizeMenuType(req.Type)
	if err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, req.ParentId, 0); err != nil {
		return nil, err
	}
	if err := s.ensureMenuNameUnique(ctx, name, 0); err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	hidden, err := normalizeMenuFlag(req.Hidden, 0)
	if err != nil {
		return nil, err
	}
	keepAlive, err := normalizeMenuFlag(req.KeepAlive, 0)
	if err != nil {
		return nil, err
	}
	affixTab, err := normalizeMenuFlag(req.AffixTab, 0)
	if err != nil {
		return nil, err
	}
	forbiddenVisible, err := normalizeMenuFlag(req.ForbiddenVisible, 0)
	if err != nil {
		return nil, err
	}
	result, err := g.DB().Model("cl_menu").Ctx(ctx).Data(g.Map{
		"parent_id":         req.ParentId,
		"type":              menuType,
		"name":              name,
		"path":              strings.TrimSpace(req.Path),
		"component":         strings.TrimSpace(req.Component),
		"redirect":          strings.TrimSpace(req.Redirect),
		"icon":              strings.TrimSpace(req.Icon),
		"order_no":          req.OrderNo,
		"permission":        strings.TrimSpace(req.Permission),
		"status":            status,
		"hidden":            hidden,
		"keep_alive":        keepAlive,
		"affix_tab":         affixTab,
		"forbidden_visible": forbiddenVisible,
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getMenuItem(ctx, newID)
}

// Update 更新菜单；校验父节点非自身/后代，名称唯一忽略自身，状态必填，未传开关保持当前值。
func (s *sMenu) Update(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error) {
	existing, err := s.getMenuEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	name, err := normalizeMenuName(req.Name)
	if err != nil {
		return nil, err
	}
	menuType, err := normalizeMenuType(req.Type)
	if err != nil {
		return nil, err
	}
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if err := s.validateParent(ctx, req.ParentId, req.Id); err != nil {
		return nil, err
	}
	if err := s.ensureMenuNameUnique(ctx, name, req.Id); err != nil {
		return nil, err
	}
	hidden, err := normalizeMenuFlag(req.Hidden, existing.Hidden)
	if err != nil {
		return nil, err
	}
	keepAlive, err := normalizeMenuFlag(req.KeepAlive, existing.KeepAlive)
	if err != nil {
		return nil, err
	}
	affixTab, err := normalizeMenuFlag(req.AffixTab, existing.AffixTab)
	if err != nil {
		return nil, err
	}
	forbiddenVisible, err := normalizeMenuFlag(req.ForbiddenVisible, existing.ForbiddenVisible)
	if err != nil {
		return nil, err
	}
	if _, err := g.DB().Model("cl_menu").Ctx(ctx).Data(g.Map{
		"parent_id":         req.ParentId,
		"type":              menuType,
		"name":              name,
		"path":              strings.TrimSpace(req.Path),
		"component":         strings.TrimSpace(req.Component),
		"redirect":          strings.TrimSpace(req.Redirect),
		"icon":              strings.TrimSpace(req.Icon),
		"order_no":          req.OrderNo,
		"permission":        strings.TrimSpace(req.Permission),
		"status":            *req.Status,
		"hidden":            hidden,
		"keep_alive":        keepAlive,
		"affix_tab":         affixTab,
		"forbidden_visible": forbiddenVisible,
		"updated_at":        gtime.Now(),
	}).Where("id", req.Id).Update(); err != nil {
		return nil, err
	}
	return s.getMenuItem(ctx, req.Id)
}

// Delete 拒绝删除仍有子节点的菜单，并在事务中清理 cl_role_menu 绑定与菜单行。
func (s *sMenu) Delete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error) {
	if _, err := s.getMenuEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	childCount, err := g.DB().Model("cl_menu").Ctx(ctx).Where("parent_id", req.Id).Count()
	if err != nil {
		return nil, err
	}
	if childCount > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "请先删除子菜单")
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("cl_role_menu").Ctx(ctx).Where("menu_id", req.Id).Delete(); err != nil {
			return err
		}
		_, err := tx.Model("cl_menu").Ctx(ctx).Where("id", req.Id).Delete()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

func normalizeMenuName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "请输入菜单名称")
	}
	return name, nil
}

func normalizeMenuType(raw string) (string, error) {
	menuType := strings.TrimSpace(raw)
	if menuType != "catalog" && menuType != "menu" && menuType != "button" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "菜单类型不合法")
	}
	return menuType, nil
}

func normalizeMenuFlag(raw *int, fallback int) (int, error) {
	if raw == nil {
		return fallback, nil
	}
	if *raw != 0 && *raw != 1 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "菜单开关只能为0或1")
	}
	return *raw, nil
}

func (s *sMenu) validateParent(ctx context.Context, parentID, selfID int64) error {
	if parentID < 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "父菜单不存在")
	}
	if parentID == 0 {
		return nil
	}
	if selfID > 0 && parentID == selfID {
		return gerror.NewCode(consts.CodeInvalidParam, "父菜单不能是自身")
	}
	rows, err := g.DB().Model("cl_menu").Ctx(ctx).Fields("id", "parent_id").All()
	if err != nil {
		return err
	}
	parents := make(map[int64]int64, len(rows))
	for _, row := range rows {
		parents[row["id"].Int64()] = row["parent_id"].Int64()
	}
	if _, ok := parents[parentID]; !ok {
		return gerror.NewCode(consts.CodeInvalidParam, "父菜单不存在")
	}
	cur := parentID
	visited := make(map[int64]bool)
	for cur != 0 && !visited[cur] {
		if selfID > 0 && cur == selfID {
			return gerror.NewCode(consts.CodeInvalidParam, "父菜单不能是自身或其后代")
		}
		visited[cur] = true
		cur = parents[cur]
	}
	return nil
}

func (s *sMenu) ensureMenuNameUnique(ctx context.Context, name string, excludeID int64) error {
	m := g.DB().Model("cl_menu").Ctx(ctx).Where("name", name)
	if excludeID > 0 {
		m = m.Where("id <> ?", excludeID)
	}
	count, err := m.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(consts.CodeBusiness, "菜单名称已存在")
	}
	return nil
}

func (s *sMenu) getMenuEntity(ctx context.Context, id int64) (*entity.ClMenu, error) {
	record, err := g.DB().Model("cl_menu").Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	var e entity.ClMenu
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sMenu) getMenuItem(ctx context.Context, id int64) (*model.MenuItem, error) {
	e, err := s.getMenuEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toMenuItem(*e), nil
}

func toMenuItem(e entity.ClMenu) *model.MenuItem {
	return &model.MenuItem{
		Id:               int64(e.Id),
		ParentId:         e.ParentId,
		Type:             e.Type,
		Name:             e.Name,
		Path:             e.Path,
		Component:        e.Component,
		Redirect:         e.Redirect,
		Icon:             e.Icon,
		OrderNo:          e.OrderNo,
		Permission:       e.Permission,
		Status:           e.Status,
		Hidden:           e.Hidden,
		KeepAlive:        e.KeepAlive,
		AffixTab:         e.AffixTab,
		ForbiddenVisible: e.ForbiddenVisible,
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
	}
}
