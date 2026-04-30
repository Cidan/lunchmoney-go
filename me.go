package lunchmoney

import "context"

// MeService exposes the /me endpoint.
type MeService struct {
	client *Client
}

// Get returns the user associated with the request's bearer token.
func (s *MeService) Get(ctx context.Context) (*User, error) {
	var out User
	if err := s.client.do(ctx, "GET", "/me", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
