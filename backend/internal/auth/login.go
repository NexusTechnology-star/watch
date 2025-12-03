package auth

import (
	"net/http"
	"net/url"

	"github.com/labstack/echo/v4"
)

func Login(c echo.Context) error {
	authURL := keycloak.BaseURL + "/realms/" + keycloak.Realm + "/protocol/openid-connect/auth"

	params := url.Values{}
	params.Set("client_id", keycloak.ClientID)
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("redirect_uri", keycloak.RedirectURI)

	return c.Redirect(http.StatusFound, authURL+"?"+params.Encode())
}
