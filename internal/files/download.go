package files

import (
	"context"

	"virelia/internal/platform/httpx"
)

func (s *Service) DownloadMine(
	ctx context.Context,
	userID, fileID string,
) (*Download, error) {
	m, err := s.repo.meta(ctx, fileID)
	if err != nil {
		return nil, err
	}

	patient, err := s.repo.patientOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	if patient != m.patientID {
		return nil, httpx.ErrFileNotFound
	}

	return s.load(ctx, fileID, m)
}

func (s *Service) DownloadAsDoctor(
	ctx context.Context,
	d Doctor,
	fileID string,
) (*Download, string, error) {
	m, err := s.repo.meta(ctx, fileID)
	if err != nil {
		return nil, "", err
	}

	err = s.repo.mustTreat(ctx, d, m.patientID)
	if err != nil {
		return nil, "", err
	}

	file, err := s.load(ctx, fileID, m)

	return file, m.patientID, err
}

func (s *Service) load(
	ctx context.Context,
	fileID string,
	m meta,
) (*Download, error) {
	data, err := loadData(ctx, s.repo.db, fileID)
	if err != nil {
		return nil, err
	}

	return &Download{
		Title:       m.title,
		ContentType: m.contentType,
		Data:        data,
	}, nil
}
