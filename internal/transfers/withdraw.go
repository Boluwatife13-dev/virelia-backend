package transfers

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/consent"

	"virelia/internal/platform/httpx"
)

const mineToWithdraw = `
	SELECT t.appointment_id::text
	FROM transfers t
	JOIN patients p ON p.id = t.patient_id
	WHERE t.id::text = $1
	AND p.user_id = $2
	AND t.status IN ('awaiting_holder', 'sent')
	FOR UPDATE OF t`

const cancel = `
	UPDATE transfers
	SET status = 'cancelled', updated_at = now()
	WHERE id = $1`

const detach = `
	DELETE FROM consultation_records
	WHERE appointment_id = $1::uuid
	AND entry_id IN (
		SELECT entry_id FROM transfer_records
		WHERE transfer_id = $2::uuid
	)`

func (s *Service) Withdraw(
	ctx context.Context,
	userID, id string,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		var appointment *string

		err := tx.QueryRow(ctx, mineToWithdraw, id, userID).
			Scan(&appointment)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrTransferNotFound
		}
		if err != nil {
			return err
		}

		err = consent.Withdraw(ctx, tx, "transfer", id, userID)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, cancel, id); err != nil {
			return err
		}

		if appointment == nil {
			return nil
		}

		_, err = tx.Exec(ctx, detach, *appointment, id)

		return err
	})
}
