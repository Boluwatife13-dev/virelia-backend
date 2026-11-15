package transfers

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const holders = `
	SELECT f.id, f.name, count(*)::int
	FROM record_entries e
	JOIN facilities f ON f.id = e.facility_id
	WHERE e.patient_id = $1
	AND e.facility_id::text <> $2
	GROUP BY f.id, f.name
	ORDER BY f.name`

const hasHere = `
	SELECT EXISTS (
		SELECT 1 FROM record_entries
		WHERE patient_id = $1
		AND facility_id::text = $2
	)`

func (s *Service) Check(
	ctx context.Context,
	userID, facilityID string,
) (*Check, error) {
	patientID, err := s.repo.patientOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	var out Check

	err = s.repo.db.QueryRow(ctx, hasHere, patientID, facilityID).
		Scan(&out.HasRecordsHere)
	if err != nil {
		return nil, err
	}

	rows, _ := s.repo.db.Query(ctx, holders, patientID, facilityID)

	out.OtherHospitals, err = pgx.CollectRows(
		rows, pgx.RowToStructByPos[Holder],
	)

	return &out, err
}
