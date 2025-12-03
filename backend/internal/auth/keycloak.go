package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc"
)

// ==========================
// Keycloak configuration
// ==========================

type KeycloakConfig struct {
	BaseURL      string
	Realm        string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	TokenURL     string
	JWKSURL      string
}

var keycloak = KeycloakConfig{
	BaseURL:      "http://localhost:8080",
	Realm:        "watch-realm",
	ClientID:     "watch-frontend",
	ClientSecret: "<PUT-YOUR-CLIENT-SECRET-HERE>", // TODO: set this
	RedirectURI:  "http://localhost:8082/auth/callback",
	TokenURL:     "http://localhost:8080/realms/watch-realm/protocol/openid-connect/token",
	JWKSURL:      "http://localhost:8080/realms/watch-realm/protocol/openid-connect/certs",
}

// ==========================
// JWT + token structs
// ==========================

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// JWKS for verifying JWT signatures
var JWKS *keyfunc.JWKS
var once sync.Once

func LoadJWKS() error {
	var err error
	once.Do(func() {
		JWKS, err = keyfunc.Get(keycloak.JWKSURL, keyfunc.Options{})
	})
	return err
}

// ==========================
// Helpers: exchange & refresh
// ==========================

// Exchange authorization code for tokens
func ExchangeCodeForTokens(code string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", keycloak.ClientID)
	if keycloak.ClientSecret != "" {
		data.Set("client_secret", keycloak.ClientSecret)
	}
	data.Set("code", code)
	data.Set("redirect_uri", keycloak.RedirectURI)

	req, _ := http.NewRequest("POST", keycloak.TokenURL, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("token exchange failed: status %d", resp.StatusCode)
	}

	var tokens TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return nil, fmt.Errorf("decode token response failed: %w", err)
	}

	return &tokens, nil
}

// Refresh access token using refresh token
func RefreshAccessToken(refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("client_id", keycloak.ClientID)
	if keycloak.ClientSecret != "" {
		data.Set("client_secret", keycloak.ClientSecret)
	}

	req, _ := http.NewRequest("POST", keycloak.TokenURL, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("refresh token invalid (status %d)", resp.StatusCode)
	}

	var tokens TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return nil, fmt.Errorf("decode refresh response failed: %w", err)
	}

	return &tokens, nil
}
