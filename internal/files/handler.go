package files

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var statusFor = map[error]int{
	ErrNoPatient:  404,
	ErrNotFound:   404,
	ErrNotAllowed: 403,
	ErrBadType:    415,
	ErrTooBig:     413,
	ErrEmpty:      400,
}

var docTypes = map[string]bool{
	"lab_result":   true,
	"letter":       true,
	"scan":         true,
	"prescription": true,
	"other":        true,
}

var errForm = errors.New(
	"send a file, a title and a doc_type",
)

func readUpload(c *gin.Context) (Upload, error) {

	c.Request.Body = http.MaxBytesReader(
		c.Writer, c.Request.Body, MaxBytes+(1<<20),
	)

	u := Upload{
		Title:   strings.TrimSpace(c.PostForm("title")),
		DocType: c.PostForm("doc_type"),
	}

	if u.Title == "" || len(u.Title) > 200 || !docTypes[u.DocType] {
		return u, errForm
	}

	header, err := c.FormFile("file")
	if errors.Is(err, http.ErrMissingFile) {
		return u, errForm
	}
	if err != nil {
		return u, ErrTooBig
	}

	f, err := header.Open()
	if err != nil {
		return u, errForm
	}
	defer f.Close()

	u.Data, err = io.ReadAll(io.LimitReader(f, MaxBytes+1))

	return u, err
}

func sendFile(c *gin.Context, d *Download) {
	name := safeName(d.Title) + allowed[d.ContentType]

	c.Header("Content-Disposition", `inline; filename="`+name+`"`)
	c.Data(200, d.ContentType, d.Data)
}

func safeName(title string) string {
	var b strings.Builder

	for _, r := range title {
		ok := r == '-' || r == '_' ||
			(r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9')

		if ok {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteRune('_')
		}
	}

	if b.Len() == 0 {
		return "document"
	}

	return b.String()
}
