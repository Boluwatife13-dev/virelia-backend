package middleware

import (
    "slices"
    "strings"

    "github.com/gin-gonic/gin"

    "virelia/internal/auth"
    "virelia/internal/platform/httpx"
)

func RequireLogin(secret string, origins []string) gin.HandlerFunc {
    return func(c *gin.Context) {
        token, ok := bearer(c)
        if !ok {
            token, ok = cookie(c, origins)
        }

        claims, err := auth.ParseAccessToken(token, secret)
        if !ok || err != nil {
            httpx.Fail(c, httpx.ErrLoginRequired, nil)
            return
        }

        c.Set("user_id", claims.Subject)
        c.Set("role", claims.Role)
        c.Set("facility_id", claims.FacilityID)

        c.Next()
    }
}

func bearer(c *gin.Context) (string, bool) {
    header := c.GetHeader("Authorization")
    token, found := strings.CutPrefix(header, "Bearer ")

    return token, found && token != ""
}

func cookie(c *gin.Context, origins []string) (string, bool) {
    token, err := c.Cookie(httpx.AccessCookie)
    if err != nil || token == "" {
        return "", false
    }

    origin := c.GetHeader("Origin")
    if origin != "" && !slices.Contains(origins, origin) {
        return "", false
    }

    return token, true
}