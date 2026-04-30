package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ManualAccountsService exposes the /manual_accounts resource.
type ManualAccountsService struct {
	client *Client
}

// ManualAccountsListResponse is the response for List.
type ManualAccountsListResponse struct {
	ManualAccounts []ManualAccount `json:"manual_accounts"`
}

// List returns all manual accounts.
func (s *ManualAccountsService) List(ctx context.Context) (*ManualAccountsListResponse, error) {
	var out ManualAccountsListResponse
	if err := s.client.do(ctx, "GET", "/manual_accounts", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single manual account by id.
func (s *ManualAccountsService) Get(ctx context.Context, id int32) (*ManualAccount, error) {
	var out ManualAccount
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/manual_accounts/%d", id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new manual account.
func (s *ManualAccountsService) Create(ctx context.Context, body CreateManualAccountParams) (*ManualAccount, error) {
	var out ManualAccount
	if err := s.client.do(ctx, "POST", "/manual_accounts", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates an existing manual account.
func (s *ManualAccountsService) Update(ctx context.Context, id int32, body UpdateManualAccountParams) (*ManualAccount, error) {
	var out ManualAccount
	if err := s.client.do(ctx, "PUT", fmt.Sprintf("/manual_accounts/%d", id), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteManualAccountParams configures a Delete call.
type DeleteManualAccountParams struct {
	DeleteItems          bool
	DeleteBalanceHistory bool
}

// Delete deletes a manual account.
func (s *ManualAccountsService) Delete(ctx context.Context, id int32, p *DeleteManualAccountParams) error {
	q := url.Values{}
	if p != nil {
		if p.DeleteItems {
			q.Set("delete_items", strconv.FormatBool(p.DeleteItems))
		}
		if p.DeleteBalanceHistory {
			q.Set("delete_balance_history", strconv.FormatBool(p.DeleteBalanceHistory))
		}
	}
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/manual_accounts/%d", id), q, nil, nil)
}
