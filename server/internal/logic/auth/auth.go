// 文件约定（详见 docs/architecture.md 的鉴权链路、docs/permissions.md 与 docs/extension.md）：
//   - 职责：认证业务逻辑（登录、刷新轮换、登出、权限码、当前用户信息、菜单路由树）。
//   - 该改哪里：令牌/黑名单规则改 internal/pkg/jwt；Cookie 名/有效期来自 config.JWT；
//     权限码与菜单数据来自 cl_menu/cl_role_menu；新增认证接口在 api/auth/v1 与 controller/auth 同步。
//   - 禁止事项：不要信任前端传入的 uid/roles；不要把密码哈希或内部错误返回给前端；
//     不要绕过 Auth 中间件自行解析未校验的令牌。
//   - 相关文档：docs/architecture.md、docs/permissions.md、docs/backend.md、
//     docs/superpowers/specs/2027-01-01-clavis-design.md §4.3/§4.4/§4.6
package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/crypto/bcrypt"

	v1 "github.com/chang110/clavis/api/auth/v1"
	"github.com/chang110/clavis/internal/config"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/pkg/jwt"
	"github.com/chang110/clavis/internal/service"
)

const (
	refreshCookiePath = "/api/v1/auth"
	defaultHomePath   = "/dashboard/index"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type sAuth struct {
	tokens        *jwt.Manager
	cookieName    string
	cookieSecure  bool
	refreshExpire time.Duration
}

var authService = &sAuth{}

// New 返回 auth 逻辑实例；service.RegisterAuth 在 init 中注册。
func New() *sAuth {
	return authService
}

func init() {
	service.RegisterAuth(New())
}

// Configure 注入运行时依赖；registerRoutesWith 在装配时调用，使测试与生产使用同一实例。
func Configure(tokens *jwt.Manager, cfg config.JWT) {
	authService.tokens = tokens
	authService.cookieName = cfg.CookieName
	authService.cookieSecure = cfg.CookieSecure
	authService.refreshExpire = tokens.RefreshExpire()
}

// Login 校验用户名与密码，成功后签发 access/refresh token 并下发 refresh Cookie。
func (s *sAuth) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	record, err := g.DB().Model("cl_user").Ctx(ctx).
		Where("username", req.Username).
		WhereNull("deleted_at").
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeBusiness, "用户名或密码错误")
	}
	if bcrypt.CompareHashAndPassword([]byte(record["password"].String()), []byte(req.Password)) != nil {
		return nil, gerror.NewCode(consts.CodeBusiness, "用户名或密码错误")
	}
	if record["status"].Int() != 1 {
		return nil, gerror.NewCode(consts.CodeBusiness, "账号已被禁用，请联系管理员")
	}
	uid := record["id"].Int64()
	roles, err := s.userRoles(ctx, uid)
	if err != nil {
		return nil, err
	}
	access, err := s.tokens.GenerateAccessToken(uid, record["username"].String(), roles)
	if err != nil {
		return nil, err
	}
	refresh, err := s.tokens.GenerateRefreshToken(uid, record["username"].String(), roles)
	if err != nil {
		return nil, err
	}
	s.setRefreshCookieValue(g.RequestFromCtx(ctx), refresh)
	return &v1.LoginRes{AccessToken: access}, nil
}

// Refresh 从 Cookie 校验 refresh token，轮换后返回新的 access token 纯字符串。
func (s *sAuth) Refresh(ctx context.Context, req *v1.RefreshReq) (res *v1.RefreshRes, err error) {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
	}
	oldRefresh := r.Cookie.Get(s.cookieName).String()
	if oldRefresh == "" {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
	}
	claims, err := s.tokens.ParseRefreshToken(oldRefresh)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
	}
	record, err := g.DB().Model("cl_user").Ctx(ctx).
		Where("id", claims.Uid).
		WhereNull("deleted_at").
		One()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
		}
		return nil, err
	}
	if record.IsEmpty() || record["status"].Int() != 1 {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
	}
	roles, err := s.userRoles(ctx, claims.Uid)
	if err != nil {
		return nil, err
	}
	// 原子消费旧 refresh token 的 jti：并发重放时仅首个请求成功，其余统一 401。
	consumed, err := s.tokens.ConsumeRefreshToken(ctx, oldRefresh)
	if err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) || errors.Is(err, jwt.ErrWrongTokenType) {
			return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
		}
		return nil, err
	}
	if !consumed {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已过期，请重新登录")
	}
	access, err := s.tokens.GenerateAccessToken(claims.Uid, record["username"].String(), roles)
	if err != nil {
		return nil, err
	}
	newRefresh, err := s.tokens.GenerateRefreshToken(claims.Uid, record["username"].String(), roles)
	if err != nil {
		return nil, err
	}
	s.setRefreshCookieValue(r, newRefresh)
	// 设计例外：POST /auth/refresh 直接返回新的 access token 字符串，不经过统一 JSON 包装。
	r.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	r.Response.Write(access)
	return &v1.RefreshRes{}, nil
}

// Logout 为公开接口：吊销可解析的 access/refresh token 并清除 refresh Cookie；无有效 access token 时
// 仍可凭 refresh Cookie 撤销会话，无效或缺失的令牌忽略；黑名单写入失败时返回错误且不清除 Cookie，避免未吊销却提示成功。
func (s *sAuth) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	r := g.RequestFromCtx(ctx)
	if r != nil {
		header := r.Header.Get("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			if token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")); token != "" {
				if err := s.revokeToken(ctx, token); err != nil {
					return nil, err
				}
			}
		}
		if refresh := r.Cookie.Get(s.cookieName).String(); refresh != "" {
			if err := s.revokeToken(ctx, refresh); err != nil {
				return nil, err
			}
		}
		s.clearRefreshCookie(ctx)
	}
	return &model.Empty{}, nil
}

// revokeToken 把可解析令牌写入黑名单；无效/过期令牌忽略，后端写入失败向上返回。
func (s *sAuth) revokeToken(ctx context.Context, token string) error {
	if err := s.tokens.RevokeToken(ctx, token); err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) {
			return nil
		}
		return err
	}
	return nil
}

// Codes 返回当前用户所有启用角色绑定菜单节点的非空权限码（去重、排序、非 nil）。
func (s *sAuth) Codes(ctx context.Context, req *v1.CodesReq) (res *v1.CodesRes, err error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	roles, err := s.userRoles(ctx, user.Uid)
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0)
	if contains(roles, consts.RoleSuperAdmin) {
		rows, err := g.DB().Model("cl_menu").Ctx(ctx).
			Fields("permission").
			Where("status", 1).
			WhereNotNull("permission").
			Where("permission <> ?", "").
			Group("permission").
			Order("permission ASC").
			All()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			codes = append(codes, row["permission"].String())
		}
	} else if len(roles) > 0 {
		rows, err := g.DB().Model("cl_menu m").Ctx(ctx).
			InnerJoin("cl_role_menu rm", "rm.menu_id = m.id").
			InnerJoin("cl_role r", "r.id = rm.role_id").
			Fields("m.permission").
			Where("r.status", 1).
			Where("m.status", 1).
			WhereIn("r.code", roles).
			WhereNotNull("m.permission").
			Where("m.permission <> ?", "").
			Group("m.permission").
			Order("m.permission ASC").
			All()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			codes = append(codes, row["permission"].String())
		}
	}
	sort.Strings(codes)
	out := v1.CodesRes(codes)
	return &out, nil
}

// UserInfo 返回当前登录用户的基础信息、启用角色与首页路径。
func (s *sAuth) UserInfo(ctx context.Context, req *v1.UserInfoReq) (res *v1.UserInfoRes, err error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	record, err := g.DB().Model("cl_user").Ctx(ctx).
		Where("id", user.Uid).
		WhereNull("deleted_at").
		One()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录")
		}
		return nil, err
	}
	if record.IsEmpty() || record["status"].Int() != 1 {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录")
	}
	roles, err := s.userRoles(ctx, user.Uid)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = []string{}
	}
	homePath, err := s.homePathFor(ctx, roles)
	if err != nil {
		return nil, err
	}
	return &model.UserInfo{
		UserId:    record["id"].Int64(),
		Username:  record["username"].String(),
		RealName:  record["nickname"].String(),
		Avatar:    record["avatar"].String(),
		Email:     record["email"].String(),
		Phone:     record["phone"].String(),
		Roles:     roles,
		Desc:      record["remark"].String(),
		HomePath:  homePath,
		CreatedAt: record["created_at"].GTime(),
	}, nil
}

// UpdateProfile 更新当前登录用户自己的昵称、头像、邮箱与手机号，返回最新用户信息。
func (s *sAuth) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (res *v1.UpdateProfileRes, err error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	realName := strings.TrimSpace(req.RealName)
	if n := utf8.RuneCountInString(realName); n < 1 || n > 64 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "昵称长度必须在1到64位之间")
	}
	avatar := strings.TrimSpace(req.Avatar)
	if utf8.RuneCountInString(avatar) > 255 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "头像地址长度不能超过255位")
	}
	email := strings.TrimSpace(req.Email)
	if utf8.RuneCountInString(email) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "邮箱长度不能超过128位")
	}
	if email != "" && !emailPattern.MatchString(email) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "邮箱格式不正确")
	}
	phone := strings.TrimSpace(req.Phone)
	if utf8.RuneCountInString(phone) > 32 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "手机号长度不能超过32位")
	}
	result, err := g.DB().Model("cl_user").Ctx(ctx).Data(g.Map{
		"nickname":   realName,
		"avatar":     avatar,
		"email":      email,
		"phone":      phone,
		"updated_at": gtime.Now(),
	}).Where("id", user.Uid).WhereNull("deleted_at").Update()
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录")
	}
	return s.UserInfo(ctx, &v1.UserInfoReq{})
}

// UpdatePassword 校验原密码后更新当前登录用户的密码。
func (s *sAuth) UpdatePassword(ctx context.Context, req *v1.UpdatePasswordReq) (res *v1.UpdatePasswordRes, err error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	record, err := g.DB().Model("cl_user").Ctx(ctx).
		Where("id", user.Uid).
		WhereNull("deleted_at").
		One()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录")
		}
		return nil, err
	}
	if record.IsEmpty() || record["status"].Int() != 1 {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录")
	}
	if bcrypt.CompareHashAndPassword([]byte(record["password"].String()), []byte(req.OldPassword)) != nil {
		return nil, gerror.NewCode(consts.CodeBusiness, "原密码错误")
	}
	if req.NewPassword == req.OldPassword {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "新密码不能与原密码相同")
	}
	if n := utf8.RuneCountInString(req.NewPassword); n < 6 || n > 64 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "密码长度必须在6到64位之间")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if _, err := g.DB().Model("cl_user").Ctx(ctx).Data(g.Map{
		"password":   string(hash),
		"updated_at": gtime.Now(),
	}).Where("id", user.Uid).WhereNull("deleted_at").Update(); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// MenuAll 按当前用户启用角色绑定的菜单并集构造 Vben 后端路由树（不包含 button 节点）。
func (s *sAuth) MenuAll(ctx context.Context, req *v1.MenuAllReq) (res *v1.MenuAllRes, err error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	roles, err := s.userRoles(ctx, user.Uid)
	if err != nil {
		return nil, err
	}
	tree, err := s.accessibleMenuTree(ctx, roles)
	if err != nil {
		return nil, err
	}
	out := v1.MenuAllRes(tree)
	return &out, nil
}

// homePathFor 返回用户首个可访问页面路径，供登录后跳转；没有可见页面时回退默认首页。
func (s *sAuth) homePathFor(ctx context.Context, roles []string) (string, error) {
	tree, err := s.accessibleMenuTree(ctx, roles)
	if err != nil {
		return "", err
	}
	if path := firstMenuPath(tree, ""); path != "" {
		return path, nil
	}
	return defaultHomePath, nil
}

// accessibleMenuTree 根据启用角色构造当前用户可见的非按钮菜单树。
func (s *sAuth) accessibleMenuTree(ctx context.Context, roles []string) ([]*model.RouterRecord, error) {
	allMenus, err := s.allNonButtonMenus(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*entity.ClMenu, len(allMenus))
	for _, menu := range allMenus {
		byID[int64(menu.Id)] = menu
	}
	activeMemo := make(map[int64]bool, len(allMenus))
	var isActive func(id int64) bool
	isActive = func(id int64) bool {
		if v, ok := activeMemo[id]; ok {
			return v
		}
		menu, ok := byID[id]
		if !ok || menu.Status != 1 {
			activeMemo[id] = false
			return false
		}
		result := menu.ParentId == 0 || isActive(menu.ParentId)
		activeMemo[id] = result
		return result
	}
	included := make(map[int64]bool)
	if contains(roles, consts.RoleSuperAdmin) {
		for id := range byID {
			if isActive(id) {
				included[id] = true
			}
		}
	} else if len(roles) > 0 {
		bound, err := s.boundMenuIDs(ctx, roles)
		if err != nil {
			return nil, err
		}
		for _, id := range bound {
			if !isActive(id) {
				continue
			}
			for cur := id; cur != 0; {
				menu, ok := byID[cur]
				if !ok || !isActive(cur) {
					break
				}
				included[cur] = true
				cur = menu.ParentId
			}
		}
	}
	childrenIDs := make(map[int64][]int64)
	for _, menu := range allMenus {
		id := int64(menu.Id)
		if included[id] {
			childrenIDs[menu.ParentId] = append(childrenIDs[menu.ParentId], id)
		}
	}
	var build func(parentID int64) []*model.RouterRecord
	build = func(parentID int64) []*model.RouterRecord {
		ids := childrenIDs[parentID]
		nodes := make([]*model.RouterRecord, 0, len(ids))
		for _, id := range ids {
			rec := toRouterRecord(byID[id])
			rec.Children = build(id)
			if len(rec.Children) == 0 {
				rec.Children = nil
			}
			nodes = append(nodes, rec)
		}
		return nodes
	}
	tree := build(0)
	return tree, nil
}

// firstMenuPath 深度优先查找首个可见且可渲染的页面完整路径。
func firstMenuPath(records []*model.RouterRecord, parentPath string) string {
	for _, rec := range records {
		if rec == nil {
			continue
		}
		fullPath := joinMenuPath(parentPath, rec.Path)
		if len(rec.Children) > 0 {
			if path := firstMenuPath(rec.Children, fullPath); path != "" {
				return path
			}
		}
		if rec.Meta != nil && rec.Meta.HideInMenu {
			continue
		}
		if rec.Component != "" && fullPath != "" {
			return fullPath
		}
	}
	return ""
}

// joinMenuPath 拼接父子菜单路径，子路径为绝对路径时直接覆盖父路径。
func joinMenuPath(parentPath, childPath string) string {
	if childPath == "" {
		return parentPath
	}
	if strings.HasPrefix(childPath, "/") {
		return childPath
	}
	if parentPath == "" {
		return "/" + childPath
	}
	return strings.TrimRight(parentPath, "/") + "/" + childPath
}

func (s *sAuth) userRoles(ctx context.Context, uid int64) ([]string, error) {
	rows, err := g.DB().Model("cl_role r").Ctx(ctx).
		InnerJoin("cl_user_role ur", "ur.role_id = r.id").
		Fields("r.code").
		Where("ur.user_id", uid).
		Where("r.status", 1).
		Order("r.sort ASC, r.id ASC").
		All()
	if err != nil {
		return nil, err
	}
	roles := make([]string, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, row["code"].String())
	}
	return roles, nil
}

func (s *sAuth) allNonButtonMenus(ctx context.Context) ([]*entity.ClMenu, error) {
	var menus []*entity.ClMenu
	err := g.DB().Model("cl_menu").Ctx(ctx).
		WhereNot("type", "button").
		Order("order_no ASC, id ASC").
		Scan(&menus)
	if err != nil {
		return nil, err
	}
	return menus, nil
}

func (s *sAuth) boundMenuIDs(ctx context.Context, roles []string) ([]int64, error) {
	rows, err := g.DB().Model("cl_role_menu rm").Ctx(ctx).
		InnerJoin("cl_role r", "r.id = rm.role_id").
		Fields("rm.menu_id").
		Where("r.status", 1).
		WhereIn("r.code", roles).
		Group("rm.menu_id").
		All()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row["menu_id"].Int64())
	}
	return ids, nil
}

func toRouterRecord(menu *entity.ClMenu) *model.RouterRecord {
	meta := &model.RouterMeta{
		Title:                    menu.Name,
		Icon:                     menu.Icon,
		Order:                    menu.OrderNo,
		AffixTab:                 menu.AffixTab == 1,
		KeepAlive:                menu.KeepAlive == 1,
		HideInMenu:               menu.Hidden == 1,
		MenuVisibleWithForbidden: menu.ForbiddenVisible == 1,
	}
	return &model.RouterRecord{
		Name:      menu.Name,
		Path:      menu.Path,
		Component: menu.Component,
		Redirect:  menu.Redirect,
		Meta:      meta,
	}
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func (s *sAuth) setRefreshCookieValue(r *ghttp.Request, token string) {
	if r == nil {
		return
	}
	r.Cookie.SetHttpCookie(&http.Cookie{
		Name:     s.cookieName,
		Value:    token,
		Path:     refreshCookiePath,
		MaxAge:   int(s.refreshExpire.Seconds()),
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *sAuth) clearRefreshCookie(ctx context.Context) {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return
	}
	r.Cookie.SetHttpCookie(&http.Cookie{
		Name:     s.cookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
