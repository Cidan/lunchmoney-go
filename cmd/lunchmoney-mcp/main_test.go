package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	lunchmoney "github.com/Cidan/lunchmoney-go"
	"github.com/Cidan/lunchmoney-go/internal/mcptools"
)

// TestStdio_ToolsList smokes the MCP server in-process: it boots a server
// over the SDK's in-memory transport pair, calls tools/list, and asserts
// every Lunch Money tool we registered is returned.
func TestStdio_ToolsList(t *testing.T) {
	t.Parallel()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()

	c, err := lunchmoney.NewClient(lunchmoney.WithStaticToken("smoketest12345"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server := NewServer(c)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	defer serverSession.Close()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.0"}, nil)
	clientSession, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	defer clientSession.Close()

	initResult := clientSession.InitializeResult()
	if initResult == nil || initResult.Instructions == "" {
		t.Fatalf("expected non-empty instructions in InitializeResult")
	}
	if initResult.Instructions != mcptools.Instructions {
		t.Errorf("got instructions %q, want %q", initResult.Instructions, mcptools.Instructions)
	}

	resp, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	got := make(map[string]struct{}, len(resp.Tools))
	for _, tool := range resp.Tools {
		got[tool.Name] = struct{}{}
		if tool.Name == "lm_transactions_split" && !strings.Contains(tool.Description, "lm_transactions_split") {
			t.Errorf("lm_transactions_split description missing expected guidance: %q", tool.Description)
		}
		if tool.Name == "lm_transactions_create" && !strings.Contains(tool.Description, "lm_transactions_split") {
			t.Errorf("lm_transactions_create description missing expected guidance: %q", tool.Description)
		}
	}
	want := []string{
		"lm_me_get",
		"lm_summary_get",
		"lm_categories_list",
		"lm_categories_get",
		"lm_categories_create",
		"lm_categories_update",
		"lm_categories_delete",
		"lm_manual_accounts_list",
		"lm_manual_accounts_get",
		"lm_manual_accounts_create",
		"lm_manual_accounts_update",
		"lm_manual_accounts_delete",
		"lm_plaid_accounts_list",
		"lm_plaid_accounts_get",
		"lm_plaid_accounts_fetch",
		"lm_tags_list",
		"lm_tags_get",
		"lm_tags_create",
		"lm_tags_update",
		"lm_tags_delete",
		"lm_recurring_list",
		"lm_recurring_get",
		"lm_budgets_settings_get",
		"lm_budgets_upsert",
		"lm_budgets_delete",
		"lm_transactions_list",
		"lm_transactions_get",
		"lm_transactions_create",
		"lm_transactions_update",
		"lm_transactions_delete",
		"lm_transactions_bulk_update",
		"lm_transactions_bulk_delete",
		"lm_transactions_group",
		"lm_transactions_ungroup",
		"lm_transactions_split",
		"lm_transactions_unsplit",
		"lm_transactions_attachment_upload",
		"lm_transactions_attachment_url",
		"lm_transactions_attachment_delete",
	}
	sort.Strings(want)
	missing := []string{}
	for _, n := range want {
		if _, ok := got[n]; !ok {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		names := make([]string, 0, len(got))
		for k := range got {
			names = append(names, k)
		}
		sort.Strings(names)
		t.Fatalf("missing tools: %v\ngot tools: %v", missing, names)
	}
	if len(got) != len(want) {
		names := make([]string, 0, len(got))
		for k := range got {
			names = append(names, k)
		}
		sort.Strings(names)
		t.Fatalf("registered %d tools, want exactly %d (the spec endpoint count). got: %v", len(got), len(want), names)
	}
}

// TestStdio_CallToolRoundTrip exercises a single tool call end-to-end.
// The Lunch Money client points at an httptest server so we don't need
// network access.
func TestStdio_CallToolRoundTrip(t *testing.T) {
	t.Parallel()
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":42,"account_id":1,"name":"Smoke","email":"smoke@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
	}))
	defer apiSrv.Close()

	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(apiSrv.URL), lunchmoney.WithStaticToken("smoketest12345"))
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(c)

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ss, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0.0.0"}, nil)
	cs, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "lm_me_get"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if len(res.Content) == 0 {
		t.Fatal("no content returned")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] is %T, want *mcp.TextContent", res.Content[0])
	}
	if !strings.Contains(tc.Text, "\"name\": \"Smoke\"") {
		t.Errorf("unexpected text content: %s", tc.Text)
	}
	var user lunchmoney.User
	if err := json.Unmarshal([]byte(tc.Text), &user); err != nil {
		t.Errorf("returned text is not valid JSON: %v", err)
	} else if user.Id != 42 {
		t.Errorf("decoded id = %d, want 42", user.Id)
	}
}
