package jwt

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestManager(t *testing.T, accessExpire, refreshExpire time.Duration) *Manager {
	t.Helper()
	m, err := New("test-secret", accessExpire, refreshExpire, NewMemoryBlacklist())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return m
}

func TestGenerateAndParse(t *testing.T) {
	m := newTestManager(t, time.Minute, time.Hour)
	access, err := m.GenerateAccessToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	refresh, err := m.GenerateRefreshToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	claims, err := m.ParseAccessToken(access)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.Uid != 7 || claims.Username != "alice" || len(claims.Roles) != 1 || claims.Roles[0] != "admin" || claims.ID == "" {
		t.Fatalf("unexpected access claims: %+v", claims)
	}
	if claims.Issuer != "clavis" || claims.Subject != "7" || claims.ExpiresAt == nil {
		t.Fatalf("unexpected registered claims: %+v", claims.RegisteredClaims)
	}
	if _, err := m.ParseRefreshToken(refresh); err != nil {
		t.Fatalf("ParseRefreshToken: %v", err)
	}
	if _, err := m.ParseAccessToken(refresh); !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("ParseAccessToken(refresh) err = %v, want ErrWrongTokenType", err)
	}
	if _, err := m.ParseRefreshToken(access); !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("ParseRefreshToken(access) err = %v, want ErrWrongTokenType", err)
	}
	other, err := New("other-secret", time.Minute, time.Hour, NewMemoryBlacklist())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := other.ParseAccessToken(access); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong secret err = %v, want ErrInvalidToken", err)
	}
}

func TestRevokeToken(t *testing.T) {
	m := newTestManager(t, time.Minute, time.Hour)
	ctx := context.Background()
	token, err := m.GenerateAccessToken(1, "bob", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if revoked, err := m.IsRevoked(ctx, claims.ID); err != nil || revoked {
		t.Fatalf("before revoke revoked=%v err=%v", revoked, err)
	}
	if err := m.RevokeToken(ctx, token); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if revoked, err := m.IsRevoked(ctx, claims.ID); err != nil || !revoked {
		t.Fatalf("after revoke revoked=%v err=%v", revoked, err)
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	m := newTestManager(t, time.Millisecond, time.Hour)
	token, err := m.GenerateAccessToken(1, "bob", nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, err := m.ParseAccessToken(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired token err = %v, want ErrInvalidToken", err)
	}
}

func TestNewValidation(t *testing.T) {
	if _, err := New("", time.Minute, time.Hour, nil); err == nil {
		t.Fatal("empty secret want error")
	}
	if _, err := New("secret", 0, time.Hour, nil); err == nil {
		t.Fatal("non-positive access expire want error")
	}
	if _, err := New("secret", time.Minute, -time.Second, nil); err == nil {
		t.Fatal("negative refresh expire want error")
	}
}
