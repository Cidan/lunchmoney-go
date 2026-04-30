package oauth2lm_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Cidan/lunchmoney-go/auth"
	"github.com/Cidan/lunchmoney-go/oauth2lm"
)

func TestToken_Valid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		tok  *oauth2lm.Token
		want bool
	}{
		{"nil receiver", nil, false},
		{"empty access", &oauth2lm.Token{}, false},
		{"empty access with expiry", &oauth2lm.Token{Expiry: time.Now().Add(time.Hour)}, false},
		{"zero expiry treated valid", &oauth2lm.Token{AccessToken: "x"}, true},
		{"expired", &oauth2lm.Token{AccessToken: "x", Expiry: time.Now().Add(-time.Minute)}, false},
		{"future near", &oauth2lm.Token{AccessToken: "x", Expiry: time.Now().Add(5 * time.Second)}, false}, // within 10s skew
		{"future far", &oauth2lm.Token{AccessToken: "x", Expiry: time.Now().Add(time.Hour)}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.tok.Valid(); got != tc.want {
				t.Errorf("Valid() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestConfig_AuthCodeURL_StubReturnsEmpty(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{ClientID: "abc"}
	if got := cfg.AuthCodeURL("state"); got != "" {
		t.Errorf("AuthCodeURL = %q, want empty (stub)", got)
	}
}

func TestConfig_Exchange_NotImplemented(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{}
	_, err := cfg.Exchange(context.Background(), "code")
	if !errors.Is(err, auth.ErrOAuth2NotImplemented) {
		t.Errorf("Exchange err = %v, want ErrOAuth2NotImplemented", err)
	}
}

func TestConfig_TokenSource_StubReturnsNotImplemented(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{}
	src := cfg.TokenSource(context.Background(), &oauth2lm.Token{AccessToken: "seed"})
	if src == nil {
		t.Fatal("TokenSource returned nil")
	}
	if _, err := src.Token(context.Background()); !errors.Is(err, auth.ErrOAuth2NotImplemented) {
		t.Errorf("Token err = %v", err)
	}
}

func TestConfig_SourceFromStore_StubReturnsNotImplemented(t *testing.T) {
	t.Parallel()
	cfg := &oauth2lm.Config{}
	store := &fakeStore{}
	src := cfg.SourceFromStore(store, "user-1")
	if src == nil {
		t.Fatal("SourceFromStore returned nil")
	}
	if _, err := src.Token(context.Background()); !errors.Is(err, auth.ErrOAuth2NotImplemented) {
		t.Errorf("Token err = %v", err)
	}
}

func TestTokenStore_PutGetRoundTrip_OnFakeStore(t *testing.T) {
	t.Parallel()
	store := &fakeStore{}
	tok := &oauth2lm.Token{AccessToken: "a"}
	if err := store.Put(context.Background(), "id", tok); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(context.Background(), "id")
	if err != nil {
		t.Fatal(err)
	}
	if got != tok {
		t.Errorf("round trip lost token")
	}
}

type fakeStore struct {
	tok *oauth2lm.Token
}

func (s *fakeStore) Get(ctx context.Context, id string) (*oauth2lm.Token, error) {
	return s.tok, nil
}
func (s *fakeStore) Put(ctx context.Context, id string, t *oauth2lm.Token) error {
	s.tok = t
	return nil
}
