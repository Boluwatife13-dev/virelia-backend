package files

import (
	"context"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) Mine(
	ctx context.Context,
	userID string,
) ([]File, error) {
	patient, err := s.repo.patientOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.repo.list(ctx, patient)
}

func (s *Service) ForPatient(
	ctx context.Context,
	d Doctor,
	networkID string,
) ([]File, string, error) {
	patient, err := s.treatedPatient(ctx, d, networkID)
	if err != nil {
		return nil, "", err
	}

	list, err := s.repo.list(ctx, patient)

	return list, patient, err
}

func (s *Service) treatedPatient(
	ctx context.Context,
	d Doctor,
	networkID string,
) (string, error) {
	networkID = strings.ToUpper(strings.TrimSpace(networkID))

	patient, err := s.repo.patientByNetwork(ctx, networkID)
	if err != nil {
		return "", err
	}

	return patient, s.repo.mustTreat(ctx, d, patient)
}
