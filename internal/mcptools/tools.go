// Package mcptools registers Lunch Money MCP tools on an
// [mcp.Server] backed by a single [*lunchmoney.Client].
package mcptools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

// Register installs read tools for every resource plus a curated set of
// transaction mutations onto srv. The tools call into c on every request.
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
}

// ---- transactions ------------------------------------------------------

type listTransactionsArgs struct {
	StartDate            string `json:"start_date,omitempty"`
	EndDate              string `json:"end_date,omitempty"`
	ManualAccountID      *int32 `json:"manual_account_id,omitempty"`
	PlaidAccountID       *int32 `json:"plaid_account_id,omitempty"`
	CategoryID           *int32 `json:"category_id,omitempty"`
	TagID                *int32 `json:"tag_id,omitempty"`
	Status               string `json:"status,omitempty"`
	IncludeChildren      *bool  `json:"include_children,omitempty"`
	IncludeGroupChildren *bool  `json:"include_group_children,omitempty"`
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
		p := &lunchmoney.ListTransactionsParams{
			StartDate:            start,
			EndDate:              end,
			ManualAccountID:      args.ManualAccountID,
			PlaidAccountID:       args.PlaidAccountID,
			CategoryID:           args.CategoryID,
			TagID:                args.TagID,
			IncludeChildren:      args.IncludeChildren,
			IncludeGroupChildren: args.IncludeGroupChildren,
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
		Description: "Insert a single transaction. For bulk inserts use the API directly.",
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
}
