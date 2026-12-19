package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jusxtdev/go-url-shortner/internal/repository"
)

func newMockRepo(t *testing.T) (*repository.UrlRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return repository.NewUrlRepository(db), mock
}

func TestExistsLongUrl(t *testing.T) {
	t.Run("returns true when long url exists", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/long"

		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(longURL).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		exists, err := repo.ExistsLongUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !exists {
			t.Fatalf("expected exists to be true, got false")
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns false when long url does not exist", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/missing"

		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(longURL).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		exists, err := repo.ExistsLongUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if exists {
			t.Fatalf("expected exists to be false, got true")
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns error when db query fails", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/error"
		dbErr := errors.New("db failure")

		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(longURL).
			WillReturnError(dbErr)

		exists, err := repo.ExistsLongUrl(context.Background(), longURL)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if exists {
			t.Fatalf("expected exists to be false on error, got true")
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}

func TestSelectIdentifierFromLongUrl(t *testing.T) {
	t.Run("returns identifier when long url exists", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/long"
		wantIdentifier := "abc12345"

		mock.ExpectQuery("SELECT identifier FROM url WHERE long_url").
			WithArgs(longURL).
			WillReturnRows(sqlmock.NewRows([]string{"identifier"}).AddRow(wantIdentifier))

		identifier, err := repo.SelectIdentifierFromLongUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if identifier != wantIdentifier {
			t.Fatalf("expected identifier %q, got %q", wantIdentifier, identifier)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns empty string and no error when long url is not found", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/missing"

		mock.ExpectQuery("SELECT identifier FROM url WHERE long_url").
			WithArgs(longURL).
			WillReturnError(sql.ErrNoRows)

		identifier, err := repo.SelectIdentifierFromLongUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if identifier != "" {
			t.Fatalf("expected empty identifier, got %q", identifier)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns error when db query fails", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/error"
		dbErr := errors.New("db failure")

		mock.ExpectQuery("SELECT identifier FROM url WHERE long_url").
			WithArgs(longURL).
			WillReturnError(dbErr)

		identifier, err := repo.SelectIdentifierFromLongUrl(context.Background(), longURL)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if identifier != "" {
			t.Fatalf("expected empty identifier on error, got %q", identifier)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}

func TestInsertUrl(t *testing.T) {
	t.Run("inserts url successfully", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/long"
		identifier := "abc12345"

		mock.ExpectExec("INSERT INTO url").
			WithArgs(longURL, identifier).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := repo.InsertUrl(context.Background(), longURL, identifier)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns error when insert fails", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		longURL := "https://example.com/long"
		identifier := "abc12345"
		dbErr := errors.New("insert failed")

		mock.ExpectExec("INSERT INTO url").
			WithArgs(longURL, identifier).
			WillReturnError(dbErr)

		err := repo.InsertUrl(context.Background(), longURL, identifier)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}

func TestSelectLongUrlFromIdentifier(t *testing.T) {
	t.Run("returns long url when identifier exists", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		identifier := "abc12345"
		wantLongURL := "https://example.com/long"

		mock.ExpectQuery("SELECT long_url FROM url WHERE identifier").
			WithArgs(identifier).
			WillReturnRows(sqlmock.NewRows([]string{"long_url"}).AddRow(wantLongURL))

		longURL, err := repo.SelectLongUrlFromIdentifier(context.Background(), identifier)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if longURL != wantLongURL {
			t.Fatalf("expected long url %q, got %q", wantLongURL, longURL)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns empty string and no error when identifier is not found", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		identifier := "missing1"

		mock.ExpectQuery("SELECT long_url FROM url WHERE identifier").
			WithArgs(identifier).
			WillReturnError(sql.ErrNoRows)

		longURL, err := repo.SelectLongUrlFromIdentifier(context.Background(), identifier)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if longURL != "" {
			t.Fatalf("expected empty long url, got %q", longURL)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("returns error when db query fails", func(t *testing.T) {
		repo, mock := newMockRepo(t)
		identifier := "abc12345"
		dbErr := errors.New("db failure")

		mock.ExpectQuery("SELECT long_url FROM url WHERE identifier").
			WithArgs(identifier).
			WillReturnError(dbErr)

		longURL, err := repo.SelectLongUrlFromIdentifier(context.Background(), identifier)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if longURL != "" {
			t.Fatalf("expected empty long url on error, got %q", longURL)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}
