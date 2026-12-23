package facilities

import (
    "context"

    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

const publicList = `
    SELECT f.id, f.name, f.facility_type, f.state,
        f.address, f.email, f.phone,
        (
            SELECT count(*)::int
            FROM staff s
            JOIN doctor_profiles p ON p.user_id = s.user_id
            WHERE s.facility_id = f.id
            AND s.role = 'doctor'
            AND s.status = 'active'
            AND p.accepting
        )
    FROM facilities f
    WHERE f.status = 'approved'
    AND ($1 = '' OR f.name ILIKE '%' || $1 || '%')
    AND ($2 = '' OR f.state ILIKE $2)
    ORDER BY f.name
    LIMIT 100`

func (s *Service) PublicList(
    ctx context.Context,
    name string,
    state string,
) ([]Public, error) {
    rows, err := s.repo.db.Query(ctx, publicList, name, state)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    list := []Public{}

    for rows.Next() {
        var h Public

        err := rows.Scan(
            &h.ID, &h.Name, &h.Type, &h.State,
            &h.Address, &h.Email, &h.Phone, &h.Doctors,
        )
        if err != nil {
            return nil, err
        }

        list = append(list, h)
    }

    return list, rows.Err()
}

func listRoute(r *gin.RouterGroup, s *Service) {
    r.GET("/facilities", func(c *gin.Context) {
        list, err := s.PublicList(c, c.Query("q"), c.Query("state"))

        httpx.Respond(c, 200, gin.H{"hospitals": list}, err, nil)
    })
}