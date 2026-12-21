package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	DATABASE_URL string
	BASE_URL     string
	PORT         string
}

func LoadEnv() Env {
	var env Env
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env found, relying on system env variables")
	}

	env.DATABASE_URL = os.Getenv("DATABASE_URL")
	env.BASE_URL = os.Getenv("BASE_URL")
	env.PORT = os.Getenv("PORT")
	return env
}
