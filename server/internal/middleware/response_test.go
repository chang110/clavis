package middleware

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type responseAPI struct{}

type okReq struct {
	g.Meta `path:"/ok" method:"get"`
}

type okRes struct {
	Name string `json:"name"`
}

func (c *responseAPI) OK(_ context.Context, _ *okReq) (*okRes, error) {
	return &okRes{Name: "clavis"}, nil
}

type bizReq struct {
	g.Meta `path:"/biz" method:"get"`
}

func (c *responseAPI) Biz(_ context.Context, _ *bizReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.New(10001, "用户名已存在", nil), "用户名已存在")
}

type failReq struct {
	g.Meta `path:"/fail" method:"get"`
}

func (c *responseAPI) Fail(_ context.Context, _ *failReq) (*okRes, error) {
	return nil, gerror.New("database down")
}

type validateReq struct {
	g.Meta `path:"/validate" method:"get"`
	Name   string `json:"name" v:"required#请填写名称"`
}

func (c *responseAPI) Validate(_ context.Context, req *validateReq) (*okRes, error) {
	return &okRes{Name: req.Name}, nil
}

func TestResponseMiddleware(t *testing.T) {
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(Response())
		s.Group("/api/v1", func(group *ghttp.RouterGroup) {
			group.Bind(&responseAPI{})
		})
	})

	t.Run("success", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/ok", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 || res.Message != "ok" || string(res.Data) != `{"name":"clavis"}` {
			t.Fatalf("unexpected response: code=%d message=%q data=%s", res.Code, res.Message, res.Data)
		}
	})

	t.Run("business error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/biz", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 10001 || res.Message != "用户名已存在" {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/validate", "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40000 || res.Message == "" {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("internal error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/fail", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("raw response bypasses wrapping", func(t *testing.T) {
		rawBase := startServer(t, func(s *ghttp.Server) {
			s.Use(Response())
			s.BindHandler("/raw", func(r *ghttp.Request) {
				r.Response.Write("raw-token")
			})
		})
		status, body := doRequest(t, http.MethodGet, rawBase+"/raw", "", nil)
		if status != http.StatusOK || string(body) != "raw-token" {
			t.Fatalf("status = %d, body = %q", status, string(body))
		}
	})
}
