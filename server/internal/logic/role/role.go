// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：系统角色业务逻辑（分页列表、详情、创建、更新、删除、菜单/API 绑定查询与替换）与角色 DTO 映射。
//   - 该改哪里：角色字段/校验/权限规则变更改本文件并同步 api/system/v1/role.go 与 docs/extension.md；
//     菜单绑定依赖 cl_role_menu/cl_menu，API 绑定依赖 cl_role_api/cl_api，删除角色需同步清理四张关联表；
//     service 接口由 gf gen service 生成，controller 由 gf gen ctrl -m 生成。
//   - 禁止事项：不要允许删除或修改内置角色（super_admin/admin/user）的 code，也不要禁用 super_admin 角色；不要信任分配请求中的 id（必须过滤存在目标）；
//     不要在控制器写业务/SQL；不要绕过 GoFrame ORM 写方言 SQL。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package role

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

type sRole struct{}

var roleService = &sRole{}

// New 返回角色逻辑实例；service.RegisterRole 在 init 中注册。
func New() *sRole {
	return roleService
}

func init() {
	service.RegisterRole(New())
}

// List 返回角色分页列表，支持 code/name 关键字与状态过滤，按 sort 升序、id 升序。
func (s *sRole) List(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_role").Ctx(ctx)
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		m = m.Where("(code LIKE ? OR name LIKE ?)", like, like)
	}
	if req.Status != nil {
		m = m.Where("status", *req.Status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	rows, err := m.Order("sort ASC, id ASC").Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	items := make([]*model.RoleItem, 0, len(rows))
	for _, row := range rows {
		var e entity.ClRole
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		items = append(items, toRoleItem(e))
	}
	return &model.RoleListResult{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Get 返回单个角色；不存在时返回 40400。
func (s *sRole) Get(ctx context.Context, req *v1.RoleGetReq) (res *v1.RoleGetRes, err error) {
	return s.getRoleItem(ctx, req.Id)
}

// Create 校验编码唯一与名称必填后创建角色。
func (s *sRole) Create(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	code, err := normalizeRoleCode(req.Code)
	if err != nil {
		return nil, err
	}
	name, err := normalizeRoleName(req.Name)
	if err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	count, err := g.DB().Model("cl_role").Ctx(ctx).Where("code", code).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "角色编码已存在")
	}
	result, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{
		"code":   code,
		"name":   name,
		"sort":   req.Sort,
		"status": status,
		"remark": req.Remark,
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getRoleItem(ctx, newID)
}

// Update 更新角色字段；禁止修改内置角色（super_admin/admin/user）的 code，禁止禁用 super_admin，编码唯一忽略自身。
func (s *sRole) Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	existing, err := s.getRoleEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	code, err := normalizeRoleCode(req.Code)
	if err != nil {
		return nil, err
	}
	name, err := normalizeRoleName(req.Name)
	if err != nil {
		return nil, err
	}
	if isBuiltinRoleCode(existing.Code) && code != existing.Code {
		return nil, gerror.NewCode(consts.CodeBusiness, "内置角色不允许修改编码")
	}
	count, err := g.DB().Model("cl_role").Ctx(ctx).Where("code", code).Where("id <> ?", req.Id).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "角色编码已存在")
	}
	status := existing.Status
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if existing.Code == consts.RoleSuperAdmin && status != 1 {
		return nil, gerror.NewCode(consts.CodeBusiness, "内置超级管理员角色不允许禁用")
	}
	if _, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{
		"code":       code,
		"name":       name,
		"sort":       req.Sort,
		"status":     status,
		"remark":     req.Remark,
		"updated_at": gtime.Now(),
	}).Where("id", req.Id).Update(); err != nil {
		return nil, err
	}
	return s.getRoleItem(ctx, req.Id)
}

// Delete 拒绝删除内置角色（super_admin/admin/user），并在事务中清理角色及用户/菜单/API 关联。
func (s *sRole) Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	existing, err := s.getRoleEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if isBuiltinRoleCode(existing.Code) {
		return nil, gerror.NewCode(consts.CodeBusiness, "内置角色不允许删除")
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, table := range []string{"cl_user_role", "cl_role_menu", "cl_role_api"} {
			if _, err := tx.Model(table).Ctx(ctx).Where("role_id", req.Id).Delete(); err != nil {
				return err
			}
		}
		_, err := tx.Model("cl_role").Ctx(ctx).Where("id", req.Id).Delete()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// GetMenus 返回角色已绑定的菜单 id（升序）；角色不存在时返回 40400。
func (s *sRole) GetMenus(ctx context.Context, req *v1.RoleMenusReq) (res *v1.RoleMenusRes, err error) {
	if _, err := s.getRoleEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	ids, err := s.boundIDs(ctx, "cl_role_menu", "menu_id", req.Id)
	if err != nil {
		return nil, err
	}
	return &model.RoleMenusResult{MenuIds: ids}, nil
}

// UpdateMenus 以请求中的 menuIds 替换角色菜单绑定，过滤不存在与重复 id。
func (s *sRole) UpdateMenus(ctx context.Context, req *v1.RoleUpdateMenusReq) (res *v1.RoleUpdateMenusRes, err error) {
	if _, err := s.getRoleEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	validIDs, err := filterExistingIDs(ctx, "cl_menu", req.MenuIds)
	if err != nil {
		return nil, err
	}
	if err := s.replaceBindings(ctx, "cl_role_menu", "menu_id", req.Id, validIDs); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// GetApis 返回角色已绑定的 API id（升序）；角色不存在时返回 40400。
func (s *sRole) GetApis(ctx context.Context, req *v1.RoleApisReq) (res *v1.RoleApisRes, err error) {
	if _, err := s.getRoleEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	ids, err := s.boundIDs(ctx, "cl_role_api", "api_id", req.Id)
	if err != nil {
		return nil, err
	}
	return &model.RoleApisResult{ApiIds: ids}, nil
}

// UpdateApis 以请求中的 apiIds 替换角色 API 绑定，过滤不存在与重复 id。
func (s *sRole) UpdateApis(ctx context.Context, req *v1.RoleUpdateApisReq) (res *v1.RoleUpdateApisRes, err error) {
	if _, err := s.getRoleEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	validIDs, err := filterExistingIDs(ctx, "cl_api", req.ApiIds)
	if err != nil {
		return nil, err
	}
	if err := s.replaceBindings(ctx, "cl_role_api", "api_id", req.Id, validIDs); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

func isBuiltinRoleCode(code string) bool {
	switch code {
	case consts.RoleSuperAdmin, consts.RoleAdmin, consts.RoleUser:
		return true
	default:
		return false
	}
}

func normalizeRoleCode(raw string) (string, error) {
	code := strings.TrimSpace(raw)
	if code == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "请输入角色编码")
	}
	return code, nil
}

func normalizeRoleName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "请输入角色名称")
	}
	return name, nil
}

func (s *sRole) getRoleEntity(ctx context.Context, id int64) (*entity.ClRole, error) {
	record, err := g.DB().Model("cl_role").Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	var e entity.ClRole
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sRole) getRoleItem(ctx context.Context, id int64) (*model.RoleItem, error) {
	e, err := s.getRoleEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toRoleItem(*e), nil
}

func toRoleItem(e entity.ClRole) *model.RoleItem {
	return &model.RoleItem{
		Id:        int64(e.Id),
		Code:      e.Code,
		Name:      e.Name,
		Sort:      e.Sort,
		Status:    e.Status,
		Remark:    e.Remark,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func (s *sRole) boundIDs(ctx context.Context, table, column string, roleID int64) ([]int64, error) {
	rows, err := g.DB().Model(table).Ctx(ctx).Fields(column).Where("role_id", roleID).Order(column + " ASC").All()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row[column].Int64())
	}
	return ids, nil
}

func filterExistingIDs(ctx context.Context, table string, ids []int64) ([]int64, error) {
	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return unique, nil
	}
	rows, err := g.DB().Model(table).Ctx(ctx).Fields("id").WhereIn("id", unique).Order("id ASC").All()
	if err != nil {
		return nil, err
	}
	valid := make([]int64, 0, len(rows))
	for _, row := range rows {
		valid = append(valid, row["id"].Int64())
	}
	return valid, nil
}

func (s *sRole) replaceBindings(ctx context.Context, table, column string, roleID int64, ids []int64) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(table).Ctx(ctx).Where("role_id", roleID).Delete(); err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.Model(table).Ctx(ctx).Data(g.Map{
				"role_id": roleID,
				column:    id,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
}
