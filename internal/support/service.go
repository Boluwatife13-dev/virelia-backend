package support

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/platform/httpx"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db}
}

func (s *Service) Find(
	ctx context.Context,
	q string,
) ([]Account, error) {
	q = strings.TrimSpace(q)

	if len(q) < 3 {
		return nil, httpx.ErrSearchTooShort
	}

	rows, _ := s.db.Query(ctx, `
        SELECT u.id, u.email,
               '****' || right(u.phone, 4),
               COALESCE(s.role,
                 CASE WHEN p.id IS NOT NULL
                      THEN 'patient' ELSE 'unknown' END),
               f.name,
               CASE WHEN s.status IS NOT NULL
                     AND s.status <> 'active'
                    THEN s.status ELSE u.status END,
               u.email_verified_at IS NOT NULL,
               s.totp_enabled_at IS NOT NULL OR EXISTS (
                 SELECT 1 FROM security_keys k
                 WHERE k.user_id = u.id
               ),
               u.created_at
        FROM users u
        LEFT JOIN staff s ON s.user_id = u.id
        LEFT JOIN patients p ON p.user_id = u.id
        LEFT JOIN facilities f ON f.id = s.facility_id
        WHERE u.deleted_at IS NULL
        AND (
          lower(u.email) LIKE '%' || lower($1) || '%'
          OR u.phone = $1
          OR p.network_id = upper($1)
        )
        ORDER BY u.created_at DESC
        LIMIT 20`, q)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Account])
}
