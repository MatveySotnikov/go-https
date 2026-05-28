package config

import "os"

type Config struct {
	Addr     string
	CertFile string
	KeyFile  string
	DSN      string
}

func New() Config {
	return Config{
		Addr:     getEnv("SERVER_ADDR", ":8443"),
		CertFile: getEnv("CERT_FILE", "certs/server.crt"),
		KeyFile:  getEnv("KEY_FILE", "certs/server.key"),
		DSN:      getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/study_security?sslmode=disable"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
