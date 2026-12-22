package httpx

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

const (
    AccessCookie  = "vr_access"
    RefreshCookie = "vr_refresh"
    refreshPath   = "/api/v1/auth"
    accessAge     = 15 * 60
    refreshAge    = 30 * 24 * 60 * 60
)

type tokenPair interface {
    Pair() (string, string)
}

func setCookies(c *gin.Context, data any) {
    p, ok := data.(tokenPair)
    if !ok {
        return
    }

    access, refresh := p.Pair()
    if access == "" {
        return
    }

    c.SetSameSite(http.SameSiteNoneMode)
    c.SetCookie(AccessCookie, access, accessAge, "/", "", true, true)
    c.SetCookie(RefreshCookie, refresh, refreshAge, refreshPath, "", true, true)
}

func ClearCookies(c *gin.Context) {
    c.SetSameSite(http.SameSiteNoneMode)
    c.SetCookie(AccessCookie, "", -1, "/", "", true, true)
    c.SetCookie(RefreshCookie, "", -1, refreshPath, "", true, true)
}