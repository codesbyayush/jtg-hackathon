package db

import (
	"ai-sre-platform/db/sqlc"
	pkgdb "ai-sre-platform/pkg/db"
)

func NewIncidentRepository(queries *sqlc.Queries) *pkgdb.IncidentRepository {
	return pkgdb.NewIncidentRepository(queries)
}

func NewDocumentRepository(queries *sqlc.Queries) *pkgdb.DocumentRepository {
	return pkgdb.NewDocumentRepository(queries)
}
