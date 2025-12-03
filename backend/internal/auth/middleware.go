package auth

import (
	"net/http"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
	 "time"

)

// RequireAuth protects routes using access_token + refresh_token
func RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		accessCookie, err := c.Cookie("access_token")
		if err != nil {
			return c.String(http.StatusUnauthorized, "Unauthorized - missing access token")
		}
		accessToken := accessCookie.Value

		token, err := jwt.Parse(accessToken, JWKS.Keyfunc)
		if err == nil && token.Valid {
			// token valid, continue
			return next(c)
		}

		// Check if error is due to expiry
		ve, ok := err.(*jwt.ValidationError)
		if !ok || ve.Errors&jwt.ValidationErrorExpired == 0 {
			return c.String(http.StatusUnauthorized, "Unauthorized - invalid token")
		}

		// Try refresh token
		refreshCookie, err := c.Cookie("refresh_token")
		if err != nil {
			return c.String(http.StatusUnauthorized, "Unauthorized - missing refresh token")
		}

		newTokens, err := RefreshAccessToken(refreshCookie.Value)
		if err != nil {
			return c.String(http.StatusUnauthorized, "Unauthorized - refresh failed")
		}

		// Set new access token cookie
		http.SetCookie(c.Response(), &http.Cookie{
			Name:     "access_token",
			Value:    newTokens.AccessToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   newTokens.ExpiresIn,
			SameSite: http.SameSiteLaxMode,
		})

		// Optionally rotate refresh token if provided
		if newTokens.RefreshToken != "" {
			http.SetCookie(c.Response(), &http.Cookie{
				Name:     "refresh_token",
				Value:    newTokens.RefreshToken,
				Path:     "/",
				HttpOnly: true,
				MaxAge:   int((24 * time.Hour).Seconds()),
				SameSite: http.SameSiteLaxMode,
			})
		}

		// Continue to handler with refreshed token
		return next(c)
	}
}
