package lunchmoney_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const manualAccountFixture = `{"id":119807,"name":"Brokerage","institution_name":"Fidelity","display_name":null,"type":"investment","subtype":"brokerage","balance":"100.0000","currency":"usd","to_base":100,"balance_as_of":"2025-06-25T17:00:04.000Z","status":"active","closed_on":null,"external_id":null,"exclude_from_transactions":false,"created_by_name":"User 1","created_at":"2025-06-25T17:00:04.414Z","updated_at":"2025-06-26T19:03:38.312Z"}`

func TestManualAccountsService_List(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"manual_accounts":[` + manualAccountFixture + `]}`))
	})
	resp, err := c.ManualAccounts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertReq(t, r, "GET", "/manual_accounts", "")
	if len(resp.ManualAccounts) != 1 || resp.ManualAccounts[0].Id != 119807 {
		t.Fatalf("unexpected: %+v", resp)
	}
}

func TestManualAccountsService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(manualAccountFixture))
	})
	acct, err := c.ManualAccounts.Get(context.Background(), 119807)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/manual_accounts/119807", "")
	if acct.Id != 119807 {
		t.Errorf("Id = %d", acct.Id)
	}
}

func TestManualAccountsService_Create(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(manualAccountFixture))
	})
	if _, err := c.ManualAccounts.Create(context.Background(), lunchmoney.CreateManualAccountParams{
		Name:            "Brokerage",
		Type:            "investment",
		InstitutionName: ptr("Fidelity"),
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertReq(t, r, "POST", "/manual_accounts", "")
	if len(r.body) == 0 {
		t.Error("expected body bytes")
	}
}

func TestManualAccountsService_Update(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(manualAccountFixture))
	})
	rename := "Renamed"
	if _, err := c.ManualAccounts.Update(context.Background(), 119807, lunchmoney.UpdateManualAccountParams{Name: &rename}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertReq(t, r, "PUT", "/manual_accounts/119807", "")
}

func TestManualAccountsService_Delete(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		p     *lunchmoney.DeleteManualAccountParams
		wantQ string
	}{
		{"nil", nil, ""},
		{"items", &lunchmoney.DeleteManualAccountParams{DeleteItems: true}, "delete_items=true"},
		{"both", &lunchmoney.DeleteManualAccountParams{DeleteItems: true, DeleteBalanceHistory: true}, "delete_balance_history=true&delete_items=true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
			if err := c.ManualAccounts.Delete(context.Background(), 9, tc.p); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			assertReq(t, r, "DELETE", "/manual_accounts/9", tc.wantQ)
		})
	}
}

func TestManualAccountsCreate_BodyShape(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(manualAccountFixture))
	})
	if _, err := c.ManualAccounts.Create(context.Background(), lunchmoney.CreateManualAccountParams{
		Name: "Cash",
		Type: "cash",
	}); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("decode body: %v (%s)", err, r.body)
	}
	if body["name"] != "Cash" {
		t.Errorf("body name = %v, want Cash (full body: %v)", body["name"], body)
	}
}
