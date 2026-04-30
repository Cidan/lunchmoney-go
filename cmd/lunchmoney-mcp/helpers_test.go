package main

import (
	"strings"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func TestResolveBaseURL(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":                   "",
		"mock":               lunchmoney.MockBaseURL,
		"MOCK":               lunchmoney.MockBaseURL,
		"https://x.test/v2":  "https://x.test/v2",
	}
	for in, want := range cases {
		if got := resolveBaseURL(in); got != want {
			t.Errorf("resolveBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildClient_Static_RequiresToken(t *testing.T) {
	t.Parallel()
	if _, err := buildClient("", "", "static"); err == nil {
		t.Error("expected error for empty token in static mode")
	}
	c, err := buildClient("static-token-1234", "", "static")
	if err != nil {
		t.Fatalf("buildClient: %v", err)
	}
	if got := c.AuthMode(); got != "static" {
		t.Errorf("AuthMode = %q", got)
	}
}

func TestBuildClient_Context(t *testing.T) {
	t.Parallel()
	// context mode does not require a token at construction time
	c, err := buildClient("", "", "context")
	if err != nil {
		t.Fatalf("buildClient: %v", err)
	}
	if got := c.AuthMode(); got != "context" {
		t.Errorf("AuthMode = %q", got)
	}
}

func TestBuildClient_UnknownMode(t *testing.T) {
	t.Parallel()
	if _, err := buildClient("x", "", "blarg"); err == nil {
		t.Error("expected error for unknown mode")
	}
}

func TestBuildClient_BaseURLApplied(t *testing.T) {
	t.Parallel()
	c, err := buildClient("static-token-1234", "https://example.com", "static")
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL() != "https://example.com" {
		t.Errorf("BaseURL = %q", c.BaseURL())
	}
}

func TestRun_UnknownTransport(t *testing.T) {
	t.Parallel()
	err := run([]string{"--transport", "bogus"})
	if err == nil || !strings.Contains(err.Error(), "unknown --transport") {
		t.Errorf("err = %v", err)
	}
}

// The t.Setenv-using tests share the global LUNCHMONEY_TOKEN env var, so
// they cannot use t.Parallel().

func TestRun_StdioRequiresToken(t *testing.T) {
	t.Setenv("LUNCHMONEY_TOKEN", "")
	err := run([]string{"--transport", "stdio"})
	if err == nil {
		t.Fatal("expected error when no token supplied")
	}
}

func TestRun_HTTPRequiresAuthOrToken(t *testing.T) {
	t.Setenv("LUNCHMONEY_TOKEN", "")
	err := run([]string{"--transport", "http"})
	if err == nil || !strings.Contains(err.Error(), "HTTP mode requires") {
		t.Errorf("err = %v", err)
	}
}

func TestRun_HTTPInvalidHeaderAuth(t *testing.T) {
	t.Setenv("LUNCHMONEY_TOKEN", "")
	err := run([]string{"--transport", "http", "--auth", "header:"})
	if err == nil || !strings.Contains(err.Error(), "header") {
		t.Errorf("err = %v", err)
	}
}
