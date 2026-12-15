package support

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func (s *Service) Network(ctx context.Context) (Network, error) {
	var n Network

	err := s.db.QueryRow(ctx, `
        SELECT
          (SELECT COUNT(*) FROM facilities WHERE status = 'approved'),
          (SELECT COUNT(*) FROM facilities WHERE status IN ('pending', 'checked')),
          (SELECT COUNT(*) FROM facilities WHERE status = 'suspended'),
          (SELECT COUNT(*) FROM patients),
          (SELECT COUNT(*) FROM patients WHERE user_id IS NOT NULL),
          (SELECT COUNT(*) FROM staff WHERE role = 'doctor'),
          (SELECT COUNT(*) FROM appointments
            WHERE starts_at > now() - interval '30 days'),
          (SELECT COUNT(*) FROM referrals
            WHERE status IN ('awaiting_consent', 'awaiting_sender', 'sent')),
          (SELECT COUNT(*) FROM transfers
            WHERE status IN ('awaiting_consent', 'awaiting_holder'))`,
	).Scan(
		&n.Hospitals, &n.Pending, &n.Suspended,
		&n.Patients, &n.OnlinePatients, &n.Doctors,
		&n.Appointments, &n.OpenReferrals, &n.OpenTransfers,
	)

	return n, err
}

func (s *Service) Hospitals(ctx context.Context) ([]Hospital, error) {
	rows, _ := s.db.Query(ctx, `
        SELECT f.id, f.name, f.state, f.status,
          (SELECT COUNT(*) FROM staff s
            WHERE s.facility_id = f.id),
          (SELECT COUNT(*) FROM staff s
            WHERE s.facility_id = f.id AND s.role = 'doctor'),
          (SELECT COUNT(DISTINCT a.patient_id) FROM appointments a
            WHERE a.facility_id = f.id),
          (SELECT COUNT(*) FROM appointments a
            WHERE a.facility_id = f.id
            AND a.starts_at > now() - interval '30 days'),
          (SELECT COUNT(*) FROM referrals r
            WHERE r.from_facility_id = f.id),
          (SELECT COUNT(*) FROM referrals r
            WHERE r.to_facility_id = f.id),
          (SELECT COUNT(*) FROM transfers t
            WHERE t.requesting_facility_id = f.id),
          (SELECT COUNT(*) FROM transfers t
            WHERE t.holding_facility_id = f.id),
          (SELECT ROUND((AVG(EXTRACT(EPOCH FROM
              r.decided_at - r.sent_at)) / 3600)::numeric, 1)::float8
            FROM referrals r
            WHERE r.to_facility_id = f.id
            AND r.sent_at IS NOT NULL
            AND r.decided_at IS NOT NULL),
          (SELECT ROUND((AVG(EXTRACT(EPOCH FROM
              t.decided_at - t.created_at)) / 3600)::numeric, 1)::float8
            FROM transfers t
            WHERE t.holding_facility_id = f.id
            AND t.decided_at IS NOT NULL)
        FROM facilities f
        WHERE f.status IN ('approved', 'suspended')
        ORDER BY f.name`)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Hospital])
}
