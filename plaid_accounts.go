package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// PlaidAccountsService exposes the /plaid_accounts resource.
type PlaidAccountsService struct {
	client *Client
}

// PlaidAccountsListResponse is the response for List.
type PlaidAccountsListResponse struct {
	PlaidAccounts []PlaidAccount `json:"plaid_accounts"`
}

// List returns all plaid accounts.
func (s *PlaidAccountsService) List(ctx context.Context) (*PlaidAccountsListResponse, error) {
	var out PlaidAccountsListResponse
	if err := s.client.do(ctx, "GET", "/plaid_accounts", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single plaid account by id.
func (s *PlaidAccountsService) Get(ctx context.Context, id int32) (*PlaidAccount, error) {
	var out PlaidAccount
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/plaid_accounts/%d", id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchParams configures a Fetch call against /plaid_accounts/fetch.
type FetchParams struct {
	StartDate *time.Time
	EndDate   *time.Time
	// AccountID is optional; if zero, all eligible accounts are fetched.
	AccountID int32
}

// Fetch triggers a refetch of plaid-synced transactions.
func (s *PlaidAccountsService) Fetch(ctx context.Context, p *FetchParams) error {
	q := url.Values{}
	if p != nil {
		if p.StartDate != nil {
			q.Set("start_date", p.StartDate.Format("2006-01-02"))
		}
		if p.EndDate != nil {
			q.Set("end_date", p.EndDate.Format("2006-01-02"))
		}
		if p.AccountID != 0 {
			q.Set("id", strconv.FormatInt(int64(p.AccountID), 10))
		}
	}
	return s.client.do(ctx, "POST", "/plaid_accounts/fetch", q, nil, nil)
}
