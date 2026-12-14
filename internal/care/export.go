package care

import (
    "context"
    "encoding/json"
)

var sections = map[string]string{
    "profile": `
        SELECT row_to_json(t) FROM (
          SELECT network_id, first_name, last_name,
                 date_of_birth, sex, state, address
          FROM patients WHERE id = $1
        ) t`,

    "records": `
        SELECT COALESCE(json_agg(t ORDER BY t.created_at), '[]')
        FROM (
          SELECT e.id, e.kind, e.data, e.version,
                 e.correction_reason, f.name AS hospital,
                 e.created_at
          FROM record_entries e
          JOIN facilities f ON f.id = e.facility_id
          WHERE e.patient_id = $1
        ) t`,

    "prescriptions": `
        SELECT COALESCE(json_agg(t ORDER BY t.created_at), '[]')
        FROM (
          SELECT p.id, p.status, p.notes, p.ends_on,
                 p.created_at, f.name AS hospital,
                 (
                   SELECT json_agg(i) FROM (
                     SELECT drug_name, dose, frequency,
                            duration_days, instructions
                     FROM prescription_items
                     WHERE prescription_id = p.id
                   ) i
                 ) AS items
          FROM prescriptions p
          JOIN facilities f ON f.id = p.facility_id
          WHERE p.patient_id = $1
        ) t`,

    "labs": `
        SELECT COALESCE(json_agg(t ORDER BY t.created_at), '[]')
        FROM (
          SELECT l.test_name, l.status, l.summary,
                 l.result_values, l.abnormal,
                 f.name AS hospital, l.created_at,
                 l.resulted_at
          FROM lab_orders l
          JOIN facilities f ON f.id = l.facility_id
          WHERE l.patient_id = $1
          AND l.status <> 'cancelled'
        ) t`,

    "allergies": `
        SELECT COALESCE(json_agg(t), '[]')
        FROM (
          SELECT substance, reaction, severity, created_at
          FROM allergies WHERE patient_id = $1
        ) t`,

    "immunisations": `
        SELECT COALESCE(json_agg(t ORDER BY t.given_on), '[]')
        FROM (
          SELECT vaccine, dose_number, given_on,
                 batch_no, next_due
          FROM immunisations WHERE patient_id = $1
        ) t`,
}

func (s *Service) Export(
    ctx context.Context,
    userID string,
) (map[string]json.RawMessage, error) {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return nil, err
    }

    out := map[string]json.RawMessage{}

    for name, query := range sections {
        var data []byte

        err := s.db.QueryRow(ctx, query, patient).Scan(&data)
        if err != nil {
            return nil, err
        }

        out[name] = data
    }

    return out, nil
}