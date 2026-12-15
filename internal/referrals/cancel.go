package referrals

import (
	"context"

	"virelia/internal/platform/httpx"
)

func (s *Service) Cancel(
	ctx context.Context,
	doctorID, id string,
) error {
	tag, err := s.repo.db.Exec(ctx, doctorCancel, id, doctorID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return httpx.ErrReferralNotFound
	}

	return nil
}
