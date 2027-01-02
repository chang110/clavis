// 文件约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 职责：从 GoFrame 服务器的已注册路由中提取业务 HTTP 路由（method、path、name、group），供 cl_api 同步使用。
//   - 该改哪里：路由过滤规则（前缀、方法、中间件排除、通配符排除）只改本文件；调用方在 internal/logic/api。
//   - 禁止事项：不要执行路由或访问网络；不要包含 /api.json、/swagger、全局中间件或非 /api/v1/ 路由；不要保留重复 (method,path)。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/database.md
package routeinfo

import (
	"sort"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Route 是一条可登记的 /api/v1 业务路由。
type Route struct {
	Method string
	Path   string
	Name   string
	Group  string
}

var allowedMethods = map[string]bool{
	"GET":    true,
	"POST":   true,
	"PUT":    true,
	"DELETE": true,
	"PATCH":  true,
}

// FromServer 提取 server 上已注册的业务路由，按 path、method 稳定排序并去重。
func FromServer(server *ghttp.Server) []Route {
	if server == nil {
		return nil
	}
	seen := make(map[string]bool)
	routes := make([]Route, 0)
	for _, item := range server.GetRoutes() {
		if item.Handler == nil {
			continue
		}
		if item.Type == ghttp.HandlerTypeMiddleware || item.Type == ghttp.HandlerTypeHook {
			continue
		}
		if item.Handler.Type == ghttp.HandlerTypeMiddleware || item.Handler.Type == ghttp.HandlerTypeHook {
			continue
		}
		method := strings.ToUpper(strings.TrimSpace(item.Method))
		if !allowedMethods[method] {
			continue
		}
		path := strings.TrimSpace(item.Route)
		if !strings.HasPrefix(path, "/api/v1/") || strings.Contains(path, "*") {
			continue
		}
		if len(path) <= len("/api/v1/") {
			continue
		}
		key := method + " " + path
		if seen[key] {
			continue
		}
		seen[key] = true
		name := strings.TrimSpace(item.Handler.Name)
		if name == "" {
			name = method + " " + path
		}
		rest := strings.TrimPrefix(path, "/api/v1/")
		group := rest
		if idx := strings.Index(rest, "/"); idx >= 0 {
			group = rest[:idx]
		}
		if group == "" {
			continue
		}
		routes = append(routes, Route{Method: method, Path: path, Name: name, Group: group})
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})
	return routes
}
