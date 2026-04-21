package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/fictional-acme-company/ms-accounts/internal/accountservice"
)

type Handler struct {
	service accountservice.Service
}

func NewHandler(service accountservice.Service) http.Handler {
	mux := http.NewServeMux()
	handler := &Handler{service: service}
	mux.HandleFunc("/health", handler.health)
	mux.HandleFunc("/accounts", handler.accounts)
	return mux
}

func (h *Handler) health(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(map[string]string{
		"service": "ms-accounts",
		"status":  "UP",
	})
}

func (h *Handler) accounts(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"accounts": h.service.ListAccounts(),
	})
}
