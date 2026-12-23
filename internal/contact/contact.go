package contact

import (
    "context"
    "html"

    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

type Mailer interface {
    Send(ctx context.Context, to, subject, html string) error
}

type Message struct {
    Name    string `json:"name" binding:"required,max=100"`
    Email   string `json:"email" binding:"required,email"`
    Topic   string `json:"topic" binding:"omitempty,oneof=patient hospital other"`
    Message string `json:"message" binding:"required,min=5,max=3000"`
}

func Routes(r *gin.RouterGroup, m Mailer, inbox string) {
    r.POST("/contact", func(c *gin.Context) {
        var req Message

        if !httpx.Bind(c, &req) {
            return
        }

        subject := "Virelia contact: " + req.Topic

        err := m.Send(c, inbox, subject, body(req))

        httpx.Respond(c, 200, gin.H{"message": "message sent"}, err, nil)
    })
}

func body(m Message) string {
    e := html.EscapeString

    return "<p><b>From:</b> " + e(m.Name) +
        " (" + e(m.Email) + ")</p>" +
        "<p><b>Topic:</b> " + e(m.Topic) + "</p>" +
        "<p>" + e(m.Message) + "</p>"
}