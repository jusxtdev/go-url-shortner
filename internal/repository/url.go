package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type UrlRepository struct {
	Db *sql.DB
}

func NewUrlRepository(db *sql.DB) *UrlRepository {
	return &UrlRepository{
		Db: db,
	}
}

// check if long url exists
func (ur *UrlRepository) ExistsLongUrl(ctx context.Context, longUrl string) (bool, error) {
	var exists bool

	query := `SELECT EXISTS (
		SELECT * FROM url WHERE long_url = $1
	);`

	err := ur.Db.QueryRowContext(ctx, query, longUrl).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("querying long url existence: %w", err)
	}
	return exists, nil
}

func (ur *UrlRepository) SelectIdentifierFromLongUrl(ctx context.Context, longUrl string) (string, error) {
	var identifier string

	query := `SELECT identifier FROM url WHERE long_url = $1;`

	err := ur.Db.QueryRowContext(ctx, query, longUrl).Scan(&identifier)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("querying identifier by long url: %w", err)
	}
	return identifier, nil
}

func (ur *UrlRepository) InsertUrl(ctx context.Context, longUrl string, identifier string) error {
	query := `INSERT INTO url (long_url, identifier) VALUES ($1, $2);`

	_, err := ur.Db.ExecContext(ctx, query, longUrl, identifier)
	if err != nil {
		return fmt.Errorf("inserting url with identifier %s: %w", identifier, err)
	}
	return nil
}

func (ur *UrlRepository) SelectLongUrlFromIdentifier(ctx context.Context, identifier string) (string, error) {
	var longUrl string

	query := `SELECT long_url FROM url WHERE identifier = $1;`

	err := ur.Db.QueryRowContext(ctx, query, identifier).Scan(&longUrl)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("querying long url by identifier %s: %w", identifier, err)
	}
	return longUrl, nil
}
