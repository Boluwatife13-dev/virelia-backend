package appointments

import (
	"context"
	"time"
)

func (s *Service) BookForReferral(
	ctx context.Context,
	patientID, doctorID string,
	startsAt time.Time,
	staffID, facilityID string,
) (string, error) {
	req := BookRequest{
		DoctorID: doctorID,
		StartsAt: startsAt,
		Reason:   "Referral",
	}

	return s.book(ctx, patientID, staffID, req, facilityID)
}
