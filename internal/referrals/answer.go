package referrals

import (
	"context"

	"virelia/internal/consent"
)

func (s *Service) AnswerInApp(
	ctx context.Context,
	userID, id string,
	req AnswerRequest,
) error {
	a := consent.Answer{
		Decision: req.Decision,
		Method:   "app",
		Share:    req.ShareRecords,
	}
	a.GivenBy = userID

	return s.answer(ctx, id, byPatient, userID, a)
}

func (s *Service) AnswerAtDesk(
	ctx context.Context,
	staffID, facilityID, id string,
	req DeskAnswerRequest,
) error {
	a := consent.Answer{
		Decision: req.Decision,
		Method:   "in_person",
		Witness:  req.WitnessName,
		FormRef:  req.FormReference,
		Share:    req.ShareRecords,
	}
	a.GivenBy = staffID

	return s.answer(ctx, id, byDesk, facilityID, a)
}
