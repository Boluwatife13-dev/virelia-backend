package consent

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DB interface {
	Exec(
		ctx context.Context,
		sql string,
		args ...any,
	) (pgconn.CommandTag, error)

	QueryRow(
		ctx context.Context,
		sql string,
		args ...any,
	) pgx.Row
}

type AppConsent struct {
	PatientID      string
	Subject        string
	SubjectID      string
	FromFacilityID string
	ToFacilityID   string
	GivenBy        string
}
