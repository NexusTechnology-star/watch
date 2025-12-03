package auth

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func Callback(c echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return c.String(http.StatusBadRequest, "Missing code parameter")
	}

	tokens, err := ExchangeCodeForTokens(code)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Token exchange failed: "+err.Error())
	}

	// ACCESS TOKEN cookie (short-lived)
	http.SetCookie(c.Response(), &http.Cookie{
		Name:     "access_token",
		Value:    tokens.AccessToken,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   tokens.ExpiresIn,
		SameSite: http.SameSiteLaxMode,
	})

	// REFRESH TOKEN cookie (longer-lived)
	if tokens.RefreshToken != "" {
		http.SetCookie(c.Response(), &http.Cookie{
			Name:     "refresh_token",
			Value:    tokens.RefreshToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   int((24 * time.Hour).Seconds()), // 1 day
			SameSite: http.SameSiteLaxMode,
		})
	}

	// For now just show a message; later you can redirect to frontend
	return c.String(http.StatusOK, "Login successful!")
}
