package files

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
)

type newFile struct {
	patientID  string
	uploadedBy string
	source     string
	facilityID string
	kind       string
	Upload
}

const insertFile = `
	INSERT INTO patient_files (
		patient_id, uploaded_by, source, facility_id,
		title, doc_type, storage_key,
		content_type, size_bytes
	)
	VALUES (
		$1, $2, $3, NULLIF($4, '')::uuid,
		$5, $6, gen_random_uuid()::text,
		$7, $8
	)
	RETURNING id::text`

func (s *Service) UploadMine(
	ctx context.Context,
	userID string,
	u Upload,
) (string, error) {
	patient, err := s.repo.patientOf(ctx, userID)
	if err != nil {
		return "", err
	}

	return s.save(ctx, newFile{
		patientID:  patient,
		uploadedBy: userID,
		source:     "patient",
		Upload:     u,
	})
}

func (s *Service) UploadForPatient(
	ctx context.Context,
	d Doctor,
	networkID string,
	u Upload,
) (string, string, error) {
	patient, err := s.treatedPatient(ctx, d, networkID)
	if err != nil {
		return "", "", err
	}

	id, err := s.save(ctx, newFile{
		patientID:  patient,
		uploadedBy: d.ID,
		source:     "facility",
		facilityID: d.FacilityID,
		Upload:     u,
	})

	return id, patient, err
}

func (s *Service) save(
	ctx context.Context,
	f newFile,
) (string, error) {
	kind, err := check(f.Data)
	if err != nil {
		return "", err
	}

	f.kind = kind
	f.Title = strings.TrimSpace(f.Title)

	var id string

	err = pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, insertFile,
			f.patientID, f.uploadedBy, f.source, f.facilityID,
			f.Title, f.DocType, f.kind, len(f.Data),
		).Scan(&id)
		if err != nil {
			return err
		}

		return saveData(ctx, tx, id, f.Data)
	})

	return id, err
}
