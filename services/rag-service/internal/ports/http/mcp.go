package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"ai-sre-platform/services/rag-service/internal/app"
)

const mcpProtocolVersion = "2024-11-05"

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *mcpError `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type incidentKnowledgeArgs struct {
	Query      string         `json:"query"`
	Limit      int            `json:"limit,omitempty"`
	Collection string         `json:"collection,omitempty"`
	Service    string         `json:"service,omitempty"`
	System     string         `json:"system,omitempty"`
	Type       string         `json:"type,omitempty"`
	Filter     map[string]any `json:"filter,omitempty"`
}

func (h *Handler) mcp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req mcpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMCPError(w, nil, -32700, err.Error())
		return
	}
	if req.JSONRPC == "" {
		req.JSONRPC = "2.0"
	}

	switch req.Method {
	case "initialize":
		writeMCPResult(w, req.ID, map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"serverInfo": map[string]string{
				"name":    "ai-sre-rag-service",
				"version": "0.1.0",
			},
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
		})
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		writeMCPResult(w, req.ID, map[string]any{"tools": []any{incidentKnowledgeTool()}})
	case "tools/call":
		h.callMCPTool(w, r, req)
	default:
		writeMCPError(w, req.ID, -32601, "method not found")
	}
}

func (h *Handler) callMCPTool(w http.ResponseWriter, r *http.Request, req mcpRequest) {
	var params mcpToolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeMCPError(w, req.ID, -32602, err.Error())
		return
	}
	if params.Name != "incident_knowledge_search" {
		writeMCPError(w, req.ID, -32602, "unknown tool: "+params.Name)
		return
	}

	var args incidentKnowledgeArgs
	if len(params.Arguments) > 0 {
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			writeMCPError(w, req.ID, -32602, err.Error())
			return
		}
	}
	if strings.TrimSpace(args.Query) == "" {
		writeMCPError(w, req.ID, -32602, "query is required")
		return
	}

	filter := mergeMCPFilters(args)
	results, err := h.app.Search(r.Context(), app.SearchRequest{
		Collection: args.Collection,
		Query:      args.Query,
		Limit:      args.Limit,
		Filter:     filter,
	})
	if err != nil {
		writeMCPError(w, req.ID, -32603, err.Error())
		return
	}

	payload := map[string]any{
		"query":   args.Query,
		"results": results,
	}
	resultText, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		writeMCPError(w, req.ID, -32603, err.Error())
		return
	}

	writeMCPResult(w, req.ID, map[string]any{
		"content": []map[string]string{{
			"type": "text",
			"text": string(resultText),
		}},
		"structuredContent": payload,
		"isError":           false,
	})
}

func mergeMCPFilters(args incidentKnowledgeArgs) map[string]any {
	filter := map[string]any{}
	for key, value := range args.Filter {
		filter[key] = value
	}
	if args.Service != "" {
		filter["service"] = args.Service
	}
	if args.System != "" {
		filter["system"] = args.System
	}
	if args.Type != "" {
		filter["type"] = args.Type
	}
	if len(filter) == 0 {
		return nil
	}
	return filter
}

func incidentKnowledgeTool() map[string]any {
	return map[string]any{
		"name":        "incident_knowledge_search",
		"description": "Search SRE runbooks, postmortems, SOPs, and service docs for incident response guidance. Results include citation metadata for follow-up.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"query"},
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Incident symptom, alert, error, service name, or operational question.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of matching knowledge chunks to return.",
					"minimum":     1,
					"maximum":     20,
				},
				"collection": map[string]any{"type": "string"},
				"service":    map[string]any{"type": "string"},
				"system":     map[string]any{"type": "string"},
				"type": map[string]any{
					"type": "string",
					"enum": []string{"runbook", "postmortem", "sop", "service_doc"},
				},
				"filter": map[string]any{
					"type":        "object",
					"description": "Additional vector-store filter payload.",
				},
			},
		},
	}
}

func writeMCPResult(w http.ResponseWriter, id any, result any) {
	writeJSON(w, http.StatusOK, mcpResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func writeMCPError(w http.ResponseWriter, id any, code int, message string) {
	status := http.StatusOK
	if code == -32700 {
		status = http.StatusBadRequest
	}
	writeJSON(w, status, mcpResponse{JSONRPC: "2.0", ID: id, Error: &mcpError{Code: code, Message: message}})
}
