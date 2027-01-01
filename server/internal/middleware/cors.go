// 文件约定（详见 docs/architecture.md 与 docs/extension.md）：
//   - 职责：跨域响应头与 OPTIONS 预检处理；allowOrigins 来自配置 cors.allowOrigins（逗号分隔，* 表示任意 Origin）。
//   - 挂载位置：internal/cmd/router.go 的中间件链最外层。
//   - 注意：* 场景回显请求 Origin 并允许 credentials=true，以支持 refresh token Cookie；OPTIONS 直接返回 204 不进入后续中间件。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 返回跨域中间件。
func CORS(allowOrigins string) ghttp.HandlerFunc {
	allowed := parseAllowOrigins(allowOrigins)
	allowAll := allowed["*"]
	return func(r *ghttp.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowAll || allowed[origin]) {
			h := r.Response.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With, X-Request-Id")
			h.Set("Access-Control-Max-Age", "86400")
		}
		if r.Method == http.MethodOptions {
			r.Response.ClearBuffer()
			r.Response.WriteStatus(http.StatusNoContent)
			return
		}
		r.Middleware.Next()
	}
}

func parseAllowOrigins(value string) map[string]bool {
	result := make(map[string]bool)
	for _, item := range strings.Split(value, ",") {
		if origin := strings.TrimSpace(item); origin != "" {
			result[origin] = true
		}
	}
	return result
}
