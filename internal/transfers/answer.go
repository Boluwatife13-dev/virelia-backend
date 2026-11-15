package transfers

import (
	"context"

	"virelia/internal/consent"
)

type AnswerRequest struct {
	Decision string `json:"decision" binding:"required,oneof=granted refused"`
}

type DeskAnswerRequest struct {
	AnswerRequest

	WitnessName   string `json:"witness_name" binding:"required,max=100"`
	FormReference string `json:"form_reference" binding:"required,max=50"`
}

func (s *Service) AnswerInApp(
	ctx context.Context,
	userID, id string,
	req AnswerRequest,
) error {
	a := consent.Answer{
		Decision: req.Decision,
		Method:   "app",
		Share:    true,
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
		Share:    true,
	}
	a.GivenBy = staffID

	return s.answer(ctx, id, byDesk, facilityID, a)
}
