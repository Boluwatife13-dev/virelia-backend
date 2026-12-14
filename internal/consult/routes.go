package consult

import (
    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
    ErrNotFound:  404,
    ErrClosed:    409,
    ErrNotDoctor: 403,
    ErrNoVideo:   404,
}

func reply(c *gin.Context, status int, data any, err error) {
    httpx.Respond(c, status, data, err, statusFor)
}

func Routes(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    g := r.Group("/consult", guards...)

    g.GET("/unread", func(c *gin.Context) {
        n, err := s.Unread(c, c.GetString("user_id"))

        reply(c, 200, gin.H{"unread": n}, err)
    })

    g.GET("/:id/messages", func(c *gin.Context) {
        list, err := s.Thread(c,
            c.Param("id"), c.GetString("user_id"), c.Query("after"))

        reply(c, 200, gin.H{"messages": list}, err)
    })

    g.POST("/:id/messages", func(c *gin.Context) {
        var req MessageRequest

        if !httpx.Bind(c, &req) {
            return
        }

        id, err := s.Send(c, c.Param("id"), c.GetString("user_id"), req)

        reply(c, 201, gin.H{"message": "sent", "id": id}, err)
    })

    g.POST("/:id/video", func(c *gin.Context) {
        url, err := s.StartVideo(c, c.Param("id"), c.GetString("user_id"))

        reply(c, 200, gin.H{"meeting_url": url}, err)
    })

    g.GET("/:id/video", func(c *gin.Context) {
        url, err := s.Video(c, c.Param("id"), c.GetString("user_id"))

        reply(c, 200, gin.H{"meeting_url": url}, err)
    })
}