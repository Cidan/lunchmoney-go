package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

// toolBackend is an httptest server that responds to whatever LM API path
// each MCP tool happens to drive, with stub JSON. It captures the most
// recent path for assertion.
type toolBackend struct {
	srv      *httptest.Server
	mu       atomic.Value // string — last path observed
	method   atomic.Value // string — last method observed
}

func newToolBackend(t *testing.T) *toolBackend {
	tb := &toolBackend{}
	tb.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tb.mu.Store(r.URL.Path)
		tb.method.Store(r.Method)
		// Drain body so the handler is observed correctly even when ignored.
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/me":
			_, _ = w.Write([]byte(`{"id":1,"account_id":1,"name":"x","email":"x@x","budget_name":"b","primary_currency":"usd","api_key_label":null}`))
		case r.URL.Path == "/summary":
			_, _ = w.Write([]byte(`{"categories":[]}`))
		case strings.HasPrefix(r.URL.Path, "/categories"):
			if r.URL.Path == "/categories" {
				_, _ = w.Write([]byte(`{"categories":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"name":"X","is_income":false,"exclude_from_budget":false,"exclude_from_totals":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","is_group":false,"order":1,"collapsed":false,"archived":false,"group_id":null,"archived_at":null}`))
			}
		case strings.HasPrefix(r.URL.Path, "/manual_accounts"):
			if r.URL.Path == "/manual_accounts" {
				_, _ = w.Write([]byte(`{"manual_accounts":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"name":"X","institution_name":"i","display_name":null,"type":"cash","subtype":"cash","balance":"0.0","currency":"usd","to_base":0,"balance_as_of":"2025-01-01T00:00:00Z","status":"active","closed_on":null,"external_id":null,"exclude_from_transactions":false,"created_by_name":"u","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}`))
			}
		case strings.HasPrefix(r.URL.Path, "/plaid_accounts"):
			if r.URL.Path == "/plaid_accounts" {
				_, _ = w.Write([]byte(`{"plaid_accounts":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"date_linked":"2024-01-01","name":"X","type":"depository","subtype":"checking","mask":"1234","institution_name":"B","status":"active","last_import":"2025-01-01T00:00:00Z","balance":"0.0","currency":"usd","to_base":0,"balance_last_update":"2025-01-01T00:00:00Z","limit":null,"plaid_last_successful_update":"2025-01-01T00:00:00Z","external_id":null,"created_at":"2024-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}`))
			}
		case strings.HasPrefix(r.URL.Path, "/tags"):
			if r.URL.Path == "/tags" {
				_, _ = w.Write([]byte(`{"tags":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"name":"X","description":"","updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","text_color":"333","background_color":"FFE7D4","archived":false,"archived_at":null}`))
			}
		case strings.HasPrefix(r.URL.Path, "/recurring_items"):
			if r.URL.Path == "/recurring_items" {
				_, _ = w.Write([]byte(`{"recurring_items":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"start_date":"2024-01-01","end_date":null,"cadence":"monthly","payee":"X","amount":"100","currency":"usd","to_base":100,"category_id":1,"manual_account_id":null,"plaid_account_id":1,"description":null,"billing_date":"2024-01-01","type":"cleared","original_name":null,"source":"manual","notes":null,"matching":null,"transaction_criteria_granularity":"month","is_subscription":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","status":"active"}`))
			}
		case r.URL.Path == "/budgets/settings":
			_, _ = w.Write([]byte(`{"budget_period_granularity":"month","budget_income_option":"include","alignment":"calendar","reset_day_of_month":null,"primary_currency":"usd"}`))
		case r.URL.Path == "/budgets":
			if r.Method == "DELETE" {
				w.WriteHeader(204)
			} else {
				_, _ = w.Write([]byte(`{"budget":{"category_id":1,"start_date":"2025-01-01","amount":500,"currency":"usd"}}`))
			}
		case strings.HasPrefix(r.URL.Path, "/transactions/attachments/"):
			if r.Method == "DELETE" {
				w.WriteHeader(204)
			} else {
				_, _ = w.Write([]byte(`{"url":"https://files.example/abc.png"}`))
			}
		case r.URL.Path == "/transactions":
			if r.Method == "POST" {
				_, _ = w.Write([]byte(`{"transactions":[],"skipped_duplicates":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"transactions":[],"has_more":false}`))
			}
		case strings.HasPrefix(r.URL.Path, "/transactions/"):
			_, _ = w.Write([]byte(`{"id":1,"date":"2024-01-01","amount":"10.0","currency":"usd","to_base":10,"recurring_id":null,"payee":"X","original_name":null,"category_id":1,"notes":null,"status":"reviewed","is_pending":false,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","is_split_parent":false,"split_parent_id":null,"is_group_parent":false,"group_parent_id":null,"manual_account_id":null,"plaid_account_id":1,"tag_ids":[],"external_id":null,"source":"manual"}`))
		default:
			http.Error(w, "unhandled "+r.URL.Path, http.StatusNotFound)
		}
	}))
	t.Cleanup(tb.srv.Close)
	return tb
}

func (tb *toolBackend) URL() string         { return tb.srv.URL }
func (tb *toolBackend) LastPath() string    { v, _ := tb.mu.Load().(string); return v }
func (tb *toolBackend) LastMethod() string  { v, _ := tb.method.Load().(string); return v }

// inMemoryClient boots an MCP server pointed at the supplied lunchmoney
// client and returns a connected MCP client session. The returned session
// is closed by t.Cleanup.
func inMemoryClient(t *testing.T, c *lunchmoney.Client) *mcp.ClientSession {
	t.Helper()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	srv := NewServer(c)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	ss, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	t.Cleanup(func() { ss.Close() })

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0.0.0"}, nil)
	cs, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestMCPTools_RoundTripsAllReadAndMutationTools(t *testing.T) {
	t.Parallel()
	tb := newToolBackend(t)
	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(tb.URL()), lunchmoney.WithStaticToken("static-token-1234"))
	if err != nil {
		t.Fatal(err)
	}
	cs := inMemoryClient(t, c)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// (toolName, args, wantPath, wantMethod)
	cases := []struct {
		name       string
		args       map[string]any
		wantPath   string
		wantMethod string
	}{
		{"lm_me_get", map[string]any{}, "/me", "GET"},
		{"lm_summary_get", map[string]any{"start_date": "2025-07-01", "end_date": "2025-07-31"}, "/summary", "GET"},
		{"lm_categories_list", map[string]any{}, "/categories", "GET"},
		{"lm_categories_get", map[string]any{"id": 1}, "/categories/1", "GET"},
		{"lm_manual_accounts_list", map[string]any{}, "/manual_accounts", "GET"},
		{"lm_manual_accounts_get", map[string]any{"id": 1}, "/manual_accounts/1", "GET"},
		{"lm_plaid_accounts_list", map[string]any{}, "/plaid_accounts", "GET"},
		{"lm_plaid_accounts_get", map[string]any{"id": 1}, "/plaid_accounts/1", "GET"},
		{"lm_tags_list", map[string]any{}, "/tags", "GET"},
		{"lm_tags_get", map[string]any{"id": 1}, "/tags/1", "GET"},
		{"lm_recurring_list", map[string]any{}, "/recurring_items", "GET"},
		{"lm_recurring_get", map[string]any{"id": 1}, "/recurring_items/1", "GET"},
		{"lm_budgets_settings_get", map[string]any{}, "/budgets/settings", "GET"},
		{"lm_transactions_list", map[string]any{}, "/transactions", "GET"},
		{"lm_transactions_get", map[string]any{"id": 1}, "/transactions/1", "GET"},
		{"lm_transactions_create", map[string]any{"date": "2024-01-01", "payee": "X", "amount": "1.00"}, "/transactions", "POST"},
		{"lm_transactions_update", map[string]any{"id": 1, "patch": map[string]any{}}, "/transactions/1", "PUT"},
		{"lm_transactions_delete", map[string]any{"id": 1}, "/transactions/1", "DELETE"},
		// Branch coverage: optional args wired through.
		{"lm_categories_list", map[string]any{"format": "flattened", "is_group": true}, "/categories", "GET"},
		{"lm_categories_list", map[string]any{"format": "nested"}, "/categories", "GET"},
		{"lm_recurring_list", map[string]any{"start_date": "2024-01-01", "end_date": "2024-01-31"}, "/recurring_items", "GET"},
		{"lm_recurring_list", map[string]any{"include_suggested": true}, "/recurring_items", "GET"},
		{"lm_transactions_list", map[string]any{"start_date": "2024-01-01", "end_date": "2024-12-31", "limit": 10, "offset": 5, "status": "reviewed", "category_id": 1, "tag_id": 2}, "/transactions", "GET"},
		{"lm_transactions_list", map[string]any{
			"start_date": "2024-01-01", "end_date": "2024-12-31",
			"created_since": "2024-06-15T12:30:00Z", "updated_since": "2024-07-01T08:00:00Z",
			"limit": 10, "offset": 5, "status": "reviewed",
			"category_id": 1, "tag_id": 2, "manual_account_id": 3, "plaid_account_id": 4, "recurring_id": 5,
			"include_children": true, "include_group_children": false,
			"include_files": true, "include_metadata": false, "include_split_parents": true,
			"is_pending": true, "include_pending": false, "is_group_parent": true,
		}, "/transactions", "GET"},
		{"lm_transactions_create", map[string]any{"date": "2024-01-01", "payee": "X", "amount": "1.00", "currency": "usd", "category_id": 1, "manual_account_id": 2, "notes": "n"}, "/transactions", "POST"},
		{"lm_summary_get", map[string]any{
			"start_date": "2025-07-01", "end_date": "2025-07-31",
			"include_exclude_from_budgets": true,
			"include_occurrences":          true,
			"include_past_budget_dates":    true,
			"include_totals":               true,
			"include_rollover_pool":        true,
		}, "/summary", "GET"},

		// New write tools — every spec endpoint is now covered.
		{"lm_categories_create", map[string]any{"body": map[string]any{"name": "X"}}, "/categories", "POST"},
		{"lm_categories_update", map[string]any{"id": 1, "body": map[string]any{"name": "Y"}}, "/categories/1", "PUT"},
		{"lm_categories_delete", map[string]any{"id": 1}, "/categories/1", "DELETE"},
		{"lm_categories_delete", map[string]any{"id": 1, "force": true}, "/categories/1", "DELETE"},

		{"lm_tags_create", map[string]any{"body": map[string]any{"name": "Trip"}}, "/tags", "POST"},
		{"lm_tags_update", map[string]any{"id": 1, "body": map[string]any{"name": "Trip2"}}, "/tags/1", "PUT"},
		{"lm_tags_delete", map[string]any{"id": 1, "force": true}, "/tags/1", "DELETE"},

		{"lm_manual_accounts_create", map[string]any{"body": map[string]any{"name": "Cash", "type": "cash", "balance": "0"}}, "/manual_accounts", "POST"},
		{"lm_manual_accounts_update", map[string]any{"id": 1, "body": map[string]any{"name": "Renamed"}}, "/manual_accounts/1", "PUT"},
		{"lm_manual_accounts_delete", map[string]any{"id": 1}, "/manual_accounts/1", "DELETE"},
		{"lm_manual_accounts_delete", map[string]any{"id": 1, "delete_items": true, "delete_balance_history": true}, "/manual_accounts/1", "DELETE"},

		{"lm_plaid_accounts_fetch", map[string]any{}, "/plaid_accounts/fetch", "POST"},
		{"lm_plaid_accounts_fetch", map[string]any{"start_date": "2024-01-01", "end_date": "2024-12-31", "id": 1}, "/plaid_accounts/fetch", "POST"},

		{"lm_budgets_upsert", map[string]any{"body": map[string]any{"start_date": "2025-01-01", "category_id": 1, "amount": 500, "currency": "usd"}}, "/budgets", "PUT"},
		{"lm_budgets_delete", map[string]any{"category_id": 1, "start_date": "2025-01-01"}, "/budgets", "DELETE"},

		{"lm_transactions_bulk_update", map[string]any{"body": map[string]any{"transactions": []map[string]any{{"id": 1, "notes": "n"}}}}, "/transactions", "PUT"},
		{"lm_transactions_bulk_delete", map[string]any{"ids": []int64{1, 2, 3}}, "/transactions", "DELETE"},

		{"lm_transactions_group", map[string]any{"body": map[string]any{"date": "2024-01-01", "ids": []int64{1, 2}, "payee": "Group"}}, "/transactions/group", "POST"},
		{"lm_transactions_ungroup", map[string]any{"id": 12345}, "/transactions/group/12345", "DELETE"},

		{"lm_transactions_split", map[string]any{"id": 100, "body": map[string]any{"child_transactions": []map[string]any{{"amount": "5.00", "date": "2024-01-01", "payee": "X"}}}}, "/transactions/split/100", "POST"},
		{"lm_transactions_unsplit", map[string]any{"id": 100}, "/transactions/split/100", "DELETE"},

		{"lm_transactions_attachment_upload", map[string]any{"id": 100, "file_name": "r.png", "content_type": "image/png", "content_b64": "UE5H"}, "/transactions/100/attachments", "POST"},
		{"lm_transactions_attachment_url", map[string]any{"id": 12345}, "/transactions/attachments/12345", "GET"},
		{"lm_transactions_attachment_delete", map[string]any{"id": 12345}, "/transactions/attachments/12345", "DELETE"},
	}
	// Multiple cases share the same tool name to exercise different argument
	// branches; subtest names include the index to keep them unique.
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%s_%d", tc.name, i), func(t *testing.T) {
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil {
				t.Fatalf("CallTool(%s): %v", tc.name, err)
			}
			if res.IsError {
				if len(res.Content) > 0 {
					if tx, ok := res.Content[0].(*mcp.TextContent); ok {
						t.Fatalf("tool returned IsError: %s", tx.Text)
					}
				}
				t.Fatalf("tool returned IsError")
			}
			if got := tb.LastPath(); got != tc.wantPath {
				t.Errorf("backend path = %q, want %q", got, tc.wantPath)
			}
			if got := tb.LastMethod(); got != tc.wantMethod {
				t.Errorf("backend method = %q, want %q", got, tc.wantMethod)
			}
		})
	}
}
