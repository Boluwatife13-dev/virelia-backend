package prescriptions

import (
	"context"

	"virelia/internal/platform/httpx"
)

func (s *Service) change(
	ctx context.Context,
	query string,
	args ...any,
) error {
	tag, err := s.db.Exec(ctx, query, args...)

	if err == nil && tag.RowsAffected() == 0 {
		return httpx.ErrPrescriptionNotFound
	}

	return err
}

func (s *Service) Dispense(
	ctx context.Context,
	id, staffID, facilityID string,
) error {
	return s.change(ctx, `
		UPDATE prescriptions
		SET status = 'dispensed',
		    dispensed_by = $2,
		    dispensed_at = now()
		WHERE id::text = $1
		AND facility_id = $3
		AND status = 'active'`,
		id, staffID, facilityID)
}

func (s *Service) Cancel(
	ctx context.Context,
	d Doctor,
	id, reason string,
) error {
	return s.change(ctx, `
		UPDATE prescriptions
		SET status = 'cancelled', cancel_reason = $3
		WHERE id::text = $1
		AND doctor_id = $2
		AND status = 'active'`,
		id, d.ID, reason)
}
