package transfers

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) Mine(
	ctx context.Context,
	userID string,
) ([]Transfer, error) {
	return s.repo.list(ctx, "p.user_id = $1", userID)
}

func (s *Service) Incoming(
	ctx context.Context,
	facilityID string,
) ([]Transfer, error) {
	return s.repo.list(ctx,
		"t.holding_facility_id = $1 AND t.status = 'awaiting_holder'",
		facilityID,
	)
}
