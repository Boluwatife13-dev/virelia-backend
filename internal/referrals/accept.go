package referrals

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Service) Accept(
	ctx context.Context,
	id, facilityID, adminID string,
	req AcceptRequest,
) (string, error) {
	var patient string

	err := s.repo.db.QueryRow(ctx, toAccept, id, facilityID).
		Scan(&patient)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	appointment, err := s.booker.BookForReferral(ctx,
		patient, req.DoctorID, req.StartsAt,
		adminID, facilityID,
	)
	if err != nil {
		return "", err
	}

	err = s.finishAccept(ctx, id, adminID, appointment)

	return appointment, err
}

func (s *Service) finishAccept(
	ctx context.Context,
	id, adminID, appointment string,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, markAccepted, id, adminID, appointment)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}

		_, err = tx.Exec(ctx, attach, appointment, id, adminID)

		return err
	})
}
