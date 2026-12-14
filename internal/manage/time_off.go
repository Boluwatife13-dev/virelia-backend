package manage

import (
    "context"
    "errors"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"

    "virelia/internal/platform/httpx"
)

var (
    ErrBadDates  = errors.New("end date must be on or after start, and not in the past")
    ErrNoTimeOff = errors.New("time off not found")
)

var timeOffCodes = map[error]int{
    ErrBadDates:  400,
    ErrNoTimeOff: 404,
}

type TimeOffRequest struct {
    StartsOn string `json:"starts_on" binding:"required,datetime=2006-01-02"`
    EndsOn   string `json:"ends_on" binding:"required,datetime=2006-01-02"`
    Reason   string `json:"reason" binding:"max=200"`
}

type TimeOff struct {
    ID       string    `json:"id"`
    StartsOn time.Time `json:"starts_on"`
    EndsOn   time.Time `json:"ends_on"`
    Reason   *string   `json:"reason"`
}

func (s *Service) AddTimeOff(
    ctx context.Context,
    doctorID string,
    req TimeOffRequest,
) (string, int64, error) {
    start, _ := time.Parse(time.DateOnly, req.StartsOn)
    end, _ := time.Parse(time.DateOnly, req.EndsOn)
    today := time.Now().Truncate(24 * time.Hour)

    if end.Before(start) || end.Before(today) {
        return "", 0, ErrBadDates
    }

    var id string
    var clashes int64

    err := s.db.QueryRow(ctx, `
        INSERT INTO doctor_time_off (
          doctor_id, starts_on, ends_on, reason
        )
        VALUES ($1, $2::date, $3::date, NULLIF($4, ''))
        RETURNING id, (
          SELECT COUNT(*) FROM appointments
          WHERE doctor_id = $1
          AND status IN ('booked', 'checked_in')
          AND (starts_at AT TIME ZONE 'Africa/Lagos')::date
              BETWEEN $2::date AND $3::date
        )`,
        doctorID, req.StartsOn, req.EndsOn,
        strings.TrimSpace(req.Reason),
    ).Scan(&id, &clashes)

    return id, clashes, err
}

func (s *Service) TimeOffList(
    ctx context.Context,
    doctorID string,
) ([]TimeOff, error) {
    rows, _ := s.db.Query(ctx, `
        SELECT id, starts_on, ends_on, reason
        FROM doctor_time_off
        WHERE doctor_id = $1
        AND ends_on >= current_date
        ORDER BY starts_on`, doctorID)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[TimeOff])
}

func (s *Service) RemoveTimeOff(
    ctx context.Context,
    doctorID, id string,
) error {
    return s.change(ctx, ErrNoTimeOff, `
        DELETE FROM doctor_time_off
        WHERE id::text = $1
        AND doctor_id = $2`,
        id, doctorID)
}

func timeOffRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    d := r.Group("/doctor/time-off", g.Login, g.Doctor)

    d.GET("", func(c *gin.Context) {
        list, err := s.TimeOffList(c, me(c))

        reply(c, timeOffCodes, 200, gin.H{"time_off": list}, err)
    })

    d.POST("", func(c *gin.Context) {
        var req TimeOffRequest

        if !httpx.Bind(c, &req) {
            return
        }

        id, clashes, err := s.AddTimeOff(c, me(c), req)

        reply(c, timeOffCodes, 201, gin.H{
            "message":                "time off saved",
            "id":                     id,
            "appointments_to_review": clashes,
        }, err)
    })

    d.DELETE("/:id", func(c *gin.Context) {
        err := s.RemoveTimeOff(c, me(c), c.Param("id"))

        reply(c, timeOffCodes, 200,
            gin.H{"message": "time off removed"}, err)
    })
}