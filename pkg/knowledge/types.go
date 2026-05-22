package knowledge

import "time"

const DefaultCollection = "knowledge_chunks"

type DocumentType string

const (
	DocumentTypeRunbook   DocumentType = "runbook"
	DocumentTypePostmortem DocumentType = "postmortem"
	DocumentTypeSOP       DocumentType = "sop"
	DocumentTypeServiceDoc DocumentType = "service_doc"
)

type Document struct {
	ID         string         `json:"id,omitempty"`
	Type       DocumentType   `json:"type"`
	Service    string         `json:"service"`
	System     string         `json:"system"`
	Title      string         `json:"title"`
	SourceURI  string         `json:"source_uri,omitempty"`
	Content    string         `json:"content,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	CreatedAt  time.Time      `json:"created_at,omitempty"`
	ModifiedAt time.Time      `json:"modified_at,omitempty"`
}

type Chunk struct {
	ID           string         `json:"id,omitempty"`
	DocumentID   string         `json:"document_id"`
	Ordinal      int            `json:"ordinal"`
	Service      string         `json:"service"`
	System       string         `json:"system"`
	DocumentType DocumentType   `json:"document_type"`
	Title        string         `json:"title"`
	Content      string         `json:"content"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type Citation struct {
	DocumentID string       `json:"document_id"`
	ChunkID    string       `json:"chunk_id"`
	Title      string       `json:"title"`
	SourceURI  string       `json:"source_uri,omitempty"`
	Service    string       `json:"service,omitempty"`
	System     string       `json:"system,omitempty"`
	Type       DocumentType `json:"type"`
}

type SearchFilters struct {
	Service string       `json:"service,omitempty"`
	System  string       `json:"system,omitempty"`
	Type    DocumentType `json:"type,omitempty"`
}

type SearchResult struct {
	ChunkID  string         `json:"chunk_id"`
	Content  string         `json:"content"`
	Score    float32        `json:"score"`
	Metadata map[string]any `json:"metadata,omitempty"`
	Citation Citation       `json:"citation"`
}
