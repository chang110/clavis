package middleware

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

func TestCORSAndRequestLog(t *testing.T) {
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(CORS("https://a.example, https://b.example"), RequestLog())
		s.BindHandler("/ping", func(r *ghttp.Request) {
			r.Response.Write("pong")
		})
	})

	t.Run("allowed origin headers", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set("Origin", "https://a.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || string(body) != "pong" {
			t.Fatalf("status=%d body=%q", resp.StatusCode, string(body))
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://a.example" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if resp.Header.Get("Access-Control-Allow-Credentials") != "true" || !strings.Contains(resp.Header.Get("Vary"), "Origin") {
			t.Fatalf("unexpected CORS headers: %v", resp.Header)
		}
		if resp.Header.Get(HeaderRequestId) == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("disallowed origin", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set("Origin", "https://evil.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
		}
		if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("Access-Control-Allow-Credentials = %q, want empty", got)
		}
	})

	t.Run("wildcard origin does not allow credentials", func(t *testing.T) {
		wildcardBase := startServer(t, func(s *ghttp.Server) {
			s.Use(CORS("*"))
			s.BindHandler("/ping", func(r *ghttp.Request) {
				r.Response.Write("pong")
			})
		})
		req, _ := http.NewRequest(http.MethodGet, wildcardBase+"/ping", nil)
		req.Header.Set("Origin", "https://app.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
		}
		if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("Access-Control-Allow-Credentials = %q, want empty", got)
		}
	})

	t.Run("request id passthrough", func(t *testing.T) {
		status, _ := doRequest(t, http.MethodGet, base+"/ping", "", map[string]string{HeaderRequestId: "req-123"})
		if status != http.StatusOK {
			t.Fatalf("status = %d", status)
		}
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set(HeaderRequestId, "req-123")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get(HeaderRequestId); got != "req-123" {
			t.Fatalf("X-Request-Id = %q, want req-123", got)
		}
	})

	t.Run("preflight options", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodOptions, base+"/ping", nil)
		req.Header.Set("Origin", "https://b.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", resp.StatusCode)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://b.example" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
	})
}
