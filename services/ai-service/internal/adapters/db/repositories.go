package db

import (
	"ai-sre-platform/db/sqlc"
	pkgdb "ai-sre-platform/pkg/db"
)

func NewIncidentRepository(queries *sqlc.Queries) *pkgdb.IncidentRepository {
	return pkgdb.NewIncidentRepository(queries)
}
