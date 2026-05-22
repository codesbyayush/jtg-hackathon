package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/services/ai-service/internal/app"
)

type Handler struct {
	app *app.Service
}

func NewHandler(app *app.Service) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/incidents/{id}/ask", h.askIncident)
	mux.HandleFunc("POST /v1/incidents/{id}/actions", h.proposeAction)
	return mux
}

func (h *Handler) askIncident(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incident id is required"})
		return
	}

	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	answer, err := h.app.AskIncident(r.Context(), id, req.Question)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (h *Handler) proposeAction(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incident id is required"})
		return
	}

	var req struct {
		Tool        string         `json:"tool"`
		Action      string         `json:"action"`
		Risk        string         `json:"risk"`
		Input       map[string]any `json:"input,omitempty"`
		RequestedBy string         `json:"requested_by,omitempty"`
		Reason      string         `json:"reason,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	decision, err := h.app.ProposeAction(r.Context(), types.ToolRequest{
		IncidentID:  id,
		Tool:        req.Tool,
		Action:      req.Action,
		Risk:        types.ActionRisk(req.Risk),
		Input:       req.Input,
		RequestedBy: req.RequestedBy,
		Reason:      req.Reason,
	})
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
