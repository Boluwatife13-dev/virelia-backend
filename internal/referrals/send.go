package referrals

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

type sendable struct {
	networkID string
	urgency   string
	share     bool
	patient   string
}

func (s *Service) Send(
	ctx context.Context,
	id, facilityID, adminID string,
	req SendRequest,
) error {
	typed := strings.ToUpper(strings.TrimSpace(req.PatientNetworkID))

	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		r, err := loadSendable(ctx, tx, id, facilityID)
		if err != nil {
			return err
		}

		if typed != r.networkID {
			return httpx.ErrReferralWrongPatient
		}

		due := respondBy(r.urgency, time.Now())

		_, err = tx.Exec(ctx, markSent, id, adminID, due)
		if err != nil || !r.share {
			return err
		}

		_, err = tx.Exec(ctx, copyEntries, id, r.patient, facilityID)

		return err
	})
}

func loadSendable(
	ctx context.Context,
	tx pgx.Tx,
	id, facilityID string,
) (sendable, error) {
	var r sendable

	err := tx.QueryRow(ctx, toSend, id, facilityID).Scan(
		&r.networkID,
		&r.urgency,
		&r.share,
		&r.patient,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, httpx.ErrReferralNotFound
	}

	return r, err
}
