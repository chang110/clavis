package jwt

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoryBlacklistConsume(t *testing.T) {
	ctx := context.Background()
	b := NewMemoryBlacklist()
	ok, err := b.Consume(ctx, "jti-1", time.Minute)
	if err != nil || !ok {
		t.Fatalf("first Consume = %v, err = %v", ok, err)
	}
	ok, err = b.Consume(ctx, "jti-1", time.Minute)
	if err != nil || ok {
		t.Fatalf("second Consume = %v, err = %v", ok, err)
	}
	if revoked, err := b.Has(ctx, "jti-1"); err != nil || !revoked {
		t.Fatalf("Has after Consume = %v, err = %v", revoked, err)
	}
	ok, err = b.Consume(ctx, "jti-zero", 0)
	if err != nil || ok {
		t.Fatalf("zero ttl Consume = %v, err = %v", ok, err)
	}
	if revoked, err := b.Has(ctx, "jti-zero"); err != nil || revoked {
		t.Fatalf("Has after zero ttl Consume = %v, err = %v", revoked, err)
	}

	var wins int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := b.Consume(ctx, "jti-race", time.Minute); err == nil && ok {
				atomic.AddInt32(&wins, 1)
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent Consume winners = %d, want 1", wins)
	}
}

func TestRedisBlacklistConsume(t *testing.T) {
	ctx := context.Background()
	fake := &fakeRedisClient{nxResult: true}
	b := &redisBlacklist{client: fake}
	ok, err := b.Consume(ctx, "token-1", 90*time.Second)
	if err != nil || !ok {
		t.Fatalf("Consume = %v, err = %v", ok, err)
	}
	if fake.nxCalls != 1 || fake.nxKey != blacklistKeyPrefix+"token-1" || fake.nxValue != "1" || fake.nxTTL != 90 {
		t.Fatalf("unexpected SetNXEX call: calls=%d key=%q value=%v ttl=%d", fake.nxCalls, fake.nxKey, fake.nxValue, fake.nxTTL)
	}
	fake.nxResult = false
	ok, err = b.Consume(ctx, "token-1", 90*time.Second)
	if err != nil || ok {
		t.Fatalf("Consume existing = %v, err = %v", ok, err)
	}
	fake.nxResult = true
	ok, err = b.Consume(ctx, "token-short", 500*time.Millisecond)
	if err != nil || !ok || fake.nxTTL != 1 {
		t.Fatalf("sub-second Consume ok=%v err=%v ttl=%d", ok, err, fake.nxTTL)
	}
	before := fake.nxCalls
	ok, err = b.Consume(ctx, "token-zero", 0)
	if err != nil || ok || fake.nxCalls != before {
		t.Fatalf("zero ttl Consume ok=%v err=%v calls=%d", ok, err, fake.nxCalls-before)
	}
	wantErr := errors.New("redis down")
	fake.nxErr = wantErr
	if _, err := b.Consume(ctx, "token-err", time.Minute); !errors.Is(err, wantErr) {
		t.Fatalf("Consume error = %v, want %v", err, wantErr)
	}
}

func TestConsumeRefreshToken(t *testing.T) {
	m := newTestManager(t, time.Minute, time.Hour)
	ctx := context.Background()
	refresh, err := m.GenerateRefreshToken(1, "bob", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.ParseRefreshToken(refresh)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := m.ConsumeRefreshToken(ctx, refresh)
	if err != nil || !ok {
		t.Fatalf("first ConsumeRefreshToken = %v, err = %v", ok, err)
	}
	if revoked, err := m.IsRevoked(ctx, claims.ID); err != nil || !revoked {
		t.Fatalf("IsRevoked after consume = %v, err = %v", revoked, err)
	}
	ok, err = m.ConsumeRefreshToken(ctx, refresh)
	if err != nil || ok {
		t.Fatalf("second ConsumeRefreshToken = %v, err = %v", ok, err)
	}
	access, err := m.GenerateAccessToken(1, "bob", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConsumeRefreshToken(ctx, access); !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("ConsumeRefreshToken(access) err = %v, want ErrWrongTokenType", err)
	}
	if _, err := m.ConsumeRefreshToken(ctx, "not-a-token"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("ConsumeRefreshToken(invalid) err = %v, want ErrInvalidToken", err)
	}
}
