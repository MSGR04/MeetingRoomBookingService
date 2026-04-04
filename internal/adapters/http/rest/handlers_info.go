package rest

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type InfoHandler struct {
	logger *slog.Logger
}

type infoResponse struct {
	Status string `json:"status"`
}

func NewInfoHandler(logger *slog.Logger) *InfoHandler {
	return &InfoHandler{logger: logger}
}

func (h *InfoHandler) Root() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, infoResponse{Status: "ok"})
	})
}

func (h *InfoHandler) Info() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, infoResponse{Status: "ok"})
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}
