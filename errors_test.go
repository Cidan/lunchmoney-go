package lunchmoney_test

import (
	"errors"
	"strings"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func TestAPIError_ErrorMessage_WithMessage(t *testing.T) {
	t.Parallel()
	e := &lunchmoney.APIError{StatusCode: 400, Message: "bad request"}
	if got := e.Error(); !strings.Contains(got, "400") || !strings.Contains(got, "bad request") {
		t.Errorf("Error() = %q", got)
	}
}

func TestAPIError_ErrorMessage_NoMessage(t *testing.T) {
	t.Parallel()
	e := &lunchmoney.APIError{StatusCode: 500}
	got := e.Error()
	if !strings.Contains(got, "500") {
		t.Errorf("Error() = %q, want substring 500", got)
	}
	// With no Message there should be no trailing ": " from an empty value.
	if strings.HasSuffix(got, ": ") {
		t.Errorf("Error() ends with empty message: %q", got)
	}
}

func TestIsAPIError(t *testing.T) {
	t.Parallel()
	if !lunchmoney.IsAPIError(&lunchmoney.APIError{StatusCode: 401}) {
		t.Error("IsAPIError on *APIError returned false")
	}
	if lunchmoney.IsAPIError(nil) {
		t.Error("IsAPIError(nil) returned true")
	}
	if lunchmoney.IsAPIError(errors.New("plain")) {
		t.Error("IsAPIError on non-APIError returned true")
	}
	wrapped := errors.Join(errors.New("ctx"), &lunchmoney.APIError{StatusCode: 403})
	if !lunchmoney.IsAPIError(wrapped) {
		t.Error("IsAPIError on wrapped *APIError returned false")
	}
}

func TestAPIError_ErrorsIs_Sentinel(t *testing.T) {
	t.Parallel()
	if !errors.Is(lunchmoney.ErrNoAuthMode, lunchmoney.ErrNoAuthMode) {
		t.Error("ErrNoAuthMode is not itself")
	}
	if errors.Is(lunchmoney.ErrNoAuthMode, lunchmoney.ErrConflictingAuthModes) {
		t.Error("sentinels conflated")
	}
}
