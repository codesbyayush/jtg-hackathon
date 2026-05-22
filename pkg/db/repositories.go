package db

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"time"

	"ai-sre-platform/db/sqlc"
	"ai-sre-platform/pkg/types"
	"github.com/jackc/pgx/v5/pgtype"
)

type IncidentRepository struct {
	queries *sqlc.Queries
}

func NewIncidentRepository(queries *sqlc.Queries) *IncidentRepository {
	return &IncidentRepository{queries: queries}
}

func (r *IncidentRepository) CreateIncident(ctx context.Context, in types.Incident) (types.Incident, error) {
	row, err := r.queries.CreateIncident(ctx, sqlc.CreateIncidentParams{
		Title:       in.Title,
		Description: in.Description,
		Severity:    in.Severity,
		Status:      defaultString(in.Status, "open"),
	})
	if err != nil {
		return types.Incident{}, err
	}
	return incidentFromSQLC(row), nil
}

func (r *IncidentRepository) GetIncident(ctx context.Context, id string) (types.Incident, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return types.Incident{}, err
	}
	row, err := r.queries.GetIncident(ctx, uuid)
	if err != nil {
		return types.Incident{}, err
	}
	return incidentFromSQLC(row), nil
}

func (r *IncidentRepository) ListIncidentEvents(ctx context.Context, incidentID string) ([]types.IncidentEvent, error) {
	uuid, err := parseUUID(incidentID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListIncidentEvents(ctx, uuid)
	if err != nil {
		return nil, err
	}
	events := make([]types.IncidentEvent, 0, len(rows))
	for _, row := range rows {
		metadata := map[string]any{}
		_ = json.Unmarshal(row.Metadata, &metadata)
		events = append(events, types.IncidentEvent{
			ID:         uuidToString(row.ID),
			IncidentID: uuidToString(row.IncidentID),
			EventType:  row.EventType,
			Message:    row.Message,
			Metadata:   metadata,
			OccurredAt: timestamptzToTime(row.OccurredAt),
		})
	}
	return events, nil
}

type DocumentRepository struct {
	queries *sqlc.Queries
}

func NewDocumentRepository(queries *sqlc.Queries) *DocumentRepository {
	return &DocumentRepository{queries: queries}
}

func (r *DocumentRepository) CreateDocument(ctx context.Context, in types.Document) (types.Document, error) {
	metadata, err := json.Marshal(in.Metadata)
	if err != nil {
		return types.Document{}, err
	}
	row, err := r.queries.CreateDocument(ctx, sqlc.CreateDocumentParams{
		Source:   in.Source,
		Title:    in.Title,
		Content:  in.Content,
		Metadata: metadata,
	})
	if err != nil {
		return types.Document{}, err
	}
	return types.Document{
		ID:        uuidToString(row.ID),
		Source:    row.Source,
		Title:     row.Title,
		Content:   row.Content,
		Metadata:  in.Metadata,
		CreatedAt: timestamptzToTime(row.CreatedAt),
	}, nil
}

func incidentFromSQLC(row sqlc.Incident) types.Incident {
	return types.Incident{
		ID:          uuidToString(row.ID),
		Title:       row.Title,
		Description: row.Description,
		Severity:    row.Severity,
		Status:      row.Status,
		CreatedAt:   timestamptzToTime(row.CreatedAt),
		UpdatedAt:   timestamptzToTime(row.UpdatedAt),
	}
}

func parseUUID(value string) (pgtype.UUID, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(value); err != nil {
		return pgtype.UUID{}, err
	}
	return uuid, nil
}

func uuidToString(uuid pgtype.UUID) string {
	if !uuid.Valid {
		return ""
	}
	hexValue := hex.EncodeToString(uuid.Bytes[:])
	return hexValue[0:8] + "-" + hexValue[8:12] + "-" + hexValue[12:16] + "-" + hexValue[16:20] + "-" + hexValue[20:32]
}

func timestamptzToTime(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
