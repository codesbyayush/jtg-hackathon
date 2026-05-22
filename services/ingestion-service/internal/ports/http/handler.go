package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/services/ingestion-service/internal/app"
)

type Handler struct {
	app *app.Service
}

func NewHandler(app *app.Service) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/incidents", h.createIncident)
	mux.HandleFunc("POST /v1/documents", h.createDocument)
	mux.HandleFunc("POST /v1/intake/{type}", h.intakeSignal)
	return mux
}

func (h *Handler) createIncident(w http.ResponseWriter, r *http.Request) {
	var req types.Incident
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	created, err := h.app.IngestIncident(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) createDocument(w http.ResponseWriter, r *http.Request) {
	var req types.Document
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	created, err := h.app.IngestDocument(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) intakeSignal(w http.ResponseWriter, r *http.Request) {
	var req types.Signal
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Type == "" {
		req.Type = types.SignalType(strings.TrimSpace(r.PathValue("type")))
	}
	decision, err := h.app.IntakeSignal(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusAccepted, decision)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
