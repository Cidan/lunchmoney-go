package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// streamableRoundTrip boots the cmd's HTTP handler (built via httpHandler)
// against a captured-token httptest LM backend and returns a connected MCP
// client session plus an atomic-loaded pointer to the most recent
// Authorization header observed by the LM backend.
func streamableRoundTrip(t *testing.T, authSpec, token string, headers http.Header) (cs *mcp.ClientSession, gotAuth *atomic.Pointer[string]) {
	t.Helper()
	gotAuth = &atomic.Pointer[string]{}
	lmBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := r.Header.Get("Authorization")
		gotAuth.Store(&v)
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	t.Cleanup(lmBackend.Close)

	handler, _, err := httpHandler(token, authSpec, lmBackend.URL)
	if err != nil {
		t.Fatalf("httpHandler: %v", err)
	}

	mcpHTTPSrv := httptest.NewServer(handler)
	t.Cleanup(mcpHTTPSrv.Close)

	transport := &mcp.StreamableClientTransport{
		Endpoint:   mcpHTTPSrv.URL,
		HTTPClient: &http.Client{Transport: addingHeaders{base: http.DefaultTransport, headers: headers}},
	}
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0.0.0"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	cs, err = mcpClient.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs, gotAuth
}

// addingHeaders adds a fixed set of headers to every outbound request.
type addingHeaders struct {
	base    http.RoundTripper
	headers http.Header
}

func (a addingHeaders) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	for k, vv := range a.headers {
		for _, v := range vv {
			r2.Header.Set(k, v)
		}
	}
	return a.base.RoundTrip(r2)
}

func TestRunHTTP_StaticTokenMode(t *testing.T) {
	t.Parallel()
	cs, gotAuth := streamableRoundTrip(t, "", "static-token-1234", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "lm_me_get"}); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	got := gotAuth.Load()
	if got == nil || *got != "Bearer static-token-1234" {
		t.Fatalf("LM backend Authorization = %v", got)
	}
}

func TestRunHTTP_HeaderAuthMode(t *testing.T) {
	t.Parallel()
	headers := http.Header{"X-LM-Token": []string{"per-request-tok-1234"}}
	cs, gotAuth := streamableRoundTrip(t, "header:X-LM-Token", "", headers)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "lm_me_get"}); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	got := gotAuth.Load()
	if got == nil || *got != "Bearer per-request-tok-1234" {
		t.Fatalf("LM backend Authorization = %v", got)
	}
}
