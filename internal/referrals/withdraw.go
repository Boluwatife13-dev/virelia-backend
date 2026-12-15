package referrals

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/consent"

	"virelia/internal/platform/httpx"
)

func (s *Service) Withdraw(
	ctx context.Context,
	userID, id string,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		var appointment *string

		err := tx.QueryRow(ctx, mineToWithdraw, id, userID).
			Scan(&appointment)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrReferralNotFound
		}
		if err != nil {
			return err
		}

		err = consent.Withdraw(ctx, tx, "referral", id, userID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, cancel, id)
		if err != nil || appointment == nil {
			return err
		}

		_, err = tx.Exec(ctx, detach, *appointment, id)

		return err
	})
}
