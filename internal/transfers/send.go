package transfers

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

const markSent = `
	UPDATE transfers t
	SET status = 'sent', decided_by = $3,
		decided_at = now(), updated_at = now()
	WHERE t.id::text = $1
	AND t.holding_facility_id = $2
	AND t.status = 'awaiting_holder'
	AND EXISTS (
		SELECT 1 FROM consents c
		WHERE c.subject = 'transfer'
		AND c.subject_id = t.id
		AND c.decision = 'granted'
		AND c.withdrawn_at IS NULL
	)
	RETURNING t.patient_id, t.appointment_id::text`

const copyEntries = `
	INSERT INTO transfer_records (transfer_id, entry_id)
	SELECT $1::uuid, e.id
	FROM record_entries e
	WHERE e.patient_id = $2
	AND e.facility_id = $3
	AND NOT EXISTS (
		SELECT 1 FROM record_entries c
		WHERE c.replaces_id = e.id
	)`

const attach = `
	INSERT INTO consultation_records
		(appointment_id, entry_id, attached_by)
	SELECT $1::uuid, entry_id, $3
	FROM transfer_records
	WHERE transfer_id = $2::uuid
	ON CONFLICT DO NOTHING`

func (s *Service) Send(
	ctx context.Context,
	id, facilityID, adminID string,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		var patient string
		var appointment *string

		err := tx.QueryRow(ctx, markSent, id, facilityID, adminID).
			Scan(&patient, &appointment)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrTransferNotFound
		}
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, copyEntries, id, patient, facilityID)
		if err != nil || appointment == nil {
			return err
		}

		_, err = tx.Exec(ctx, attach, *appointment, id, adminID)

		return err
	})
}

const markDeclined = `
	UPDATE transfers
	SET status = 'declined', decline_reason = $4,
		decided_by = $3, decided_at = now(),
		updated_at = now()
	WHERE id::text = $1
	AND holding_facility_id = $2
	AND status = 'awaiting_holder'`

func (s *Service) Decline(
	ctx context.Context,
	id, facilityID, adminID, reason string,
) error {
	tag, err := s.repo.db.Exec(ctx, markDeclined,
		id, facilityID, adminID, reason,
	)
	if err == nil && tag.RowsAffected() == 0 {
		return httpx.ErrTransferNotFound
	}

	return err
}
