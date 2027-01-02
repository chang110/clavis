package middleware

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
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

type panicReq struct {
	g.Meta `path:"/panic" method:"get"`
}

func (c *responseAPI) Panic(_ context.Context, _ *panicReq) (*okRes, error) {
	panic("boom-secret")
}

type internalReq struct {
	g.Meta `path:"/internal" method:"get"`
}

func (c *responseAPI) Internal(_ context.Context, _ *internalReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.CodeInternalError, "secret internal detail")
}

type dbErrorReq struct {
	g.Meta `path:"/db-error" method:"get"`
}

func (c *responseAPI) DBError(ctx context.Context, _ *dbErrorReq) (*okRes, error) {
	_, err := g.DB().Model("cl_missing_table").Ctx(ctx).All()
	return nil, err
}

type notFoundReq struct {
	g.Meta `path:"/not-found" method:"get"`
}

func (c *responseAPI) NotFound(_ context.Context, _ *notFoundReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.CodeNotFound, "secret-row-missing")
}

type invalidParamReq struct {
	g.Meta `path:"/invalid-param" method:"get"`
}

func (c *responseAPI) InvalidParam(_ context.Context, _ *invalidParamReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.CodeInvalidParameter, "field bad")
}

type unknownCodeReq struct {
	g.Meta `path:"/unknown-code" method:"get"`
}

func (c *responseAPI) UnknownCode(_ context.Context, _ *unknownCodeReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.New(999, "unknown-secret", nil), "unknown-secret")
}

type partialErrorReq struct {
	g.Meta `path:"/partial-error" method:"get"`
}

func (c *responseAPI) PartialError(_ context.Context, _ *partialErrorReq) (*okRes, error) {
	return &okRes{Name: "partial-secret"}, gerror.NewCode(gcode.CodeInternalError, "secret internal detail")
}

func TestResponseMiddleware(t *testing.T) {
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(Response())
		s.Group("/api/v1", func(group *ghttp.RouterGroup) {
			group.Bind(&responseAPI{})
		})
		s.BindHandler("/raw-error-with-buffer", func(r *ghttp.Request) {
			r.Response.Write("partial-secret")
			r.SetError(gerror.NewCode(gcode.CodeInternalError, "secret internal detail"))
		})
		s.BindHandler("/raw-500", func(r *ghttp.Request) {
			r.Response.Status = http.StatusInternalServerError
			r.Response.Write("raw-secret")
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
		if res.Code != 50000 || res.Message != consts.CodeInternalError.Message() {
			t.Fatalf("unexpected response: %+v", res)
		}
		if strings.Contains(string(body), "database down") {
			t.Fatalf("internal error leaked: %s", body)
		}
	})

	t.Run("framework errors normalized without leaking internals", func(t *testing.T) {
		cases := []struct {
			name       string
			path       string
			wantStatus int
			wantCode   int
			wantMsg    string
			forbid     []string
		}{
			{
				name:       "internal error code",
				path:       "/api/v1/internal",
				wantStatus: http.StatusInternalServerError,
				wantCode:   50000,
				wantMsg:    consts.CodeInternalError.Message(),
				forbid:     []string{"secret internal detail"},
			},
			{
				name:       "database error",
				path:       "/api/v1/db-error",
				wantStatus: http.StatusInternalServerError,
				wantCode:   50000,
				wantMsg:    consts.CodeInternalError.Message(),
				forbid:     []string{"cl_missing_table", "SELECT"},
			},
			{
				name:       "not found code",
				path:       "/api/v1/not-found",
				wantStatus: http.StatusNotFound,
				wantCode:   40400,
				wantMsg:    consts.CodeNotFound.Message(),
				forbid:     []string{"secret-row-missing"},
			},
			{
				name:       "invalid parameter code",
				path:       "/api/v1/invalid-param",
				wantStatus: http.StatusBadRequest,
				wantCode:   40000,
				wantMsg:    "field bad",
			},
			{
				name:       "unknown framework code",
				path:       "/api/v1/unknown-code",
				wantStatus: http.StatusInternalServerError,
				wantCode:   50000,
				wantMsg:    consts.CodeInternalError.Message(),
				forbid:     []string{"unknown-secret"},
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				status, body := doRequest(t, http.MethodGet, base+c.path, "", nil)
				if status != c.wantStatus {
					t.Fatalf("status = %d, want %d, body = %s", status, c.wantStatus, body)
				}
				res := decodeResponse(t, body)
				if res.Code != c.wantCode || res.Message != c.wantMsg {
					t.Fatalf("unexpected response: %+v", res)
				}
				for _, s := range c.forbid {
					if strings.Contains(string(body), s) {
						t.Fatalf("response leaked %q: %s", s, body)
					}
				}
			})
		}
	})

	t.Run("panic is wrapped as internal error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/panic", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 || res.Message != consts.CodeInternalError.Message() {
			t.Fatalf("unexpected response: %+v", res)
		}
		for _, s := range []string{"boom-secret", "exception recovered"} {
			if strings.Contains(string(body), s) {
				t.Fatalf("panic response leaked %q: %s", s, body)
			}
		}
	})

	t.Run("partial handler result is not included in error response", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/partial-error", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 || res.Message != consts.CodeInternalError.Message() {
			t.Fatalf("unexpected response: %+v", res)
		}
		if string(res.Data) != "null" {
			t.Fatalf("error response data = %s, want null", res.Data)
		}
		for _, s := range []string{"partial-secret", "secret internal detail"} {
			if strings.Contains(string(body), s) {
				t.Fatalf("error response leaked %q: %s", s, body)
			}
		}
	})

	t.Run("buffered non-200 response is normalized", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/raw-500", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 || res.Message != consts.CodeInternalError.Message() {
			t.Fatalf("unexpected response: %+v", res)
		}
		if strings.Contains(string(body), "raw-secret") {
			t.Fatalf("buffered non-200 body leaked: %s", body)
		}
	})

	t.Run("buffer written before error is replaced", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/raw-error-with-buffer", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 || res.Message != consts.CodeInternalError.Message() {
			t.Fatalf("unexpected response: %+v", res)
		}
		for _, s := range []string{"partial-secret", "secret internal detail"} {
			if strings.Contains(string(body), s) {
				t.Fatalf("response leaked %q: %s", s, body)
			}
		}
	})

	t.Run("unmatched route wrapped", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/missing", "", nil)
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40400 || res.Message != consts.CodeNotFound.Message() {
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
