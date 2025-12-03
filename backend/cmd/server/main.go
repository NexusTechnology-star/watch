package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"watch/internal/auth"
)

func main() {
	// Load JWKS keys from Keycloak on startup
	if err := auth.LoadJWKS(); err != nil {
		log.Fatalf("failed to load JWKS: %v", err)
	}

	e := echo.New()

	// Auth routes
	e.GET("/auth/login", auth.Login)
	e.GET("/auth/callback", auth.Callback)

	// Protected route example
	e.GET("/api/secure", func(c echo.Context) error {
		return c.String(200, "You accessed a secure route!")
	}, auth.RequireAuth)

	log.Println("WATCH backend running on :8082")
	e.Logger.Fatal(e.Start(":8082"))
}
