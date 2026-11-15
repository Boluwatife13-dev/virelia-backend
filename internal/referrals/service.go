package referrals

import (
	"context"
	"time"
)

type Booker interface {
	BookForReferral(
		ctx context.Context,
		patientID, doctorID string,
		startsAt time.Time,
		staffID, facilityID string,
	) (string, error)
}

type Service struct {
	repo   *Repository
	booker Booker
}

func NewService(repo *Repository, booker Booker) *Service {
	return &Service{repo, booker}
}

const (
	mine = `p.user_id = $1`

	byDoctor = `r.from_doctor_id = $1`

	waitingForPatient = `
		r.from_facility_id = $1
		AND r.status = 'awaiting_consent'`

	waitingToSend = `
		r.from_facility_id = $1
		AND r.status = 'awaiting_sender'`

	waitingToAccept = `
		r.to_facility_id = $1
		AND r.status = 'sent'`
)

func (s *Service) List(
	ctx context.Context,
	filter, value string,
) ([]Referral, error) {
	return s.repo.list(ctx, filter, value)
}
