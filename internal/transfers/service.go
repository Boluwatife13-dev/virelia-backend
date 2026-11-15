package transfers

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

const (
	mine = `p.user_id = $1`

	waitingAtHolder = `
		t.holding_facility_id = $1
		AND t.status = 'awaiting_holder'`

	waitingForPatient = `
		t.requesting_facility_id = $1
		AND t.status = 'awaiting_consent'`
)

func (s *Service) Mine(
	ctx context.Context,
	userID string,
) ([]Transfer, error) {
	return s.repo.list(ctx, mine, userID)
}

func (s *Service) Incoming(
	ctx context.Context,
	facilityID string,
) ([]Transfer, error) {
	return s.repo.list(ctx, waitingAtHolder, facilityID)
}

func (s *Service) AwaitingConsent(
	ctx context.Context,
	facilityID string,
) ([]Transfer, error) {
	return s.repo.list(ctx, waitingForPatient, facilityID)
}
