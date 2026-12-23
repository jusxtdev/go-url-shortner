package config

import (
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	ModeDevelopment = "development"
	ModeProduction  = "production"
)

type Env struct {
	DATABASE_URL    string
	BASE_URL        string
	DEPLOYED_URL    string
	MODE            string
	PORT            string
	LOG_LEVEL       string
	ALLOWED_ORIGINS []string
}

func LoadEnv() Env {
	var env Env
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env found, relying on system env variables")
	}

	env.DATABASE_URL = os.Getenv("DATABASE_URL")
	env.BASE_URL = os.Getenv("BASE_URL")
	env.DEPLOYED_URL = os.Getenv("DEPLOYED_URL")
	env.MODE = os.Getenv("MODE")
	env.PORT = os.Getenv("PORT")
	env.LOG_LEVEL = os.Getenv("LOG_LEVEL")

	origins := os.Getenv("ALLOWED_ORIGINS")
	slog.Info("origins", "ALLOWED_ORIGINS: %q", origins)
	if origins == "" {
		env.ALLOWED_ORIGINS = []string{"*"}
	} else {
		// Split the origins by comma and trim whitespace
		originList := strings.Split(origins, ",")
		for i, origin := range originList {
			originList[i] = strings.TrimSpace(origin)
		}
		env.ALLOWED_ORIGINS = originList
	}

	switch env.mode() {
	case "", ModeDevelopment, ModeProduction:
	default:
		log.Printf("unknown MODE %q; short links will use BASE_URL", env.MODE)
	}
	if env.ShortURLBase() == "" {
		log.Printf("warning: no base URL configured for MODE %q", env.MODE)
	}

	return env
}

func (e Env) mode() string {
	return strings.ToLower(strings.TrimSpace(e.MODE))
}

// ShortURLBase returns the base URL used to build short links: BASE_URL in
// development (the default) and DEPLOYED_URL in production.
func (e Env) ShortURLBase() string {
	if e.mode() == ModeProduction {
		return e.DEPLOYED_URL
	}
	return e.BASE_URL
}
