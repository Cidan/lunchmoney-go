package lunchmoney

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// These tests live in package lunchmoney (white-box) so we can exercise
// unexported helpers like waitForRetry and buildMultipart without leaking
// them into the public API.

func TestWaitForRetry_NumericHeader(t *testing.T) {
	t.Parallel()
	start := time.Now()
	if err := waitForRetry(context.Background(), "1"); err != nil {
		t.Fatalf("waitForRetry: %v", err)
	}
	if elapsed := time.Since(start); elapsed < time.Second-100*time.Millisecond {
		t.Errorf("returned too quickly: %v", elapsed)
	}
}

func TestWaitForRetry_HTTPDateHeader(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(800 * time.Millisecond).UTC().Format(http.TimeFormat)
	start := time.Now()
	if err := waitForRetry(context.Background(), future); err != nil {
		t.Fatalf("waitForRetry: %v", err)
	}
	// HTTP-date has 1-second resolution so we don't assert lower bound, only upper.
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("waited too long: %v", elapsed)
	}
}

func TestWaitForRetry_NoHeader_UsesDefault(t *testing.T) {
	t.Parallel()
	start := time.Now()
	if err := waitForRetry(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < retryAfterDefault-100*time.Millisecond {
		t.Errorf("did not honour default: %v", elapsed)
	}
}

func TestWaitForRetry_Cap(t *testing.T) {
	t.Parallel()
	start := time.Now()
	// 9999 seconds requested but cap is 30s; we cancel via ctx after 200ms
	// to avoid waiting the full 30s.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err := waitForRetry(ctx, "9999")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 1*time.Second {
		t.Errorf("waited longer than expected after ctx cancel: %v", elapsed)
	}
}

func TestWaitForRetry_CtxCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitForRetry(ctx, "30"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestBuildMultipart_RoundTrip(t *testing.T) {
	t.Parallel()
	fields := map[string]string{"k1": "v1", "k2": "v2"}
	pngBody := []byte("PNG-bytes")
	files := []multipartFile{{
		FieldName:   "file",
		FileName:    "x.png",
		ContentType: "image/png",
		Reader:      bytes.NewReader(pngBody),
	}}
	body, ct, err := buildMultipart(fields, files)
	if err != nil {
		t.Fatalf("buildMultipart: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
		t.Fatalf("Content-Type = %q (parse err: %v)", ct, err)
	}
	mr := multipart.NewReader(body, params["boundary"])
	gotFields := map[string]string{}
	gotFile := []byte(nil)
	gotFileName := ""
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("NextPart: %v", err)
		}
		if part.FileName() != "" {
			gotFileName = part.FileName()
			gotFile, _ = io.ReadAll(part)
			continue
		}
		val, _ := io.ReadAll(part)
		gotFields[part.FormName()] = string(val)
	}
	if gotFields["k1"] != "v1" || gotFields["k2"] != "v2" {
		t.Errorf("fields = %v", gotFields)
	}
	if gotFileName != "x.png" || !bytes.Equal(gotFile, pngBody) {
		t.Errorf("file = %q %q", gotFileName, gotFile)
	}
}

// rtFunc is a RoundTripper that delegates to fn — used to exercise
// WithHTTPClient.
type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWithHTTPClient_IsUsed(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	custom := &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		hits.Add(1)
		body := io.NopCloser(strings.NewReader(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
		return &http.Response{StatusCode: 200, Body: body, Header: http.Header{"Content-Type": []string{"application/json"}}}, nil
	})}
	c, err := NewClient(WithBaseURL("http://example.invalid"), WithHTTPClient(custom), WithStaticToken("static-1234"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Me.Get(context.Background()); err != nil {
		t.Fatalf("Me.Get: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("custom transport hit = %d, want 1", hits.Load())
	}
}

func TestWithUserAgent_Override(t *testing.T) {
	t.Parallel()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()
	c, err := NewClient(WithBaseURL(srv.URL), WithStaticToken("static-1234"), WithUserAgent("my-agent/9.9"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Me.Get(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got != "my-agent/9.9" {
		t.Fatalf("UA = %q", got)
	}
}

func TestWithBaseURL_TrimsTrailingSlash(t *testing.T) {
	t.Parallel()
	c, err := NewClient(WithBaseURL("https://example.com/v2/"), WithStaticToken("static-1234"))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.BaseURL(); got != "https://example.com/v2" {
		t.Errorf("BaseURL() = %q, want trimmed", got)
	}
}

func TestBaseURL_Default(t *testing.T) {
	t.Parallel()
	c, err := NewClient(WithStaticToken("static-1234"))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.BaseURL(); got != DefaultBaseURL {
		t.Errorf("BaseURL() = %q, want %q", got, DefaultBaseURL)
	}
}

func TestRawJSON_HappyPath(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/echo" {
			http.Error(w, "wrong route", 400)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	c, err := NewClient(WithBaseURL(srv.URL), WithStaticToken("static-1234"))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := c.RawJSON(context.Background(), "POST", "/echo", map[string]any{"k": "v"}, &out); err != nil {
		t.Fatalf("RawJSON: %v", err)
	}
	if out["k"] != "v" {
		t.Errorf("out = %v", out)
	}
}

func TestRawJSON_PropagatesAPIError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"message":"boom"}`))
	}))
	defer srv.Close()
	c, err := NewClient(WithBaseURL(srv.URL), WithStaticToken("static-1234"))
	if err != nil {
		t.Fatal(err)
	}
	err = c.RawJSON(context.Background(), "POST", "/oops", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v (%T), want *APIError", err, err)
	}
	if apiErr.StatusCode != 500 || apiErr.Message != "boom" {
		t.Errorf("apiErr = %+v", apiErr)
	}
}
