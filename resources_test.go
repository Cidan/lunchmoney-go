package lunchmoney_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

// resources_test.go holds cross-cutting client tests that are not specific
// to any one resource — User-Agent default, 429 retry behavior. Per-resource
// tests live in <resource>_test.go siblings.

func TestClient_RetryOn429(t *testing.T) {
	t.Parallel()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n < 3 {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "rate limited", http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()

	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithStaticToken("static"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Me.Get(context.Background()); err != nil {
		t.Fatalf("Me.Get: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("expected 3 attempts (2 x 429, 1 x 200), got %d", got)
	}
}

func TestUserAgentDefault(t *testing.T) {
	t.Parallel()
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()
	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithStaticToken("static"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Me.Get(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotUA != lunchmoney.DefaultUserAgent {
		t.Fatalf("UA = %q, want %q", gotUA, lunchmoney.DefaultUserAgent)
	}
}
