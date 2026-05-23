package http

import (
	"encoding/json"
	"net/http"

	"ai-sre-platform/services/rag-service/internal/app"
)

type Handler struct {
	app *app.Service
}

func NewHandler(app *app.Service) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/index", h.index)
	mux.HandleFunc("POST /v1/search", h.search)
	mux.HandleFunc("/mcp", h.mcp)
	return mux
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	var req app.IndexRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.app.Index(r.Context(), req); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "indexed"})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	var req app.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	results, err := h.app.Search(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
