package manage

import (
    "context"
    "errors"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"
)

var ErrNoNotice = errors.New("notification not found")

var noticeCodes = map[error]int{
    ErrNoNotice: 404,
}

type Notice struct {
    ID        string     `json:"id"`
    Kind      string     `json:"kind"`
    Title     string     `json:"title"`
    Body      string     `json:"body"`
    Link      *string    `json:"link"`
    ReadAt    *time.Time `json:"read_at"`
    CreatedAt time.Time  `json:"created_at"`
}

func (s *Service) Notices(
    ctx context.Context,
    userID string,
) ([]Notice, error) {
    rows, _ := s.db.Query(ctx, `
        SELECT id, kind, title, body, link, read_at, created_at
        FROM notifications
        WHERE user_id = $1
        ORDER BY created_at DESC
        LIMIT 50`, userID)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[Notice])
}

func (s *Service) UnreadNotices(
    ctx context.Context,
    userID string,
) (int64, error) {
    var n int64

    err := s.db.QueryRow(ctx, `
        SELECT COUNT(*) FROM notifications
        WHERE user_id = $1 AND read_at IS NULL`, userID,
    ).Scan(&n)

    return n, err
}

func (s *Service) ReadNotice(
    ctx context.Context,
    userID, id string,
) error {
    return s.change(ctx, ErrNoNotice, `
        UPDATE notifications
        SET read_at = COALESCE(read_at, now())
        WHERE id::text = $1
        AND user_id = $2`,
        id, userID)
}

func (s *Service) ReadAllNotices(
    ctx context.Context,
    userID string,
) error {
    _, err := s.db.Exec(ctx, `
        UPDATE notifications
        SET read_at = now()
        WHERE user_id = $1
        AND read_at IS NULL`, userID)

    return err
}

func noticeRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    n := r.Group("/notifications", g.Login)

    n.GET("", func(c *gin.Context) {
        list, err := s.Notices(c, me(c))

        reply(c, noticeCodes, 200, gin.H{"notifications": list}, err)
    })

    n.GET("/unread", func(c *gin.Context) {
        count, err := s.UnreadNotices(c, me(c))

        reply(c, noticeCodes, 200, gin.H{"unread": count}, err)
    })

    n.POST("/read-all", func(c *gin.Context) {
        err := s.ReadAllNotices(c, me(c))

        reply(c, noticeCodes, 200,
            gin.H{"message": "all marked as read"}, err)
    })

    n.POST("/:id/read", func(c *gin.Context) {
        err := s.ReadNotice(c, me(c), c.Param("id"))

        reply(c, noticeCodes, 200,
            gin.H{"message": "marked as read"}, err)
    })
}