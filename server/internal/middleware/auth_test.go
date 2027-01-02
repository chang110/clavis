package middleware

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

type authAPI struct{}

type meReq struct {
	g.Meta `path:"/me" method:"get"`
}

type meRes struct {
	Uid      int64    `json:"uid"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

func (c *authAPI) Me(ctx context.Context, _ *meReq) (*meRes, error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return &meRes{}, nil
	}
	return &meRes{Uid: user.Uid, Username: user.Username, Roles: user.Roles}, nil
}

type publicLoginReq struct {
	g.Meta `path:"/auth/login" method:"post"`
}

func (c *authAPI) Login(_ context.Context, _ *publicLoginReq) (*meRes, error) {
	return &meRes{Username: "public"}, nil
}

type publicLoginGetReq struct {
	g.Meta `path:"/auth/login" method:"get"`
}

func (c *authAPI) LoginGet(_ context.Context, _ *publicLoginGetReq) (*meRes, error) {
	return &meRes{Username: "public-get"}, nil
}

func TestAuthMiddleware(t *testing.T) {
	ctx := context.Background()
	if err := dbinit.Run(ctx); err != nil {
		t.Fatalf("init db: %v", err)
	}
	userID, err := g.DB().Model("cl_user").Ctx(ctx).Data(g.Map{
		"username": "alice", "password": "x", "nickname": "Alice", "status": 1,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert alice: %v", err)
	}
	adminRoleID, err := g.DB().Model("cl_role").Ctx(ctx).Where("code", consts.RoleAdmin).Value("id")
	if err != nil || adminRoleID.Int64() == 0 {
		t.Fatalf("find seeded admin role: %v", err)
	}
	if _, err := g.DB().Model("cl_user_role").Ctx(ctx).Data(g.Map{"user_id": userID, "role_id": adminRoleID.Int64()}).Insert(); err != nil {
		t.Fatalf("bind alice role: %v", err)
	}
	tokens, err := jwt.New("test-secret", time.Minute, time.Hour, jwt.NewMemoryBlacklist())
	if err != nil {
		t.Fatal(err)
	}
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(Response(), Auth(tokens))
		s.Group("/api/v1", func(group *ghttp.RouterGroup) {
			group.Bind(&authAPI{})
		})
	})
	access, err := tokens.GenerateAccessToken(userID, "alice", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := tokens.GenerateRefreshToken(userID, "alice", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("missing token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("refresh token rejected as access token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + refresh})
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
	})

	t.Run("valid token sets context", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + access})
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 || string(res.Data) != fmt.Sprintf(`{"uid":%d,"username":"alice","roles":["admin"]}`, userID) {
			t.Fatalf("unexpected response: code=%d data=%s", res.Code, res.Data)
		}
	})

	t.Run("public route without token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodPost, base+"/api/v1/auth/login", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("public route allowlist matches method", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/auth/login", "", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("revoked token rejected", func(t *testing.T) {
		if err := tokens.RevokeToken(context.Background(), access); err != nil {
			t.Fatal(err)
		}
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + access})
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
	})
}
