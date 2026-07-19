package lunchmoney_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const transactionFixture = `{"id":1,"date":"2024-01-01","amount":"10.0000","currency":"usd","to_base":10,"recurring_id":null,"payee":"Coffee","original_name":null,"category_id":1,"notes":null,"status":"reviewed","is_pending":false,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","is_split_parent":false,"split_parent_id":null,"is_group_parent":false,"group_parent_id":null,"manual_account_id":null,"plaid_account_id":1,"tag_ids":[],"external_id":null,"source":"manual"}`

func TestTransactionsService_List_AllParams(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"transactions":[],"has_more":false}`))
	})
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	createdSince := time.Date(2024, 6, 15, 12, 30, 0, 0, time.UTC)
	updatedSince := time.Date(2024, 7, 1, 8, 0, 0, 0, time.UTC)
	manualID := int32(1)
	plaidID := int32(2)
	recurringID := int32(3)
	categoryID := int32(4)
	tagID := int32(5)
	limit := int32(50)
	offset := int32(10)
	includeChildren := true
	includeGroupChildren := false
	includeFiles := true
	includeMetadata := false
	includeSplitParents := true
	isPending := true
	includePending := false
	isGroupParent := true
	status := lunchmoney.TransactionStatus("reviewed")

	_, err := c.Transactions.List(context.Background(), &lunchmoney.ListTransactionsParams{
		StartDate: &start, EndDate: &end,
		CreatedSince: &createdSince, UpdatedSince: &updatedSince,
		ManualAccountID: &manualID, PlaidAccountID: &plaidID,
		RecurringID: &recurringID, CategoryID: &categoryID, TagID: &tagID,
		Status:               &status,
		IncludeChildren:      &includeChildren,
		IncludeGroupChildren: &includeGroupChildren,
		IncludeFiles:         &includeFiles,
		IncludeMetadata:      &includeMetadata,
		IncludeSplitParents:  &includeSplitParents,
		IsPending:            &isPending,
		IncludePending:       &includePending,
		IsGroupParent:        &isGroupParent,
		Limit:                &limit,
		Offset:               &offset,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if r.method != "GET" || r.path != "/transactions" {
		t.Fatalf("method/path = %s %s", r.method, r.path)
	}
	want := []string{
		"start_date=2024-01-01", "end_date=2024-12-31",
		"created_since=2024-06-15T12%3A30%3A00Z", "updated_since=2024-07-01T08%3A00%3A00Z",
		"manual_account_id=1", "plaid_account_id=2",
		"recurring_id=3", "category_id=4", "tag_id=5",
		"status=reviewed",
		"include_children=true", "include_group_children=false",
		"include_files=true", "include_metadata=false",
		"include_split_parents=true",
		"is_pending=true", "include_pending=false", "is_group_parent=true",
		"limit=50", "offset=10",
	}
	for _, w := range want {
		if !strings.Contains(r.query, w) {
			t.Errorf("query missing %q (got %q)", w, r.query)
		}
	}
}

func TestTransactionsService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(transactionFixture))
	})
	tr := true
	if _, err := c.Transactions.Get(context.Background(), 1, &lunchmoney.GetTransactionParams{
		IncludeChildren:     &tr,
		IncludeFiles:        &tr,
		IncludeMetadata:     &tr,
		IncludeSplitParents: &tr,
	}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/transactions/1", "include_children=true&include_files=true&include_metadata=true&include_split_parents=true")
}

func TestTransactionsService_Get_NilParams(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(transactionFixture))
	})
	if _, err := c.Transactions.Get(context.Background(), 1, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/transactions/1", "")
}

func TestTransactionsService_Create_BodyAndDecodes(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"transactions":[` + transactionFixture + `],"skipped_duplicates":[]}`))
	})
	apply := true
	resp, err := c.Transactions.Create(context.Background(), lunchmoney.CreateTransactionsParams{
		Transactions: []lunchmoney.InsertTransaction{{}, {}},
		ApplyRules:   &apply,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertReq(t, r, "POST", "/transactions", "")
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if body["apply_rules"] != true {
		t.Errorf("apply_rules = %v", body["apply_rules"])
	}
	txns, ok := body["transactions"].([]any)
	if !ok || len(txns) != 2 {
		t.Errorf("transactions in body = %v", body["transactions"])
	}
	if len(resp.Transactions) != 1 {
		t.Errorf("decoded len = %d", len(resp.Transactions))
	}
}

func TestTransactionsService_UpdateTransaction(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(transactionFixture))
	})
	if _, err := c.Transactions.UpdateTransaction(context.Background(), 7, lunchmoney.UpdateTransactionBody{}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertReq(t, r, "PUT", "/transactions/7", "")
}

func TestTransactionsService_BulkUpdate(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.BulkUpdate(context.Background(), lunchmoney.BulkUpdateTransactionsBody{}); err != nil {
		t.Fatalf("BulkUpdate: %v", err)
	}
	assertReq(t, r, "PUT", "/transactions", "")
}

func TestTransactionsService_BulkDelete(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.BulkDelete(context.Background(), []int64{1, 2, 3}); err != nil {
		t.Fatalf("BulkDelete: %v", err)
	}
	assertReq(t, r, "DELETE", "/transactions", "")
	var body struct {
		IDs []int64 `json:"transaction_ids"`
	}
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if len(body.IDs) != 3 || body.IDs[0] != 1 || body.IDs[2] != 3 {
		t.Errorf("ids = %v", body.IDs)
	}
}

func TestTransactionsService_Delete(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.Delete(context.Background(), 9); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertReq(t, r, "DELETE", "/transactions/9", "")
}

func TestTransactionsService_Group(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(transactionFixture))
	})
	if _, err := c.Transactions.Group(context.Background(), lunchmoney.GroupTransactionsBody{}); err != nil {
		t.Fatalf("Group: %v", err)
	}
	assertReq(t, r, "POST", "/transactions/group", "")
}

func TestTransactionsService_Ungroup(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.Ungroup(context.Background(), 12345); err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	assertReq(t, r, "DELETE", "/transactions/group/12345", "")
}

func TestTransactionsService_Split(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.Split(context.Background(), 100, lunchmoney.SplitTransactionBody{}); err != nil {
		t.Fatalf("Split: %v", err)
	}
	assertReq(t, r, "POST", "/transactions/split/100", "")
}

func TestTransactionsService_Unsplit(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.Unsplit(context.Background(), 100); err != nil {
		t.Fatalf("Unsplit: %v", err)
	}
	assertReq(t, r, "DELETE", "/transactions/split/100", "")
}

func TestTransactionsService_AttachFile(t *testing.T) {
	t.Parallel()
	type captured struct {
		filename  string
		fieldName string
		body      []byte
	}
	got := &captured{}
	c, r := newCategoryServer(t, func(w http.ResponseWriter, req *http.Request) {
		mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
			http.Error(w, "not multipart", 400)
			return
		}
		// Re-read body since recorder already consumed it; parse from r.body once it's set.
		// Actually, parse the multipart now from the live request body directly.
		_, _ = w.Write([]byte(`{"id":99,"transaction_id":100,"file_name":"r.png","file_url":"https://.../r.png","content_type":"image/png","file_size":3,"created_at":"2024-01-01T00:00:00Z"}`))
		_ = params
	})
	// We need to parse the body the recorder captured.
	pngBody := []byte("PNG")
	if _, err := c.Transactions.AttachFile(context.Background(), 100, "r.png", "image/png", bytes.NewReader(pngBody)); err != nil {
		t.Fatalf("AttachFile: %v", err)
	}
	if r.method != "POST" || r.path != "/transactions/100/attachments" {
		t.Fatalf("method/path = %s %s", r.method, r.path)
	}

	// Parse the captured body as multipart.
	mediaType, params, err := mime.ParseMediaType(authMustGet(t, r))
	if err != nil {
		t.Fatalf("parse Content-Type: %v", err)
	}
	if !strings.HasPrefix(mediaType, "multipart/") {
		t.Fatalf("media = %q", mediaType)
	}
	mr := multipart.NewReader(bytes.NewReader(r.body), params["boundary"])
	part, err := mr.NextPart()
	if err != nil {
		t.Fatalf("NextPart: %v", err)
	}
	got.fieldName = part.FormName()
	got.filename = part.FileName()
	got.body, _ = io.ReadAll(part)
	if got.fieldName != "file" {
		t.Errorf("field = %q", got.fieldName)
	}
	if got.filename != "r.png" {
		t.Errorf("filename = %q", got.filename)
	}
	if !bytes.Equal(got.body, pngBody) {
		t.Errorf("body = %q", got.body)
	}
}

func TestTransactionsService_AttachmentURL(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"url":"https://files.example/abc.png"}`))
	})
	resp, err := c.Transactions.AttachmentURL(context.Background(), 12345)
	if err != nil {
		t.Fatalf("AttachmentURL: %v", err)
	}
	assertReq(t, r, "GET", "/transactions/attachments/12345", "")
	if resp.URL != "https://files.example/abc.png" {
		t.Errorf("URL = %q", resp.URL)
	}
}

func TestTransactionsService_DeleteAttachment(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	})
	if err := c.Transactions.DeleteAttachment(context.Background(), 12345); err != nil {
		t.Fatalf("DeleteAttachment: %v", err)
	}
	assertReq(t, r, "DELETE", "/transactions/attachments/12345", "")
}

// authMustGet retrieves the captured Content-Type. The recorder didn't store
// that header, so we recompute it from the boundary embedded in the body.
// Helper used solely by the multipart attach test.
func authMustGet(t *testing.T, r *recorder) string {
	t.Helper()
	// In multipart bodies the boundary appears on the first line as `--<boundary>`.
	first, _, _ := strings.Cut(string(r.body), "\r\n")
	boundary := strings.TrimPrefix(first, "--")
	return "multipart/form-data; boundary=" + boundary
}
