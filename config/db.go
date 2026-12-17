package config

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDB(db_url string) *sql.DB {
	db, err := sql.Open("pgx", db_url)
	if err != nil {
		log.Fatalf("db open err : %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5 * time.Second,
	)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		log.Fatalf("db connection err : %v", err)
	}

	log.Println("DB connected successfully")

	return db
}
