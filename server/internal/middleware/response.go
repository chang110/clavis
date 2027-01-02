// Package middleware 提供 Clavis 后端的 HTTP 中间件。
//
// 约定（详见 docs/architecture.md）：
//   - CORS → RequestLog → Response 全局挂载，Auth → Permission 仅在 /api/v1 已匹配路由上挂载；顺序固定。
//   - Response 统一包装 {code, message, data} 并按 consts.HTTPStatus 设置 HTTP 状态；错误响应 data 恒为 null，错误与非 200 状态优先于已写缓冲（如 panic recover 文本、handler 自写 5xx）。
//   - 5xx 对外只返回通用中文文案，完整错误写日志；业务 1xxxx 与 Clavis 4xxxx 保留对外消息（404/500 除外）。
//   - Auth 的免登录白名单只在 auth.go 维护；接口权限判定在 permission.go，super_admin 直接放行。
package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

// Response 返回统一响应包装中间件。
func Response() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		r.Middleware.Next()

		var (
			err  = r.GetError()
			res  = r.GetHandlerResponse()
			code = consts.CodeOK
			msg  = "ok"
		)
		if err != nil {
			// 错误优先：panic recover 或 handler 已写入的临时文本都要丢弃，不能跳过统一包装；
			// 失败响应不携带 handler 的部分返回值，避免敏感数据泄露。
			code, msg = normalizeError(err)
			logRequestError(r, err, code)
			r.Response.ClearBuffer()
			r.Response.Status = consts.HTTPStatus(code.Code())
			r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg})
			return
		}
		if status := r.Response.Status; status != 0 && status != http.StatusOK {
			// 框架层或 handler 自己写入的非 200 状态（未匹配路由、方法不允许、5xx 等）
			// 必须先于「原始响应跳过包装」处理，防止已写缓冲把 5xx 原样透出。
			code, msg = normalizeStatus(status)
			r.Response.ClearBuffer()
			r.Response.Status = consts.HTTPStatus(code.Code())
			r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg})
			return
		}
		// handler 已自行写出 200 响应（如 /auth/refresh 返回纯字符串、/api.json、/swagger）时不再包装。
		if r.Response.BufferLength() > 0 {
			return
		}

		r.Response.ClearBuffer()
		r.Response.Status = consts.HTTPStatus(code.Code())
		r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg, Data: res})
	}
}

// normalizeError 把 GoFrame/业务错误归一化为 Clavis 错误码与对外消息。
func normalizeError(err error) (gcode.Code, string) {
	code := gerror.Code(err)
	if code == nil {
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
	switch code.Code() {
	case consts.CodeInvalidParam.Code():
		return consts.CodeInvalidParam, errorMessage(err, consts.CodeInvalidParam)
	case consts.CodeUnauthorized.Code():
		return consts.CodeUnauthorized, errorMessage(err, consts.CodeUnauthorized)
	case consts.CodeForbidden.Code():
		return consts.CodeForbidden, errorMessage(err, consts.CodeForbidden)
	case consts.CodeNotFound.Code():
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	case consts.CodeInternalError.Code():
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
	if code.Code() >= 10000 && code.Code() < 20000 {
		return code, errorMessage(err, code)
	}
	switch code {
	case gcode.CodeValidationFailed, gcode.CodeInvalidParameter:
		return consts.CodeInvalidParam, errorMessage(err, consts.CodeInvalidParam)
	case gcode.CodeNotFound:
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	default:
		// 其余框架码（内部错误、数据库错误、未知码等）统一按 50000 处理，避免暴露内部细节。
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
}

func errorMessage(err error, code gcode.Code) string {
	if msg := err.Error(); msg != "" {
		return msg
	}
	return code.Message()
}

func normalizeStatus(status int) (gcode.Code, string) {
	switch status {
	case http.StatusUnauthorized:
		return consts.CodeUnauthorized, consts.CodeUnauthorized.Message()
	case http.StatusForbidden:
		return consts.CodeForbidden, consts.CodeForbidden.Message()
	case http.StatusNotFound:
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	default:
		if status >= http.StatusInternalServerError {
			return consts.CodeInternalError, consts.CodeInternalError.Message()
		}
		return consts.CodeInvalidParam, consts.CodeInvalidParam.Message()
	}
}

func logRequestError(r *ghttp.Request, err error, code gcode.Code) {
	if consts.HTTPStatus(code.Code()) >= http.StatusInternalServerError {
		g.Log().Errorf(r.Context(), "request failed: %+v", err)
		return
	}
	g.Log().Warningf(r.Context(), "request failed: %s", err.Error())
}
