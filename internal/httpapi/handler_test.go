package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fictional-acme-company/ms-accounts/internal/accountservice"
)

func TestHealthEndpoint(t *testing.T) {
	handler := NewHandler(accountservice.NewInMemoryService())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}
