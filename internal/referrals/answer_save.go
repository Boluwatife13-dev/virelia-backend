package referrals

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/consent"

	"virelia/internal/platform/httpx"
)

func (s *Service) answer(
	ctx context.Context,
	id, who, whoValue string,
	a consent.Answer,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		err := find(ctx, tx, id, who, whoValue, &a)
		if err != nil {
			return err
		}

		err = consent.Save(ctx, tx, a)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, decide, id, a.Decision, a.Share)

		return err
	})
}

func find(
	ctx context.Context,
	tx pgx.Tx,
	id, who, whoValue string,
	a *consent.Answer,
) error {
	sql := waiting + who + " FOR UPDATE OF r"

	err := tx.QueryRow(ctx, sql, id, whoValue).Scan(
		&a.PatientID,
		&a.FromFacilityID,
		&a.ToFacilityID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrReferralNotFound
	}

	a.Subject = "referral"
	a.SubjectID = id

	return err
}
