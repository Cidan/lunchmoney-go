package lunchmoney

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"time"
)

// TransactionsService exposes the /transactions resource and its
// nested sub-resources (group, split, attachments).
type TransactionsService struct {
	client *Client
}

// ListTransactionsParams configures a List call.
//
// All fields are optional. Date filters accept any time.Time value; the
// time component is dropped when only a date is meaningful.
type ListTransactionsParams struct {
	StartDate            *time.Time
	EndDate              *time.Time
	CreatedSince         *time.Time
	UpdatedSince         *time.Time
	ManualAccountID      *int32
	PlaidAccountID       *int32
	RecurringID          *int32
	CategoryID           *int32
	TagID                *int32
	Status               *TransactionStatus
	IncludeGroupChildren *bool
	IncludeChildren      *bool
	IncludeFiles         *bool
	IncludeMetadata      *bool
	IncludeSplitParents  *bool
	IsPending            *bool
	IncludePending       *bool
	IsGroupParent        *bool
	Limit                *int32
	Offset               *int32
}

// TransactionsListResponse is the response for List.
type TransactionsListResponse struct {
	Transactions []Transaction `json:"transactions"`
	HasMore      bool          `json:"has_more"`
	Error        string        `json:"error,omitempty"`
}

// List returns the matching transactions.
func (s *TransactionsService) List(ctx context.Context, p *ListTransactionsParams) (*TransactionsListResponse, error) {
	q := buildTransactionListQuery(p)
	var out TransactionsListResponse
	if err := s.client.do(ctx, "GET", "/transactions", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func buildTransactionListQuery(p *ListTransactionsParams) url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	if p.StartDate != nil {
		q.Set("start_date", p.StartDate.Format("2006-01-02"))
	}
	if p.EndDate != nil {
		q.Set("end_date", p.EndDate.Format("2006-01-02"))
	}
	if p.CreatedSince != nil {
		q.Set("created_since", p.CreatedSince.UTC().Format(time.RFC3339))
	}
	if p.UpdatedSince != nil {
		q.Set("updated_since", p.UpdatedSince.UTC().Format(time.RFC3339))
	}
	if p.ManualAccountID != nil {
		q.Set("manual_account_id", strconv.FormatInt(int64(*p.ManualAccountID), 10))
	}
	if p.PlaidAccountID != nil {
		q.Set("plaid_account_id", strconv.FormatInt(int64(*p.PlaidAccountID), 10))
	}
	if p.RecurringID != nil {
		q.Set("recurring_id", strconv.FormatInt(int64(*p.RecurringID), 10))
	}
	if p.CategoryID != nil {
		q.Set("category_id", strconv.FormatInt(int64(*p.CategoryID), 10))
	}
	if p.TagID != nil {
		q.Set("tag_id", strconv.FormatInt(int64(*p.TagID), 10))
	}
	if p.Status != nil {
		q.Set("status", string(*p.Status))
	}
	if p.IncludeGroupChildren != nil {
		q.Set("include_group_children", strconv.FormatBool(*p.IncludeGroupChildren))
	}
	if p.IncludeChildren != nil {
		q.Set("include_children", strconv.FormatBool(*p.IncludeChildren))
	}
	if p.IncludeFiles != nil {
		q.Set("include_files", strconv.FormatBool(*p.IncludeFiles))
	}
	if p.IncludeMetadata != nil {
		q.Set("include_metadata", strconv.FormatBool(*p.IncludeMetadata))
	}
	if p.IncludeSplitParents != nil {
		q.Set("include_split_parents", strconv.FormatBool(*p.IncludeSplitParents))
	}
	if p.IsPending != nil {
		q.Set("is_pending", strconv.FormatBool(*p.IsPending))
	}
	if p.IncludePending != nil {
		q.Set("include_pending", strconv.FormatBool(*p.IncludePending))
	}
	if p.IsGroupParent != nil {
		q.Set("is_group_parent", strconv.FormatBool(*p.IsGroupParent))
	}
	if p.Limit != nil {
		q.Set("limit", strconv.FormatInt(int64(*p.Limit), 10))
	}
	if p.Offset != nil {
		q.Set("offset", strconv.FormatInt(int64(*p.Offset), 10))
	}
	return q
}

// GetTransactionParams configures a Get call.
type GetTransactionParams struct {
	IncludeChildren     *bool
	IncludeFiles        *bool
	IncludeMetadata     *bool
	IncludeSplitParents *bool
}

// Get returns a single transaction by id.
func (s *TransactionsService) Get(ctx context.Context, id int64, p *GetTransactionParams) (*Transaction, error) {
	q := url.Values{}
	if p != nil {
		if p.IncludeChildren != nil {
			q.Set("include_children", strconv.FormatBool(*p.IncludeChildren))
		}
		if p.IncludeFiles != nil {
			q.Set("include_files", strconv.FormatBool(*p.IncludeFiles))
		}
		if p.IncludeMetadata != nil {
			q.Set("include_metadata", strconv.FormatBool(*p.IncludeMetadata))
		}
		if p.IncludeSplitParents != nil {
			q.Set("include_split_parents", strconv.FormatBool(*p.IncludeSplitParents))
		}
	}
	var out Transaction
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/transactions/%d", id), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTransactionsParams is the body for the bulk insert endpoint.
type CreateTransactionsParams struct {
	Transactions      []InsertTransaction `json:"transactions"`
	ApplyRules        *bool               `json:"apply_rules,omitempty"`
	SkipDuplicates    *bool               `json:"skip_duplicates,omitempty"`
	SkipBalanceUpdate *bool               `json:"skip_balance_update,omitempty"`
}

// CreateTransactionsResponse is the response for Create.
type CreateTransactionsResponse struct {
	Transactions      []Transaction      `json:"transactions"`
	SkippedDuplicates []SkippedDuplicate `json:"skipped_duplicates"`
}

// Create inserts one or more transactions.
func (s *TransactionsService) Create(ctx context.Context, body CreateTransactionsParams) (*CreateTransactionsResponse, error) {
	var out CreateTransactionsResponse
	if err := s.client.do(ctx, "POST", "/transactions", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTransaction updates a single transaction by id.
func (s *TransactionsService) UpdateTransaction(ctx context.Context, id int64, body UpdateTransactionBody) (*Transaction, error) {
	var out Transaction
	if err := s.client.do(ctx, "PUT", fmt.Sprintf("/transactions/%d", id), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkUpdate updates multiple transactions in a single call.
func (s *TransactionsService) BulkUpdate(ctx context.Context, body BulkUpdateTransactionsBody) error {
	return s.client.do(ctx, "PUT", "/transactions", nil, body, nil)
}

// BulkDelete deletes a list of transactions by id.
type BulkDeleteParams struct {
	TransactionIDs []int64 `json:"transaction_ids"`
}

// BulkDelete deletes the given transactions.
func (s *TransactionsService) BulkDelete(ctx context.Context, ids []int64) error {
	body := BulkDeleteParams{TransactionIDs: ids}
	return s.client.do(ctx, "DELETE", "/transactions", nil, body, nil)
}

// Delete deletes a single transaction by id.
func (s *TransactionsService) Delete(ctx context.Context, id int64) error {
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/transactions/%d", id), nil, nil, nil)
}

// Group creates a transaction group from the supplied body.
func (s *TransactionsService) Group(ctx context.Context, body GroupTransactionsBody) (*Transaction, error) {
	var out Transaction
	if err := s.client.do(ctx, "POST", "/transactions/group", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Ungroup removes a previously created transaction group.
func (s *TransactionsService) Ungroup(ctx context.Context, groupID int64) error {
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/transactions/group/%d", groupID), nil, nil, nil)
}

// Split splits the supplied transaction into multiple parts.
func (s *TransactionsService) Split(ctx context.Context, parentID int64, body SplitTransactionBody) error {
	return s.client.do(ctx, "POST", fmt.Sprintf("/transactions/split/%d", parentID), nil, body, nil)
}

// Unsplit reverses a previous split.
func (s *TransactionsService) Unsplit(ctx context.Context, parentID int64) error {
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/transactions/split/%d", parentID), nil, nil, nil)
}

// AttachFile uploads a file as an attachment to the supplied transaction.
func (s *TransactionsService) AttachFile(ctx context.Context, transactionID int64, fileName string, contentType string, r io.Reader) (*TransactionAttachment, error) {
	var out TransactionAttachment
	files := []multipartFile{{
		FieldName:   "file",
		FileName:    fileName,
		ContentType: contentType,
		Reader:      r,
	}}
	if err := s.client.doMultipart(ctx, "POST", fmt.Sprintf("/transactions/%d/attachments", transactionID), nil, files, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AttachmentURLResponse is the response for AttachmentURL.
type AttachmentURLResponse struct {
	URL string `json:"url"`
}

// AttachmentURL returns a presigned download URL for an attachment.
func (s *TransactionsService) AttachmentURL(ctx context.Context, fileID int64) (*AttachmentURLResponse, error) {
	var out AttachmentURLResponse
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/transactions/attachments/%d", fileID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteAttachment deletes an attachment.
func (s *TransactionsService) DeleteAttachment(ctx context.Context, fileID int64) error {
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/transactions/attachments/%d", fileID), nil, nil, nil)
}
