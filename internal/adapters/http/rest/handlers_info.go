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

// Root godoc
// @Summary Root health check
// @Description Returns basic service health status.
// @Tags health
// @Produce json
// @Success 200 {object} infoResponse
// @Router / [get]
func (h *InfoHandler) Root() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, infoResponse{Status: "ok"})
	})
}

// Info godoc
// @Summary Service info
// @Description Returns basic service health status.
// @Tags health
// @Produce json
// @Success 200 {object} infoResponse
// @Router /_info [get]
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
