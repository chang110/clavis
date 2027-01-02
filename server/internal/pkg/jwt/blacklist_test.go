package jwt

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRedisClient struct {
	setCalls int
	setKey   string
	setValue any
	setTTL   int64
	setErr   error

	existsCalls int
	existsKeys  []string
	existsN     int64
	existsErr   error

	nxCalls  int
	nxKey    string
	nxValue  any
	nxTTL    int64
	nxResult bool
	nxErr    error
}

func (f *fakeRedisClient) SetEX(_ context.Context, key string, value any, ttlInSeconds int64) error {
	f.setCalls++
	f.setKey = key
	f.setValue = value
	f.setTTL = ttlInSeconds
	return f.setErr
}

func (f *fakeRedisClient) Exists(_ context.Context, keys ...string) (int64, error) {
	f.existsCalls++
	f.existsKeys = append([]string(nil), keys...)
	return f.existsN, f.existsErr
}

func (f *fakeRedisClient) SetNXEX(_ context.Context, key string, value any, ttlInSeconds int64) (bool, error) {
	f.nxCalls++
	f.nxKey = key
	f.nxValue = value
	f.nxTTL = ttlInSeconds
	return f.nxResult, f.nxErr
}

func TestRedisBlacklist(t *testing.T) {
	ctx := context.Background()
	fake := &fakeRedisClient{}
	b := &redisBlacklist{client: fake}

	if err := b.Set(ctx, "token-1", 90*time.Second); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if fake.setCalls != 1 || fake.setKey != blacklistKeyPrefix+"token-1" || fake.setValue != "1" || fake.setTTL != 90 {
		t.Fatalf("unexpected SetEX call: calls=%d key=%q value=%v ttl=%d", fake.setCalls, fake.setKey, fake.setValue, fake.setTTL)
	}
	shortTTLs := []struct {
		name string
		ttl  time.Duration
		want int64
	}{
		{name: "sub-second rounds up", ttl: 500 * time.Millisecond, want: 1},
		{name: "exact second", ttl: time.Second, want: 1},
		{name: "fractional second rounds up", ttl: 1500 * time.Millisecond, want: 2},
	}
	for _, tc := range shortTTLs {
		before := fake.setCalls
		if err := b.Set(ctx, "token-short", tc.ttl); err != nil {
			t.Fatalf("Set with %s ttl: %v", tc.name, err)
		}
		if fake.setCalls != before+1 || fake.setTTL != tc.want {
			t.Fatalf("Set with %s ttl: calls=%d ttl=%d, want ttl=%d", tc.name, fake.setCalls-before, fake.setTTL, tc.want)
		}
	}
	before := fake.setCalls
	if err := b.Set(ctx, "token-2", 0); err != nil {
		t.Fatalf("Set with zero ttl: %v", err)
	}
	if fake.setCalls != before {
		t.Fatalf("Set with zero ttl called Redis: calls=%d", fake.setCalls-before)
	}

	fake.existsN = 1
	got, err := b.Has(ctx, "token-1")
	if err != nil || !got {
		t.Fatalf("Has existing = %v, err = %v", got, err)
	}
	if fake.existsCalls != 1 || len(fake.existsKeys) != 1 || fake.existsKeys[0] != blacklistKeyPrefix+"token-1" {
		t.Fatalf("unexpected Exists call: calls=%d keys=%v", fake.existsCalls, fake.existsKeys)
	}

	fake.existsN = 0
	got, err = b.Has(ctx, "token-2")
	if err != nil || got {
		t.Fatalf("Has missing = %v, err = %v", got, err)
	}

	wantErr := errors.New("redis down")
	fake.setErr = wantErr
	if err := b.Set(ctx, "token-3", time.Minute); !errors.Is(err, wantErr) {
		t.Fatalf("Set error = %v, want %v", err, wantErr)
	}
	fake.existsErr = wantErr
	if _, err := b.Has(ctx, "token-3"); !errors.Is(err, wantErr) {
		t.Fatalf("Has error = %v, want %v", err, wantErr)
	}
}

func TestNewBlacklist(t *testing.T) {
	mem, err := NewBlacklist("")
	if err != nil {
		t.Fatalf("NewBlacklist(empty): %v", err)
	}
	if _, ok := mem.(*memoryBlacklist); !ok {
		t.Fatalf("NewBlacklist(empty) = %T, want *memoryBlacklist", mem)
	}

	rb, err := NewBlacklist("127.0.0.1:6379")
	if err != nil {
		t.Fatalf("NewBlacklist(redis): %v", err)
	}
	if _, ok := rb.(*redisBlacklist); !ok {
		t.Fatalf("NewBlacklist(redis) = %T, want *redisBlacklist", rb)
	}
}
