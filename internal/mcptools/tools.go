// Package mcptools registers Lunch Money MCP tools on an
// [mcp.Server] backed by a single [*lunchmoney.Client].
package mcptools

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

// Instructions provides guidance for AI agents using this MCP server for Lunch Money.
const Instructions = "Never rely on internal knowledge for transaction handling or schema assumptions; always pull data and perform operations directly through this Lunch Money MCP server. When a user wants to split a transaction, they never mean creating a new transaction, and they always mean calling the split transaction tool (lm_transactions_split) on the target parent transaction."

// Register installs an MCP tool for every Lunch Money v2 endpoint
// described in docs/lunchmoney.json onto srv. The tools call into c on
// every request.
func Register(srv *mcp.Server, c *lunchmoney.Client) {
	registerMe(srv, c)
	registerSummary(srv, c)
	registerCategories(srv, c)
	registerManualAccounts(srv, c)
	registerPlaidAccounts(srv, c)
	registerTags(srv, c)
	registerRecurring(srv, c)
	registerBudgets(srv, c)
	registerTransactions(srv, c)
}

// ---- generic helpers ----------------------------------------------------

func textResult(payload any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal result: %w", err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, payload, nil
}

func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, fmt.Errorf("invalid date %q (expected YYYY-MM-DD): %w", s, err)
	}
	return &t, nil
}

func parseDateTime(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("invalid datetime %q (expected RFC3339): %w", s, err)
	}
	return &t, nil
}

// ---- me ----------------------------------------------------------------

type emptyArgs struct{}

func registerMe(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_me_get",
		Description: "Get the user associated with the current Lunch Money token.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		u, err := c.Me.Get(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(u)
	})
}

// ---- summary -----------------------------------------------------------

type summaryArgs struct {
	StartDate                 string `json:"start_date" jsonschema:"start of the period in YYYY-MM-DD"`
	EndDate                   string `json:"end_date" jsonschema:"end of the period in YYYY-MM-DD"`
	IncludeExcludeFromBudgets bool   `json:"include_exclude_from_budgets,omitempty"`
	IncludeOccurrences        bool   `json:"include_occurrences,omitempty"`
	IncludePastBudgetDates    bool   `json:"include_past_budget_dates,omitempty"`
	IncludeTotals             bool   `json:"include_totals,omitempty"`
	IncludeRolloverPool       bool   `json:"include_rollover_pool,omitempty"`
}

func registerSummary(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_summary_get",
		Description: "Get a budget summary for the supplied date range.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args summaryArgs) (*mcp.CallToolResult, any, error) {
		start, err := time.Parse("2006-01-02", args.StartDate)
		if err != nil {
			return nil, nil, fmt.Errorf("start_date: %w", err)
		}
		end, err := time.Parse("2006-01-02", args.EndDate)
		if err != nil {
			return nil, nil, fmt.Errorf("end_date: %w", err)
		}
		s, err := c.Summary.Get(ctx, lunchmoney.SummaryParams{
			StartDate:                 start,
			EndDate:                   end,
			IncludeExcludeFromBudgets: args.IncludeExcludeFromBudgets,
			IncludeOccurrences:        args.IncludeOccurrences,
			IncludePastBudgetDates:    args.IncludePastBudgetDates,
			IncludeTotals:             args.IncludeTotals,
			IncludeRolloverPool:       args.IncludeRolloverPool,
		})
		if err != nil {
			return nil, nil, err
		}
		return textResult(s)
	})
}

// ---- categories --------------------------------------------------------

type listCategoriesArgs struct {
	Format  string `json:"format,omitempty" jsonschema:"nested or flattened"`
	IsGroup *bool  `json:"is_group,omitempty"`
}

type idArgs struct {
	ID int32 `json:"id" jsonschema:"resource id"`
}

type idArgs64 struct {
	ID int64 `json:"id"`
}

// bodyArgs is the args type for write tools that accept a free-form JSON body
// matching a request object from the spec.
type bodyArgs struct {
	Body map[string]any `json:"body" jsonschema:"JSON object matching the spec request body"`
}

// idBodyArgs32 pairs an int32 path id with a free-form JSON body.
type idBodyArgs32 struct {
	ID   int32          `json:"id"`
	Body map[string]any `json:"body" jsonschema:"JSON object matching the spec request body"`
}

// idBodyArgs64 pairs an int64 path id with a free-form JSON body.
type idBodyArgs64 struct {
	ID   int64          `json:"id"`
	Body map[string]any `json:"body" jsonschema:"JSON object matching the spec request body"`
}

// forceDeleteArgs targets DELETE endpoints that accept ?force=true.
type forceDeleteArgs struct {
	ID    int32 `json:"id"`
	Force bool  `json:"force,omitempty"`
}

// manualAccountDeleteArgs targets DELETE /manual_accounts/{id}.
type manualAccountDeleteArgs struct {
	ID                   int32 `json:"id"`
	DeleteItems          bool  `json:"delete_items,omitempty"`
	DeleteBalanceHistory bool  `json:"delete_balance_history,omitempty"`
}

// plaidFetchArgs targets POST /plaid_accounts/fetch.
type plaidFetchArgs struct {
	StartDate string `json:"start_date,omitempty" jsonschema:"YYYY-MM-DD"`
	EndDate   string `json:"end_date,omitempty" jsonschema:"YYYY-MM-DD"`
	AccountID int32  `json:"id,omitempty" jsonschema:"optional plaid account id; omit to fetch all eligible"`
}

// budgetsDeleteArgs targets DELETE /budgets.
type budgetsDeleteArgs struct {
	CategoryID int32  `json:"category_id"`
	StartDate  string `json:"start_date" jsonschema:"YYYY-MM-DD"`
}

// bulkDeleteArgs targets DELETE /transactions.
type bulkDeleteArgs struct {
	IDs []int64 `json:"ids" jsonschema:"transaction ids to delete"`
}

// attachmentUploadArgs targets POST /transactions/{id}/attachments.
type attachmentUploadArgs struct {
	ID          int64  `json:"id" jsonschema:"transaction id"`
	FileName    string `json:"file_name" jsonschema:"file name including extension"`
	ContentType string `json:"content_type" jsonschema:"MIME content type, e.g. image/png"`
	ContentB64  string `json:"content_b64" jsonschema:"file content as a base64-encoded string"`
}

func registerCategories(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_categories_list",
		Description: "List all categories.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args listCategoriesArgs) (*mcp.CallToolResult, any, error) {
		p := &lunchmoney.ListCategoriesParams{}
		if args.Format != "" {
			f := lunchmoney.CategoriesFormatNested
			if args.Format == "flattened" {
				f = lunchmoney.CategoriesFormatFlattened
			}
			p.Format = &f
		}
		p.IsGroup = args.IsGroup
		out, err := c.Categories.List(ctx, p)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_categories_get",
		Description: "Get a single category by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.Categories.Get(ctx, args.ID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_categories_create",
		Description: "Create a new category. body matches CreateCategoryRequestObject in the spec (name required).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Category
		if err := c.RawJSON(ctx, "POST", "/categories", args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_categories_update",
		Description: "Update an existing category by id. body matches UpdateCategoryRequestObject.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idBodyArgs32) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Category
		if err := c.RawJSON(ctx, "PUT", fmt.Sprintf("/categories/%d", args.ID), args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_categories_delete",
		Description: "Delete a category by id. force=true forces deletion when dependents exist.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args forceDeleteArgs) (*mcp.CallToolResult, any, error) {
		if err := c.Categories.Delete(ctx, args.ID, &lunchmoney.DeleteCategoryParams{Force: args.Force}); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.ID})
	})
}

// ---- manual accounts ---------------------------------------------------

func registerManualAccounts(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_manual_accounts_list",
		Description: "List all manual accounts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.ManualAccounts.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_manual_accounts_get",
		Description: "Get a single manual account by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.ManualAccounts.Get(ctx, args.ID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_manual_accounts_create",
		Description: "Create a new manual account. body matches CreateManualAccountRequestObject (name, type, balance required). Routed via RawJSON because the typed Balance field is oneOf-encoded.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.ManualAccount
		if err := c.RawJSON(ctx, "POST", "/manual_accounts", args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_manual_accounts_update",
		Description: "Update an existing manual account by id. body matches UpdateManualAccountRequestObject. Routed via RawJSON for parity with the create path.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idBodyArgs32) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.ManualAccount
		if err := c.RawJSON(ctx, "PUT", fmt.Sprintf("/manual_accounts/%d", args.ID), args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_manual_accounts_delete",
		Description: "Delete a manual account by id. delete_items removes associated transactions; delete_balance_history removes the balance history.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args manualAccountDeleteArgs) (*mcp.CallToolResult, any, error) {
		p := &lunchmoney.DeleteManualAccountParams{
			DeleteItems:          args.DeleteItems,
			DeleteBalanceHistory: args.DeleteBalanceHistory,
		}
		if err := c.ManualAccounts.Delete(ctx, args.ID, p); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.ID})
	})
}

// ---- plaid accounts ----------------------------------------------------

func registerPlaidAccounts(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_plaid_accounts_list",
		Description: "List all plaid-linked accounts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.PlaidAccounts.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_plaid_accounts_get",
		Description: "Get a single plaid account by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.PlaidAccounts.Get(ctx, args.ID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_plaid_accounts_fetch",
		Description: "Trigger a refetch of plaid-synced transactions. Optional date window and account id; omit id to fetch all eligible accounts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args plaidFetchArgs) (*mcp.CallToolResult, any, error) {
		p := &lunchmoney.FetchParams{AccountID: args.AccountID}
		start, err := parseDate(args.StartDate)
		if err != nil {
			return nil, nil, err
		}
		end, err := parseDate(args.EndDate)
		if err != nil {
			return nil, nil, err
		}
		p.StartDate = start
		p.EndDate = end
		if err := c.PlaidAccounts.Fetch(ctx, p); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"fetched": true})
	})
}

// ---- tags --------------------------------------------------------------

func registerTags(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_tags_list",
		Description: "List all tags.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.Tags.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_tags_get",
		Description: "Get a single tag by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.Tags.Get(ctx, args.ID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_tags_create",
		Description: "Create a new tag. body matches CreateTagRequestObject (name required).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Tag
		if err := c.RawJSON(ctx, "POST", "/tags", args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_tags_update",
		Description: "Update an existing tag by id. body matches UpdateTagRequestObject.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idBodyArgs32) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Tag
		if err := c.RawJSON(ctx, "PUT", fmt.Sprintf("/tags/%d", args.ID), args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_tags_delete",
		Description: "Delete a tag by id. force=true forces deletion when dependents exist.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args forceDeleteArgs) (*mcp.CallToolResult, any, error) {
		if err := c.Tags.Delete(ctx, args.ID, &lunchmoney.DeleteTagParams{Force: args.Force}); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.ID})
	})
}

// ---- recurring ---------------------------------------------------------

type listRecurringArgs struct {
	StartDate        string `json:"start_date,omitempty" jsonschema:"YYYY-MM-DD"`
	EndDate          string `json:"end_date,omitempty" jsonschema:"YYYY-MM-DD"`
	IncludeSuggested *bool  `json:"include_suggested,omitempty"`
}

func registerRecurring(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_recurring_list",
		Description: "List recurring items.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args listRecurringArgs) (*mcp.CallToolResult, any, error) {
		start, err := parseDate(args.StartDate)
		if err != nil {
			return nil, nil, err
		}
		end, err := parseDate(args.EndDate)
		if err != nil {
			return nil, nil, err
		}
		out, err := c.RecurringItems.List(ctx, &lunchmoney.ListRecurringParams{
			StartDate:        start,
			EndDate:          end,
			IncludeSuggested: args.IncludeSuggested,
		})
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_recurring_get",
		Description: "Get a single recurring item by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.RecurringItems.Get(ctx, args.ID, nil)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})
}

// ---- budgets -----------------------------------------------------------

func registerBudgets(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_budgets_settings_get",
		Description: "Get the user's budget settings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.Budgets.Settings(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_budgets_upsert",
		Description: "Create or update a budget for a category and period. body matches UpsertBudgetRequestObject (start_date, category_id, amount, currency). Routed via RawJSON because amount is oneOf-encoded.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Budget
		if err := c.RawJSON(ctx, "PUT", "/budgets", args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_budgets_delete",
		Description: "Delete a budget for a category and period. Both category_id and start_date (YYYY-MM-DD) are required.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args budgetsDeleteArgs) (*mcp.CallToolResult, any, error) {
		start, err := time.Parse("2006-01-02", args.StartDate)
		if err != nil {
			return nil, nil, fmt.Errorf("start_date: %w", err)
		}
		if err := c.Budgets.Delete(ctx, lunchmoney.DeleteBudgetParams{CategoryID: args.CategoryID, StartDate: start}); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": map[string]any{"category_id": args.CategoryID, "start_date": args.StartDate}})
	})
}

// ---- transactions ------------------------------------------------------

type listTransactionsArgs struct {
	StartDate            string `json:"start_date,omitempty"`
	EndDate              string `json:"end_date,omitempty"`
	CreatedSince         string `json:"created_since,omitempty" jsonschema:"filter by creation date/time (RFC3339 format)"`
	UpdatedSince         string `json:"updated_since,omitempty" jsonschema:"filter by last update date/time (RFC3339 format)"`
	ManualAccountID      *int32 `json:"manual_account_id,omitempty"`
	PlaidAccountID       *int32 `json:"plaid_account_id,omitempty"`
	RecurringID          *int32 `json:"recurring_id,omitempty"`
	CategoryID           *int32 `json:"category_id,omitempty"`
	TagID                *int32 `json:"tag_id,omitempty"`
	Status               string `json:"status,omitempty"`
	IncludeChildren      *bool  `json:"include_children,omitempty"`
	IncludeGroupChildren *bool  `json:"include_group_children,omitempty"`
	IncludeFiles         *bool  `json:"include_files,omitempty"`
	IncludeMetadata      *bool  `json:"include_metadata,omitempty"`
	IncludeSplitParents  *bool  `json:"include_split_parents,omitempty"`
	IsPending            *bool  `json:"is_pending,omitempty"`
	IncludePending       *bool  `json:"include_pending,omitempty"`
	IsGroupParent        *bool  `json:"is_group_parent,omitempty"`
	Limit                *int32 `json:"limit,omitempty"`
	Offset               *int32 `json:"offset,omitempty"`
}

type createTransactionArgs struct {
	Date            string  `json:"date" jsonschema:"YYYY-MM-DD"`
	Payee           string  `json:"payee"`
	Amount          string  `json:"amount" jsonschema:"amount as a string with up to 4 decimals"`
	Currency        string  `json:"currency,omitempty" jsonschema:"three-letter ISO 4217 lowercase"`
	CategoryID      *int32  `json:"category_id,omitempty"`
	ManualAccountID *int32  `json:"manual_account_id,omitempty"`
	Notes           *string `json:"notes,omitempty"`
}

type updateTransactionArgs struct {
	ID    int64          `json:"id"`
	Patch map[string]any `json:"patch" jsonschema:"JSON object matching UpdateTransactionObject"`
}

func registerTransactions(srv *mcp.Server, c *lunchmoney.Client) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_list",
		Description: "List transactions matching the supplied filters.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args listTransactionsArgs) (*mcp.CallToolResult, any, error) {
		start, err := parseDate(args.StartDate)
		if err != nil {
			return nil, nil, err
		}
		end, err := parseDate(args.EndDate)
		if err != nil {
			return nil, nil, err
		}
		createdSince, err := parseDateTime(args.CreatedSince)
		if err != nil {
			return nil, nil, err
		}
		updatedSince, err := parseDateTime(args.UpdatedSince)
		if err != nil {
			return nil, nil, err
		}
		p := &lunchmoney.ListTransactionsParams{
			StartDate:            start,
			EndDate:              end,
			CreatedSince:         createdSince,
			UpdatedSince:         updatedSince,
			ManualAccountID:      args.ManualAccountID,
			PlaidAccountID:       args.PlaidAccountID,
			RecurringID:          args.RecurringID,
			CategoryID:           args.CategoryID,
			TagID:                args.TagID,
			IncludeChildren:      args.IncludeChildren,
			IncludeGroupChildren: args.IncludeGroupChildren,
			IncludeFiles:         args.IncludeFiles,
			IncludeMetadata:      args.IncludeMetadata,
			IncludeSplitParents:  args.IncludeSplitParents,
			IsPending:            args.IsPending,
			IncludePending:       args.IncludePending,
			IsGroupParent:        args.IsGroupParent,
			Limit:                args.Limit,
			Offset:               args.Offset,
		}
		if args.Status != "" {
			s := lunchmoney.TransactionStatus(args.Status)
			p.Status = &s
		}
		out, err := c.Transactions.List(ctx, p)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_get",
		Description: "Get a single transaction by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		out, err := c.Transactions.Get(ctx, args.ID, nil)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_create",
		Description: "Insert a single transaction. For bulk inserts use the API directly. Do not use this tool when a user wants to split a transaction; splitting a transaction must always use lm_transactions_split on an existing parent transaction.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args createTransactionArgs) (*mcp.CallToolResult, any, error) {
		// Build the request body as a generic map. The generated
		// InsertTransactionObject has a oneOf-encoded Amount field that
		// is not directly constructible from MCP arguments, so we route
		// through Client.RawJSON.
		body := map[string]any{
			"date":   args.Date,
			"payee":  args.Payee,
			"amount": args.Amount,
		}
		if args.Currency != "" {
			body["currency"] = args.Currency
		}
		if args.CategoryID != nil {
			body["category_id"] = *args.CategoryID
		}
		if args.ManualAccountID != nil {
			body["manual_account_id"] = *args.ManualAccountID
		}
		if args.Notes != nil {
			body["notes"] = *args.Notes
		}
		req := struct {
			Transactions []map[string]any `json:"transactions"`
		}{Transactions: []map[string]any{body}}
		var resp lunchmoney.CreateTransactionsResponse
		if err := c.RawJSON(ctx, "POST", "/transactions", req, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_update",
		Description: "Update a single transaction by id. The patch is a JSON object matching UpdateTransactionObject.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args updateTransactionArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Transaction
		if err := c.RawJSON(ctx, "PUT", fmt.Sprintf("/transactions/%d", args.ID), args.Patch, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_delete",
		Description: "Delete a single transaction by id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		if err := c.Transactions.Delete(ctx, args.ID); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.ID})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_bulk_update",
		Description: "Bulk-update transactions in a single request. body matches UpdateTransactionsJSONBody (an object with a `transactions` array). Routed via RawJSON because nested amount fields are oneOf-encoded.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		if err := c.RawJSON(ctx, "PUT", "/transactions", args.Body, nil); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"updated": true})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_bulk_delete",
		Description: "Bulk-delete transactions by id. ids is a list of transaction ids.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bulkDeleteArgs) (*mcp.CallToolResult, any, error) {
		if err := c.Transactions.BulkDelete(ctx, args.IDs); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.IDs})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_group",
		Description: "Group existing transactions into a new grouped transaction. body matches GroupTransactionsJSONBody (date, ids, payee required).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args bodyArgs) (*mcp.CallToolResult, any, error) {
		var resp lunchmoney.Transaction
		if err := c.RawJSON(ctx, "POST", "/transactions/group", args.Body, &resp); err != nil {
			return nil, nil, err
		}
		return textResult(resp)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_ungroup",
		Description: "Ungroup a previously created transaction group by group transaction id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		if err := c.Transactions.Ungroup(ctx, args.ID); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"ungrouped": args.ID})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_split",
		Description: "Split a transaction into child transactions. id is the parent transaction id; body matches SplitTransactionJSONBody (child_transactions array). Routed via RawJSON because child amount fields are oneOf-encoded. When a user wants to split a transaction, they never mean creating a new transaction; always use lm_transactions_split on an existing parent transaction.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idBodyArgs64) (*mcp.CallToolResult, any, error) {
		if err := c.RawJSON(ctx, "POST", fmt.Sprintf("/transactions/split/%d", args.ID), args.Body, nil); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"split": args.ID})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_unsplit",
		Description: "Reverse a previous split. id is the parent transaction id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		if err := c.Transactions.Unsplit(ctx, args.ID); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"unsplit": args.ID})
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_attachment_upload",
		Description: "Upload a file attachment to a transaction. content_b64 is the file contents as a base64 string (max 10MB).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args attachmentUploadArgs) (*mcp.CallToolResult, any, error) {
		raw, err := base64.StdEncoding.DecodeString(args.ContentB64)
		if err != nil {
			return nil, nil, fmt.Errorf("content_b64: %w", err)
		}
		out, err := c.Transactions.AttachFile(ctx, args.ID, args.FileName, args.ContentType, bytes.NewReader(raw))
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_attachment_url",
		Description: "Get a presigned download URL for a transaction attachment by file id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		out, err := c.Transactions.AttachmentURL(ctx, args.ID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(out)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "lm_transactions_attachment_delete",
		Description: "Delete a transaction attachment by file id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args idArgs64) (*mcp.CallToolResult, any, error) {
		if err := c.Transactions.DeleteAttachment(ctx, args.ID); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"deleted": args.ID})
	})
}
