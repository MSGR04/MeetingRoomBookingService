package app

import "os"

const defaultHTTPPort = "8080"

type Config struct {
	HTTPPort    string
	JWTSecret   string
	DatabaseURL string
}

func MustLoadConfig() Config {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = defaultHTTPPort
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "local-dev-secret"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/room_booking?sslmode=disable"
	}

	return Config{
		HTTPPort:    port,
		JWTSecret:   secret,
		DatabaseURL: databaseURL,
	}
}
