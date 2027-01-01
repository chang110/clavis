package model

import "context"

// ContextUser 是认证中间件解析 access token 后写入请求上下文的当前用户信息。
type ContextUser struct {
	Uid      int64
	Username string
	Roles    []string
}

type contextUserKey struct{}

// WithUser 把当前用户写入 context。
func WithUser(ctx context.Context, user *ContextUser) context.Context {
	return context.WithValue(ctx, contextUserKey{}, user)
}

// UserFromCtx 从 context 取出当前用户；未认证时返回 nil。
func UserFromCtx(ctx context.Context) *ContextUser {
	user, _ := ctx.Value(contextUserKey{}).(*ContextUser)
	return user
}
