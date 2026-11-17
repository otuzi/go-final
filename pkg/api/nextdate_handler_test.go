package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNextDateHandlerMethod(t *testing.T) {
	const path = "/api/nextdate?now=20240126&date=20240126&repeat=y"

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := httptest.NewRecorder()
		nextDateHandler(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: статус %d, ожидался %d", method, rec.Code, http.StatusMethodNotAllowed)
		}
	}

	rec := httptest.NewRecorder()
	nextDateHandler(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET: статус %d, ожидался %d", rec.Code, http.StatusOK)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "20250126" {
		t.Errorf("GET: тело %q, ожидалось %q", got, "20250126")
	}
}
