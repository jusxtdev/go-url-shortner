package service_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/jusxtdev/go-url-shortner/internal/apperrors"
	"github.com/jusxtdev/go-url-shortner/internal/service"
	"github.com/jusxtdev/go-url-shortner/tests/mocks"
)

const testBaseURL = "http://localhost:8080"

func newTestService(t *testing.T) (*service.UrlService, *mocks.MockUrlRepo) {
	t.Helper()

	logger := slog.New(slog.DiscardHandler)
	repo := mocks.NewMockUrlRepo()
	svc := service.NewUrlService(repo, testBaseURL, logger)
	return svc, repo
}

type fakeUrlRepo struct {
	existsFn     func(ctx context.Context, longUrl string) (bool, error)
	selectIDFn   func(ctx context.Context, longUrl string) (string, error)
	insertFn     func(ctx context.Context, longUrl string, identifier string) error
	selectLongFn func(ctx context.Context, identifier string) (string, error)
}

func (f *fakeUrlRepo) ExistsLongUrl(ctx context.Context, longUrl string) (bool, error) {
	if f.existsFn != nil {
		return f.existsFn(ctx, longUrl)
	}
	return false, nil
}

func (f *fakeUrlRepo) SelectIdentifierFromLongUrl(ctx context.Context, longUrl string) (string, error) {
	if f.selectIDFn != nil {
		return f.selectIDFn(ctx, longUrl)
	}
	return "", nil
}

func (f *fakeUrlRepo) InsertUrl(ctx context.Context, longUrl string, identifier string) error {
	if f.insertFn != nil {
		return f.insertFn(ctx, longUrl, identifier)
	}
	return nil
}

func (f *fakeUrlRepo) SelectLongUrlFromIdentifier(ctx context.Context, identifier string) (string, error) {
	if f.selectLongFn != nil {
		return f.selectLongFn(ctx, identifier)
	}
	return "", nil
}

func TestAddUrl(t *testing.T) {
	t.Run("returns existing short url when long url already exists", func(t *testing.T) {
		svc, repo := newTestService(t)
		longURL := "https://example.com/existing"
		identifier := "abc12345"
		repo.StoreUrl(longURL, identifier)

		shortURL, err := svc.AddUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := testBaseURL + "/s/" + identifier
		if shortURL != want {
			t.Fatalf("expected short url %q, got %q", want, shortURL)
		}
	})

	t.Run("creates and stores a new short url when long url does not exist", func(t *testing.T) {
		svc, repo := newTestService(t)
		longURL := "https://example.com/new"

		shortURL, err := svc.AddUrl(context.Background(), longURL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		prefix := testBaseURL + "/s/"
		if !strings.HasPrefix(shortURL, prefix) {
			t.Fatalf("expected short url to start with %q, got %q", prefix, shortURL)
		}

		identifier := strings.TrimPrefix(shortURL, prefix)
		if len(identifier) != 8 {
			t.Fatalf("expected identifier length 8, got %d (%q)", len(identifier), identifier)
		}

		storedLongURL, err := repo.SelectLongUrlFromIdentifier(context.Background(), identifier)
		if err != nil {
			t.Fatalf("unexpected error looking up stored url: %v", err)
		}
		if storedLongURL != longURL {
			t.Fatalf("expected stored long url %q, got %q", longURL, storedLongURL)
		}
	})

	t.Run("returns error when checking existence fails", func(t *testing.T) {
		dbErr := errors.New("db unavailable")
		svc := service.NewUrlService(&fakeUrlRepo{
			existsFn: func(ctx context.Context, longUrl string) (bool, error) {
				return false, dbErr
			},
		}, testBaseURL, slog.New(slog.DiscardHandler))

		shortURL, err := svc.AddUrl(context.Background(), "https://example.com")
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if shortURL != "" {
			t.Fatalf("expected empty short url on error, got %q", shortURL)
		}
	})

	t.Run("returns error when fetching identifier for existing long url fails", func(t *testing.T) {
		dbErr := errors.New("db unavailable")
		svc := service.NewUrlService(&fakeUrlRepo{
			existsFn: func(ctx context.Context, longUrl string) (bool, error) {
				return true, nil
			},
			selectIDFn: func(ctx context.Context, longUrl string) (string, error) {
				return "", dbErr
			},
		}, testBaseURL, slog.New(slog.DiscardHandler))

		shortURL, err := svc.AddUrl(context.Background(), "https://example.com")
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if shortURL != "" {
			t.Fatalf("expected empty short url on error, got %q", shortURL)
		}
	})

	t.Run("returns error when inserting new url fails", func(t *testing.T) {
		dbErr := errors.New("insert failed")
		svc := service.NewUrlService(&fakeUrlRepo{
			existsFn: func(ctx context.Context, longUrl string) (bool, error) {
				return false, nil
			},
			insertFn: func(ctx context.Context, longUrl string, identifier string) error {
				return dbErr
			},
		}, testBaseURL, slog.New(slog.DiscardHandler))

		shortURL, err := svc.AddUrl(context.Background(), "https://example.com")
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if shortURL != "" {
			t.Fatalf("expected empty short url on error, got %q", shortURL)
		}
	})
}

func TestGetLongUrl(t *testing.T) {
	t.Run("returns long url when identifier exists", func(t *testing.T) {
		svc, repo := newTestService(t)
		longURL := "https://example.com/long"
		identifier := "abc12345"
		repo.StoreUrl(longURL, identifier)

		got, err := svc.GetLongUrl(context.Background(), identifier)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != longURL {
			t.Fatalf("expected long url %q, got %q", longURL, got)
		}
	})

	t.Run("returns ErrUrlNotFound when identifier does not exist", func(t *testing.T) {
		svc, _ := newTestService(t)

		got, err := svc.GetLongUrl(context.Background(), "missing1")
		if !errors.Is(err, apperrors.ErrUrlNotFound) {
			t.Fatalf("expected ErrUrlNotFound, got %v", err)
		}
		if got != "" {
			t.Fatalf("expected empty long url, got %q", got)
		}
	})

	t.Run("returns error when repository lookup fails", func(t *testing.T) {
		dbErr := errors.New("db unavailable")
		svc := service.NewUrlService(&fakeUrlRepo{
			selectLongFn: func(ctx context.Context, identifier string) (string, error) {
				return "", dbErr
			},
		}, testBaseURL, slog.New(slog.DiscardHandler))

		got, err := svc.GetLongUrl(context.Background(), "abc12345")
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if errors.Is(err, apperrors.ErrUrlNotFound) {
			t.Fatalf("expected non-not-found error, got ErrUrlNotFound")
		}
		if got != "" {
			t.Fatalf("expected empty long url on error, got %q", got)
		}
	})
}
