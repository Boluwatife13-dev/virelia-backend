package avatar

import (
    "errors"
    "io"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "virelia/internal/platform/httpx"
)

const maxBytes = 2 << 20

var (
    errNone  = &httpx.Error{Status: 404, Message: "no profile picture"}
    errForm  = &httpx.Error{Status: 400, Message: "send a JPG, PNG or WebP image"}
    errLarge = &httpx.Error{Status: 413, Message: "picture is larger than 2 MB"}
)

var kinds = map[string]bool{
    "image/jpeg": true,
    "image/png":  true,
    "image/webp": true,
}

func Routes(r *gin.RouterGroup, db *pgxpool.Pool, login gin.HandlerFunc) {
    g := r.Group("/me/avatar", login)

    g.GET("", func(c *gin.Context) {
        var kind string
        var data []byte

        err := db.QueryRow(c, `
            SELECT content_type, data FROM user_avatars
            WHERE user_id = $1`, c.GetString("user_id"),
        ).Scan(&kind, &data)

        if errors.Is(err, pgx.ErrNoRows) {
            err = errNone
        }
        if err != nil {
            httpx.Fail(c, err, nil)
            return
        }

        c.Header("Cache-Control", "private, no-store")
        c.Data(200, kind, data)
    })

    g.POST("", func(c *gin.Context) {
        data, kind, err := read(c)
        if err != nil {
            httpx.Fail(c, err, nil)
            return
        }

        _, err = db.Exec(c, `
            INSERT INTO user_avatars (user_id, content_type, data)
            VALUES ($1, $2, $3)
            ON CONFLICT (user_id) DO UPDATE
            SET content_type = $2, data = $3, updated_at = now()`,
            c.GetString("user_id"), kind, data)

        msg := gin.H{"message": "profile picture saved"}
        httpx.Respond(c, 200, msg, err, nil)
    })

    g.POST("/delete", func(c *gin.Context) {
        _, err := db.Exec(c,
            `DELETE FROM user_avatars WHERE user_id = $1`,
            c.GetString("user_id"))

        msg := gin.H{"message": "profile picture removed"}
        httpx.Respond(c, 200, msg, err, nil)
    })
}

func read(c *gin.Context) ([]byte, string, error) {
    c.Request.Body = http.MaxBytesReader(
        c.Writer, c.Request.Body, maxBytes+(1<<20),
    )

    header, err := c.FormFile("file")
    if errors.Is(err, http.ErrMissingFile) {
        return nil, "", errForm
    }
    if err != nil {
        return nil, "", errLarge
    }

    f, err := header.Open()
    if err != nil {
        return nil, "", errForm
    }
    defer f.Close()

    data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
    if err != nil {
        return nil, "", errForm
    }
    if len(data) > maxBytes {
        return nil, "", errLarge
    }

    kind := http.DetectContentType(data)
    if !kinds[kind] {
        return nil, "", errForm
    }

    return data, kind, nil
}