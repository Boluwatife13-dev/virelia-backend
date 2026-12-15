package transfers

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/consent"

	"virelia/internal/platform/httpx"
)

const (
	byPatient = "p.user_id = $2"
	byDesk    = "t.requesting_facility_id = $2"
)

const waiting = `
	SELECT
		t.patient_id,
		t.requesting_facility_id,
		t.holding_facility_id
	FROM transfers t
	JOIN patients p ON p.id = t.patient_id
	WHERE t.id::text = $1
	AND t.status = 'awaiting_consent'
	AND `

const decide = `
	UPDATE transfers
	SET
		status = CASE
			WHEN $2 = 'granted' THEN 'awaiting_holder'
			ELSE 'refused'
		END,
		respond_by = CASE
			WHEN $2 = 'granted' THEN now() + interval '24 hours'
		END,
		updated_at = now()
	WHERE id = $1`

func (s *Service) answer(
	ctx context.Context,
	id, who, whoValue string,
	a consent.Answer,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {

		sql := waiting + who + " FOR UPDATE OF t"

		err := tx.QueryRow(ctx, sql, id, whoValue).Scan(
			&a.PatientID,
			&a.ToFacilityID,
			&a.FromFacilityID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrTransferNotFound
		}
		if err != nil {
			return err
		}

		a.Subject = "transfer"
		a.SubjectID = id

		err = consent.Save(ctx, tx, a)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, decide, id, a.Decision)

		return err
	})
}
