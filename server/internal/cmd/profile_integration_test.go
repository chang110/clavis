package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/chang110/clavis/internal/model"
)

func TestUserProfileAndPassword(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	t.Run("update profile updates own info and validation rejects bad input", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, base+"/api/v1/user/profile", map[string]any{
			"realName": "新昵称",
			"email":    "bad-email",
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("invalid email: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/user/profile", map[string]any{
			"realName": "超级管理员（新）",
			"avatar":   "/clavis-avatar.svg",
			"email":    "admin@example.com",
			"phone":    "13800138000",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update profile: status=%d res=%+v data=%s", status, res, res.Data)
		}
		var info model.UserInfo
		if err := json.Unmarshal(res.Data, &info); err != nil {
			t.Fatalf("decode update profile data: %v", err)
		}
		if info.RealName != "超级管理员（新）" || info.Email != "admin@example.com" || info.Phone != "13800138000" {
			t.Fatalf("updated profile = %+v", info)
		}
		if info.CreatedAt == nil {
			t.Fatalf("createdAt missing in %s", res.Data)
		}

		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/user/info", "", adminHeader)
		if status != http.StatusOK {
			t.Fatalf("get user info: status=%d body=%s", status, body)
		}
		infoRes := decodeRouterResponse(t, body)
		var latest model.UserInfo
		if err := json.Unmarshal(infoRes.Data, &latest); err != nil {
			t.Fatalf("decode user info: %v", err)
		}
		if latest.RealName != "超级管理员（新）" || latest.Email != "admin@example.com" || latest.Phone != "13800138000" {
			t.Fatalf("user info not updated: %+v", latest)
		}
		// 恢复共享测试库中的管理员资料，避免影响其他测试。
		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/user/profile", map[string]any{
			"realName": "超级管理员",
			"avatar":   "",
			"email":    "",
			"phone":    "",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("restore admin profile: status=%d res=%+v", status, res)
		}
	})

	t.Run("update password checks old password and allows login with new password", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, base+"/api/v1/user/password", map[string]any{
			"oldPassword": "wrong-password",
			"newPassword": "newpass123",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("wrong old password: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/user/password", map[string]any{
			"oldPassword": "123456",
			"newPassword": "newpass123",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update password: status=%d res=%+v", status, res)
		}

		oldStatus, _, oldBody := doLogin(t, base, "admin", "123456")
		if oldStatus != http.StatusOK {
			t.Fatalf("old password login status=%d body=%s", oldStatus, oldBody)
		}
		if oldRes := decodeRouterResponse(t, oldBody); oldRes.Code != 10000 {
			t.Fatalf("old password should fail: %+v", oldRes)
		}
		mustLogin(t, base, "admin", "newpass123")
		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/user/password", map[string]any{
			"oldPassword": "newpass123",
			"newPassword": "123456",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("restore admin password: status=%d res=%+v", status, res)
		}
	})

	t.Run("plain user can update own profile and password without api permission binding", func(t *testing.T) {
		username := fmt.Sprintf("profile_user_%d", time.Now().UnixNano()%1000000000)
		user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{roleIDByCode(t, "user")})
		t.Cleanup(func() {
			doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), nil, adminHeader)
		})
		access, _ := mustLogin(t, base, username, "secret123")
		header := authHeader(access)

		status, _, res := doSystemRequest(t, http.MethodPut, base+"/api/v1/user/profile", map[string]any{
			"realName": "普通用户资料",
			"email":    "user@example.com",
		}, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("plain user update profile: status=%d res=%+v data=%s", status, res, res.Data)
		}
		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/user/password", map[string]any{
			"oldPassword": "secret123",
			"newPassword": "newsecret456",
		}, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("plain user update password: status=%d res=%+v data=%s", status, res, res.Data)
		}
		mustLogin(t, base, username, "newsecret456")
	})
}
