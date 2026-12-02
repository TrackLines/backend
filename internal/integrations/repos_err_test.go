package integrations

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TL-892: a request the client gave up on isn't an error to answer or report.
func TestGitErrCanceled(t *testing.T) {
	w := httptest.NewRecorder()
	gitErr(w, httptest.NewRequest(http.MethodGet, "/", nil), fmt.Errorf("list repos: %w", context.Canceled))
	if w.Body.Len() != 0 {
		t.Fatalf("canceled request answered: %d %q", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	gitErr(w, httptest.NewRequest(http.MethodGet, "/", nil), fmt.Errorf("boom"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unknown error: got %d, want 500", w.Code)
	}
}
