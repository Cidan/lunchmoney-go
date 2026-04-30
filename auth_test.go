package lunchmoney_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
	"github.com/Cidan/lunchmoney-go/auth"
	"github.com/Cidan/lunchmoney-go/oauth2lm"
)

// errStore is a TokenStore that returns whatever was placed in it. Used to
// drive the TokenStore-mode happy path through the live transport without
// actually hitting OAuth2.
type errStore struct {
	tok *oauth2lm.Token
	err error
}

func (s *errStore) Get(ctx context.Context, id string) (*oauth2lm.Token, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.tok, nil
}
func (s *errStore) Put(ctx context.Context, id string, t *oauth2lm.Token) error {
	s.tok = t
	return nil
}

// errSource is a TokenSource backed by a constant token.
type errSource struct {
	tok *oauth2lm.Token
	err error
}

func (s *errSource) Token(ctx context.Context) (*oauth2lm.Token, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.tok, nil
}

func newTestServer(t *testing.T, handler http.HandlerFunc) (*lunchmoney.Client, *httptest.Server, *http.Request) {
	t.Helper()
	var lastReq *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Drain body so the request can be observed without races.
		if r.Body != nil {
			_, _ = io.Copy(io.Discard, r.Body)
			_ = r.Body.Close()
		}
		lastReq = r.Clone(context.Background())
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := lunchmoney.NewClient(
		lunchmoney.WithBaseURL(srv.URL),
		lunchmoney.WithStaticToken("static-test-token"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, srv, lastReq
}

func TestNewClient_NoAuthMode(t *testing.T) {
	t.Parallel()
	_, err := lunchmoney.NewClient()
	if !errors.Is(err, lunchmoney.ErrNoAuthMode) {
		t.Fatalf("got %v, want ErrNoAuthMode", err)
	}
}

func TestNewClient_ConflictingModes(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{}
	store := &errStore{}
	src := &errSource{}

	pairs := []struct {
		name string
		opts []lunchmoney.Option
	}{
		{"static+context", []lunchmoney.Option{lunchmoney.WithStaticToken("a"), lunchmoney.WithContextAuth()}},
		{"static+source", []lunchmoney.Option{lunchmoney.WithStaticToken("a"), lunchmoney.WithTokenSource(src)}},
		{"static+store", []lunchmoney.Option{lunchmoney.WithStaticToken("a"), lunchmoney.WithTokenStore(cfg, store)}},
		{"context+source", []lunchmoney.Option{lunchmoney.WithContextAuth(), lunchmoney.WithTokenSource(src)}},
		{"context+store", []lunchmoney.Option{lunchmoney.WithContextAuth(), lunchmoney.WithTokenStore(cfg, store)}},
		{"source+store", []lunchmoney.Option{lunchmoney.WithTokenSource(src), lunchmoney.WithTokenStore(cfg, store)}},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			_, err := lunchmoney.NewClient(p.opts...)
			if !errors.Is(err, lunchmoney.ErrConflictingAuthModes) {
				t.Fatalf("%s: got %v, want ErrConflictingAuthModes", p.name, err)
			}
		})
	}
}

func TestStaticMode_RejectsContextValues(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("server should not have been called")
	}))
	defer srv.Close()
	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithStaticToken("static"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("with token", func(t *testing.T) {
		ctx := auth.WithToken(context.Background(), "ctx-token")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
	t.Run("with token id", func(t *testing.T) {
		ctx := auth.WithTokenID(context.Background(), "user-1")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
}

func TestContextAuthMode(t *testing.T) {
	t.Parallel()
	gotAuth := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()

	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithContextAuth())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("missing token in ctx", func(t *testing.T) {
		_, err := c.Me.Get(context.Background())
		if !errors.Is(err, lunchmoney.ErrMissingContextToken) {
			t.Fatalf("got %v, want ErrMissingContextToken", err)
		}
	})
	t.Run("with token id", func(t *testing.T) {
		ctx := auth.WithTokenID(context.Background(), "user-1")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
	t.Run("with valid token", func(t *testing.T) {
		ctx := auth.WithToken(context.Background(), "ctx-token-abc")
		if _, err := c.Me.Get(ctx); err != nil {
			t.Fatalf("Me.Get: %v", err)
		}
		if gotAuth != "Bearer ctx-token-abc" {
			t.Fatalf("Authorization header = %q, want Bearer ctx-token-abc", gotAuth)
		}
	})
}

func TestTokenSourceMode(t *testing.T) {
	t.Parallel()
	gotAuth := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()

	src := &errSource{tok: &oauth2lm.Token{AccessToken: "src-token", Expiry: time.Now().Add(time.Hour)}}
	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithTokenSource(src))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("with token in ctx -> mismatch", func(t *testing.T) {
		ctx := auth.WithToken(context.Background(), "ctx-token")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
	t.Run("with token id -> mismatch", func(t *testing.T) {
		ctx := auth.WithTokenID(context.Background(), "user-1")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
	t.Run("happy path", func(t *testing.T) {
		if _, err := c.Me.Get(context.Background()); err != nil {
			t.Fatalf("Me.Get: %v", err)
		}
		if gotAuth != "Bearer src-token" {
			t.Fatalf("Authorization header = %q, want Bearer src-token", gotAuth)
		}
	})
	t.Run("source error propagates", func(t *testing.T) {
		want := errors.New("boom")
		bad := &errSource{err: want}
		c2, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithTokenSource(bad))
		if err != nil {
			t.Fatal(err)
		}
		_, err = c2.Me.Get(context.Background())
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want wrapped boom", err)
		}
	})
}

func TestTokenStoreMode(t *testing.T) {
	t.Parallel()
	gotAuth := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer srv.Close()

	store := &errStore{tok: &oauth2lm.Token{AccessToken: "store-token", Expiry: time.Now().Add(time.Hour)}}
	c, err := lunchmoney.NewClient(
		lunchmoney.WithBaseURL(srv.URL),
		lunchmoney.WithTokenStore(&oauth2lm.Config{}, store),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("missing token id", func(t *testing.T) {
		_, err := c.Me.Get(context.Background())
		if !errors.Is(err, lunchmoney.ErrMissingContextTokenID) {
			t.Fatalf("got %v, want ErrMissingContextTokenID", err)
		}
	})
	t.Run("with raw token in ctx", func(t *testing.T) {
		ctx := auth.WithToken(context.Background(), "ctx-token")
		_, err := c.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrAuthModeMismatch) {
			t.Fatalf("got %v, want ErrAuthModeMismatch", err)
		}
	})
	t.Run("happy path", func(t *testing.T) {
		ctx := auth.WithTokenID(context.Background(), "user-1")
		if _, err := c.Me.Get(ctx); err != nil {
			t.Fatalf("Me.Get: %v", err)
		}
		if gotAuth != "Bearer store-token" {
			t.Fatalf("Authorization header = %q, want Bearer store-token", gotAuth)
		}
	})
	t.Run("store returns no token -> not implemented", func(t *testing.T) {
		empty := &errStore{}
		c2, err := lunchmoney.NewClient(
			lunchmoney.WithBaseURL(srv.URL),
			lunchmoney.WithTokenStore(&oauth2lm.Config{}, empty),
		)
		if err != nil {
			t.Fatal(err)
		}
		ctx := auth.WithTokenID(context.Background(), "user-1")
		_, err = c2.Me.Get(ctx)
		if !errors.Is(err, lunchmoney.ErrOAuth2NotImplemented) {
			t.Fatalf("got %v, want ErrOAuth2NotImplemented", err)
		}
	})
}

func TestAPIError_DecodesLMError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(map[string]any{
			"message": "Request Validation Failure",
			"errors": []map[string]any{
				{"errMsg": "must be integer", "instancePath": "/query/category_id", "keyword": "type"},
			},
		})
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithStaticToken("static"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Me.Get(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *lunchmoney.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *lunchmoney.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode=%d, want 400", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Message, "Validation Failure") {
		t.Errorf("Message=%q, want substring 'Validation Failure'", apiErr.Message)
	}
	if len(apiErr.Errors) != 1 || apiErr.Errors[0].Keyword != "type" {
		t.Errorf("Errors=%+v, want one entry with Keyword=type", apiErr.Errors)
	}
}

func TestStaticMode_SendsAuthHeader(t *testing.T) {
	t.Parallel()
	c, _, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer static-test-token" {
			http.Error(w, "bad auth", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	})
	if _, err := c.Me.Get(context.Background()); err != nil {
		t.Fatalf("Me.Get: %v", err)
	}
}

func TestAuthMode_String(t *testing.T) {
	t.Parallel()
	cases := map[string][]lunchmoney.Option{
		"static":              {lunchmoney.WithStaticToken("x")},
		"context":             {lunchmoney.WithContextAuth()},
		"oauth2-token-source": {lunchmoney.WithTokenSource(&errSource{tok: &oauth2lm.Token{AccessToken: "x"}})},
		"oauth2-token-store":  {lunchmoney.WithTokenStore(&oauth2lm.Config{}, &errStore{})},
	}
	for want, opts := range cases {
		c, err := lunchmoney.NewClient(opts...)
		if err != nil {
			t.Fatalf("%s: NewClient: %v", want, err)
		}
		if got := c.AuthMode(); got != want {
			t.Errorf("AuthMode() = %q, want %q", got, want)
		}
	}
}

func TestOAuth2Stub_ReturnsNotImplemented(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{ClientID: "id", ClientSecret: "shh"}
	if _, err := cfg.Exchange(context.Background(), "code"); !errors.Is(err, lunchmoney.ErrOAuth2NotImplemented) {
		t.Errorf("Exchange: got %v, want ErrOAuth2NotImplemented", err)
	}
	src := cfg.TokenSource(context.Background(), &oauth2lm.Token{AccessToken: "seed"})
	if _, err := src.Token(context.Background()); !errors.Is(err, lunchmoney.ErrOAuth2NotImplemented) {
		t.Errorf("TokenSource.Token: got %v, want ErrOAuth2NotImplemented", err)
	}
}
