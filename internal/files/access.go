package files

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

func (r *Repository) patientOf(
	ctx context.Context,
	userID string,
) (string, error) {
	return r.onePatient(ctx, "user_id", userID)
}

func (r *Repository) patientByNetwork(
	ctx context.Context,
	networkID string,
) (string, error) {
	return r.onePatient(ctx, "network_id", networkID)
}

func (r *Repository) onePatient(
	ctx context.Context,
	column, value string,
) (string, error) {
	var id string

	err := r.db.QueryRow(ctx,
		`SELECT id FROM patients WHERE `+column+` = $1`,
		value,
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", httpx.ErrPatientNotFound
	}

	return id, err
}

const treats = `
	SELECT EXISTS (
		SELECT 1 FROM appointments
		WHERE doctor_id = $1
		AND facility_id = $2
		AND patient_id = $3
		AND status <> 'cancelled'
	)`

func (r *Repository) mustTreat(
	ctx context.Context,
	d Doctor,
	patientID string,
) error {
	var ok bool

	err := r.db.QueryRow(ctx, treats,
		d.ID, d.FacilityID, patientID,
	).Scan(&ok)

	if err == nil && !ok {
		return httpx.ErrFileNotAllowed
	}

	return err
}
