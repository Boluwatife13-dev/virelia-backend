package referrals

import "context"

func (s *Service) Cancel(
	ctx context.Context,
	doctorID, id string,
) error {
	tag, err := s.repo.db.Exec(ctx, doctorCancel, id, doctorID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
