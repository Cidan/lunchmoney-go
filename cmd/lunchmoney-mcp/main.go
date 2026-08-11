// lunchmoney-mcp is the Lunch Money MCP server. It exposes the v2 API as
// MCP tools over either stdio or Streamable HTTP.
//
// Usage:
//
//	lunchmoney-mcp                                # stdio, $LUNCHMONEY_TOKEN
//	lunchmoney-mcp --token TOK                    # stdio, explicit token
//	lunchmoney-mcp --transport http --addr :8080 --token TOK
//	lunchmoney-mcp --transport http --addr :8080 --auth header:X-LM-Token
//
// Auth modes:
//   - --token / $LUNCHMONEY_TOKEN: every request uses this static token.
//   - --auth header:NAME (HTTP only): the named header is used as the
//     bearer token for that request only. The MCP server runs in
//     ContextAuth mode under the hood.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	lunchmoney "github.com/Cidan/lunchmoney-go"
	"github.com/Cidan/lunchmoney-go/auth"
	"github.com/Cidan/lunchmoney-go/internal/mcptools"
)

const serverName = "lunchmoney-mcp"
const serverVersion = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalf("%s: %v", serverName, err)
	}
}

func run(argv []string) error {
	fs := flag.NewFlagSet(serverName, flag.ContinueOnError)
	transport := fs.String("transport", "stdio", "transport: stdio or http")
	addr := fs.String("addr", ":8080", "HTTP listen address (only for --transport http)")
	token := fs.String("token", "", "Lunch Money bearer token (overrides $LUNCHMONEY_TOKEN)")
	authSpec := fs.String("auth", "", "stateless auth source for HTTP mode, e.g. header:X-LM-Token")
	baseURL := fs.String("base-url", "", "API base URL (defaults to production; use 'mock' for the static mock server)")
	if err := fs.Parse(argv); err != nil {
		return err
	}

	if *token == "" {
		*token = os.Getenv("LUNCHMONEY_TOKEN")
	}

	switch *transport {
	case "stdio":
		return runStdio(*token, resolveBaseURL(*baseURL))
	case "http":
		return runHTTP(*addr, *token, *authSpec, resolveBaseURL(*baseURL))
	default:
		return fmt.Errorf("unknown --transport %q", *transport)
	}
}

func resolveBaseURL(s string) string {
	switch strings.ToLower(s) {
	case "":
		return ""
	case "mock":
		return lunchmoney.MockBaseURL
	default:
		return s
	}
}

// buildClient returns a Client configured with WithStaticToken or
// WithContextAuth (when token is empty, expecting per-call ctx values).
func buildClient(token, baseURL string, mode string) (*lunchmoney.Client, error) {
	opts := []lunchmoney.Option{lunchmoney.WithUserAgent(serverName + "/" + serverVersion)}
	if baseURL != "" {
		opts = append(opts, lunchmoney.WithBaseURL(baseURL))
	}
	switch mode {
	case "static":
		if token == "" {
			return nil, errors.New("static mode requires --token or $LUNCHMONEY_TOKEN")
		}
		opts = append(opts, lunchmoney.WithStaticToken(token))
	case "context":
		opts = append(opts, lunchmoney.WithContextAuth())
	default:
		return nil, fmt.Errorf("unknown auth mode %q", mode)
	}
	return lunchmoney.NewClient(opts...)
}

// NewServer constructs an MCP server with all Lunch Money tools registered
// against c. Exposed for testing.
func NewServer(c *lunchmoney.Client) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, &mcp.ServerOptions{
		Instructions: mcptools.Instructions,
	})
	mcptools.Register(srv, c)
	return srv
}

func runStdio(token, baseURL string) error {
	c, err := buildClient(token, baseURL, "static")
	if err != nil {
		return err
	}
	srv := NewServer(c)
	return srv.Run(context.Background(), &mcp.StdioTransport{})
}

func runHTTP(addr, token, authSpec, baseURL string) error {
	handler, mode, err := httpHandler(token, authSpec, baseURL)
	if err != nil {
		return err
	}
	log.Printf("%s listening on %s (%s)", serverName, addr, mode)
	return http.ListenAndServe(addr, handler)
}

// httpHandler builds the http.Handler that runHTTP serves. Returned in
// addition to the handler is a short string describing the auth mode (used
// for log output) and any setup error.
func httpHandler(token, authSpec, baseURL string) (http.Handler, string, error) {
	switch {
	case authSpec == "" && token != "":
		c, err := buildClient(token, baseURL, "static")
		if err != nil {
			return nil, "", err
		}
		srv := NewServer(c)
		return mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
			return srv
		}, nil), "static token", nil

	case strings.HasPrefix(authSpec, "header:"):
		headerName := strings.TrimPrefix(authSpec, "header:")
		if headerName == "" {
			return nil, "", errors.New("--auth header: requires a header name, e.g. header:X-LM-Token")
		}
		return mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
			return newHeaderAuthServer(baseURL, headerName, req.Header.Get(headerName))
		}, nil), "header auth: " + headerName, nil

	default:
		return nil, "", errors.New("HTTP mode requires either --token or --auth header:NAME")
	}
}

// newHeaderAuthServer builds a per-request MCP server in ContextAuth mode
// with `tok` (the value of the configured header) stamped onto every tool
// call's context. If the client cannot be built (e.g. because of a future
// option-side error), the returned server has no tools registered, so the
// MCP client receives a clean "method not found" rather than a panic.
func newHeaderAuthServer(baseURL, headerName, tok string) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, &mcp.ServerOptions{
		Instructions: mcptools.Instructions,
	})
	c, err := buildClient("", baseURL, "context")
	if err != nil {
		log.Printf("header-auth client build failed (%s): %v", headerName, err)
		return srv
	}
	mcptools.Register(srv, c)
	srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			return next(auth.WithToken(ctx, tok), method, req)
		}
	})
	return srv
}
