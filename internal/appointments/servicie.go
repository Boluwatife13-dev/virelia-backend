package appointments

import (
	"context"
	"time"

	"virelia/internal/platform/httpx"
)

type Service struct {
	repo *Repository
	sms  SMS
}

func NewService(repo *Repository, sms SMS) *Service {
	return &Service{repo, sms}
}
func parseDay(date string) (time.Time, error) {
	if date == "" {
		return time.Now().In(wat), nil
	}

	day, err := time.ParseInLocation("2006-01-02", date, wat)
	if err != nil {
		return day, httpx.ErrBadDay
	}

	return day, nil
}

func (s *Service) Slots(
	ctx context.Context,
	doctorID, date string,
) ([]Slot, error) {
	day, err := parseDay(date)
	if err != nil {
		return nil, err
	}

	d, err := s.repo.doctor(ctx, doctorID)
	if err != nil {
		return nil, err
	}

	length := time.Duration(d.SlotMinutes) * time.Minute

	return s.repo.freeSlots(ctx, doctorID, day, length)
}
