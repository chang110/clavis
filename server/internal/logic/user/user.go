// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：系统用户管理业务逻辑（分页列表、详情、创建、更新、软删除、重置密码、启停用）与用户 DTO 映射。
//   - 该改哪里：用户字段/校验/权限规则变更改本文件并同步 api/system/v1/user.go 与 docs/extension.md；
//     角色绑定查询依赖 cl_role/cl_user_role；当前登录用户从 model.UserFromCtx(ctx) 获取；
//     service 接口由 gf gen service 生成，controller 由 gf gen ctrl -m 生成。
//   - 禁止事项：不要在响应中返回 password 哈希；不要物理删除用户（写 deleted_at）；
//     不要允许删除/禁用自己或内置 admin、移除 admin 的 super_admin 角色；不要绕过 GoFrame ORM 写方言 SQL。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package user

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/crypto/bcrypt"

	v1 "github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/service"
)

type sUser struct{}

var userService = &sUser{}

// New 返回用户逻辑实例；service.RegisterUser 在 init 中注册。
func New() *sUser {
	return userService
}

func init() {
	service.RegisterUser(New())
}

// List 返回排除软删除用户的分页列表，支持关键字、状态、角色过滤，按 id 倒序。
func (s *sUser) List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_user u").Ctx(ctx).WhereNull("u.deleted_at")
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		m = m.Where("(u.username LIKE ? OR u.nickname LIKE ? OR u.email LIKE ? OR u.phone LIKE ?)", like, like, like, like)
	}
	if req.Status != nil {
		m = m.Where("u.status", *req.Status)
	}
	if req.RoleId > 0 {
		m = m.InnerJoin("cl_user_role ur", "ur.user_id = u.id").Where("ur.role_id", req.RoleId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	rows, err := m.Fields("u.*").Order("u.id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	items := make([]*model.UserItem, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	entities := make([]entity.ClUser, 0, len(rows))
	for _, row := range rows {
		var e entity.ClUser
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		entities = append(entities, e)
		ids = append(ids, int64(e.Id))
	}
	roleMap, err := s.userRoleMap(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, e := range entities {
		items = append(items, toUserItem(e, roleMap[int64(e.Id)]))
	}
	return &model.UserListResult{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Get 返回单个未删除用户及其角色绑定；不存在时返回 40400。
func (s *sUser) Get(ctx context.Context, req *v1.UserGetReq) (res *v1.UserGetRes, err error) {
	return s.getUserItem(ctx, req.Id)
}

// Create 校验用户名唯一（含软删除行）、角色存在与密码后创建用户及角色绑定。
func (s *sUser) Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "请输入用户名")
	}
	if n := utf8.RuneCountInString(username); n < 3 || n > 32 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "用户名长度必须在3到32位之间")
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}
	count, err := g.DB().Model("cl_user").Ctx(ctx).Unscoped().Where("username", username).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "用户名已存在")
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	roleIDs, err := s.normalizeRoleIDs(ctx, req.RoleIds)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var newID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model("cl_user").Ctx(ctx).Data(g.Map{
			"username": username,
			"password": string(hash),
			"nickname": req.Nickname,
			"avatar":   req.Avatar,
			"email":    req.Email,
			"phone":    req.Phone,
			"status":   status,
			"remark":   req.Remark,
		}).Insert()
		if err != nil {
			return err
		}
		newID, err = result.LastInsertId()
		if err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			if _, err := tx.Model("cl_user_role").Ctx(ctx).Data(g.Map{
				"user_id": newID,
				"role_id": roleID,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.getUserItem(ctx, newID)
}

// Update 更新可改字段与角色绑定；内置 admin 必须保持启用并保留 super_admin 角色。
func (s *sUser) Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	existing, err := s.getUserEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	data := g.Map{
		"nickname":   req.Nickname,
		"avatar":     req.Avatar,
		"email":      req.Email,
		"phone":      req.Phone,
		"remark":     req.Remark,
		"updated_at": gtime.Now(),
	}
	if req.Status != nil {
		if *req.Status != 0 && *req.Status != 1 {
			return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
		}
		if *req.Status == 0 && existing.Username == consts.BuiltinAdminUsername {
			return nil, gerror.NewCode(consts.CodeBusiness, "内置管理员不允许禁用")
		}
		data["status"] = *req.Status
	}
	var roleIDs []int64
	updateRoles := req.RoleIds != nil
	if updateRoles {
		roleIDs, err = s.normalizeRoleIDs(ctx, req.RoleIds)
		if err != nil {
			return nil, err
		}
		if existing.Username == consts.BuiltinAdminUsername {
			superID, err := s.roleIDByCode(ctx, consts.RoleSuperAdmin)
			if err != nil {
				return nil, err
			}
			if !containsRoleID(roleIDs, superID) {
				return nil, gerror.NewCode(consts.CodeBusiness, "内置管理员必须保留超级管理员角色")
			}
		}
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("cl_user").Ctx(ctx).Data(data).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
			return err
		}
		if !updateRoles {
			return nil
		}
		if _, err := tx.Model("cl_user_role").Ctx(ctx).Where("user_id", req.Id).Delete(); err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			if _, err := tx.Model("cl_user_role").Ctx(ctx).Data(g.Map{
				"user_id": req.Id,
				"role_id": roleID,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.getUserItem(ctx, req.Id)
}

// Delete 软删除用户并清理角色绑定；拒绝删除当前登录用户与内置 admin。
func (s *sUser) Delete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	existing, err := s.getUserEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if current := model.UserFromCtx(ctx); current != nil && current.Uid == int64(existing.Id) {
		return nil, gerror.NewCode(consts.CodeBusiness, "不能删除当前登录用户")
	}
	if existing.Username == consts.BuiltinAdminUsername {
		return nil, gerror.NewCode(consts.CodeBusiness, "不能删除内置管理员")
	}
	now := gtime.Now()
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("cl_user").Ctx(ctx).Data(g.Map{
			"deleted_at": now,
			"updated_at": now,
		}).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
			return err
		}
		_, err := tx.Model("cl_user_role").Ctx(ctx).Where("user_id", req.Id).Delete()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// ResetPassword 校验存在与密码长度后以 bcrypt cost 10 更新密码。
func (s *sUser) ResetPassword(ctx context.Context, req *v1.UserResetPasswordReq) (res *v1.UserResetPasswordRes, err error) {
	if _, err := s.getUserEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if _, err := g.DB().Model("cl_user").Ctx(ctx).Data(g.Map{
		"password":   string(hash),
		"updated_at": gtime.Now(),
	}).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// UpdateStatus 更新用户启停用状态（仅 0/1）；禁止禁用内置 admin。
func (s *sUser) UpdateStatus(ctx context.Context, req *v1.UserUpdateStatusReq) (res *v1.UserUpdateStatusRes, err error) {
	existing, err := s.getUserEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if *req.Status == 0 && existing.Username == consts.BuiltinAdminUsername {
		return nil, gerror.NewCode(consts.CodeBusiness, "内置管理员不允许禁用")
	}
	if _, err := g.DB().Model("cl_user").Ctx(ctx).Data(g.Map{
		"status":     *req.Status,
		"updated_at": gtime.Now(),
	}).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// validatePassword 校验密码长度：6-64 个字符，且 UTF-8 编码不超过 72 字节（bcrypt 上限）。
func validatePassword(password string) error {
	if n := utf8.RuneCountInString(password); n < 6 || n > 64 {
		return gerror.NewCode(consts.CodeInvalidParam, "密码长度必须在6到64位之间")
	}
	if len([]byte(password)) > 72 {
		return gerror.NewCode(consts.CodeInvalidParam, "密码 UTF-8 编码不能超过72字节")
	}
	return nil
}

func (s *sUser) getUserEntity(ctx context.Context, id int64) (*entity.ClUser, error) {
	record, err := g.DB().Model("cl_user").Ctx(ctx).Where("id", id).WhereNull("deleted_at").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "用户不存在")
	}
	var e entity.ClUser
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sUser) getUserItem(ctx context.Context, id int64) (*model.UserItem, error) {
	e, err := s.getUserEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	roleIDs, err := s.userRoleIDs(ctx, int64(e.Id))
	if err != nil {
		return nil, err
	}
	return toUserItem(*e, roleIDs), nil
}

func (s *sUser) userRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := g.DB().Model("cl_user_role").Ctx(ctx).
		Fields("role_id").Where("user_id", userID).Order("role_id ASC").All()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row["role_id"].Int64())
	}
	return ids, nil
}

func (s *sUser) userRoleMap(ctx context.Context, userIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := g.DB().Model("cl_user_role").Ctx(ctx).
		Fields("user_id, role_id").WhereIn("user_id", userIDs).Order("role_id ASC").All()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		uid := row["user_id"].Int64()
		result[uid] = append(result[uid], row["role_id"].Int64())
	}
	return result, nil
}

func (s *sUser) normalizeRoleIDs(ctx context.Context, ids []int64) ([]int64, error) {
	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return unique, nil
	}
	count, err := g.DB().Model("cl_role").Ctx(ctx).WhereIn("id", unique).Count()
	if err != nil {
		return nil, err
	}
	if count != len(unique) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "角色不存在")
	}
	return unique, nil
}

func (s *sUser) roleIDByCode(ctx context.Context, code string) (int64, error) {
	v, err := g.DB().Model("cl_role").Ctx(ctx).Where("code", code).Value("id")
	if err != nil {
		return 0, err
	}
	if v.IsEmpty() {
		return 0, gerror.NewCode(consts.CodeInternalError, "系统角色不存在")
	}
	return v.Int64(), nil
}

func containsRoleID(ids []int64, target int64) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func toUserItem(e entity.ClUser, roleIDs []int64) *model.UserItem {
	if roleIDs == nil {
		roleIDs = make([]int64, 0)
	}
	return &model.UserItem{
		Id:        int64(e.Id),
		Username:  e.Username,
		Nickname:  e.Nickname,
		Avatar:    e.Avatar,
		Email:     e.Email,
		Phone:     e.Phone,
		Status:    e.Status,
		Remark:    e.Remark,
		RoleIds:   roleIDs,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
