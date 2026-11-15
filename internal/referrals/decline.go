package referrals

import "context"

func (s *Service) Decline(
	ctx context.Context,
	id, facilityID, adminID, reason string,
) error {
	tag, err := s.repo.db.Exec(ctx, markDeclined,
		id, facilityID, adminID, reason,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
