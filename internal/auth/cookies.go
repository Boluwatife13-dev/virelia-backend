package auth

import (
    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

func (t *TokenPair) Pair() (string, string) {
    if t == nil {
        return "", ""
    }

    return t.AccessToken, t.RefreshToken
}

func refreshFrom(c *gin.Context, req TokenRequest) string {
    if req.RefreshToken != "" {
        return req.RefreshToken
    }

    token, _ := c.Cookie(httpx.RefreshCookie)

    return token
}

func signOut(c *gin.Context, req TokenRequest) string {
    token := refreshFrom(c, req)

    httpx.ClearCookies(c)

    return token
}