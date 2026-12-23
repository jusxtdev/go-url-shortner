package service

import (
	"context"
	"fmt"
	"log/slog"
	u "net/url"

	"github.com/jusxtdev/go-url-shortner/internal/apperrors"
	"github.com/jusxtdev/go-url-shortner/internal/shortid"
)

type UrlRepository interface {
	ExistsLongUrl(ctx context.Context, longUrl string) (bool, error)
	SelectIdentifierFromLongUrl(ctx context.Context, longUrl string) (string, error)
	InsertUrl(ctx context.Context, longUrl string, identifier string) error
	SelectLongUrlFromIdentifier(ctx context.Context, identifier string) (string, error)
}

type UrlService struct {
	UrlRepo UrlRepository
	BaseUrl string
	Logger  *slog.Logger
}

func NewUrlService(urlRepo UrlRepository, baseUrl string, logger *slog.Logger) *UrlService {
	slog.Debug("creating url service", "base_url", baseUrl)
	return &UrlService{
		UrlRepo: urlRepo,
		BaseUrl: baseUrl,
		Logger:  logger,
	}
}

func (s *UrlService) AddUrl(ctx context.Context, longUrl string) (string, error) {
	const op = "add_url"
	s.Logger.Debug("creating short url", "operation", op)

	// check if long url exists
	exists, err := s.UrlRepo.ExistsLongUrl(ctx, longUrl)
	if err != nil {
		s.Logger.Error("checking long url existence failed", "operation", op, "error", err)
		return "", fmt.Errorf("checking long url existence: %w", err)
	}
	if exists {
		// respond with existing short url
		identifier, err := s.UrlRepo.SelectIdentifierFromLongUrl(ctx, longUrl)
		if err != nil {
			s.Logger.Error("fetching existing identifier failed", "operation", op, "error", err)
			return "", fmt.Errorf("fetching existing identifier: %w", err)
		}

		s.Logger.Info("reused existing short url", "operation", op, "identifier", identifier)
		return shortid.GetUrlFromShortID(s.BaseUrl, identifier), nil
	}

	// generate new identifier
	identifier, err := shortid.GenerateShortID(8)
	if err != nil {
		s.Logger.Error("generating short id failed", "operation", op, "error", err)
		return "", fmt.Errorf("generating short id: %w", err)
	}

	// store long_url and it's identifier
	if err := s.UrlRepo.InsertUrl(ctx, longUrl, identifier); err != nil {
		s.Logger.Error("inserting url failed", "operation", op, "identifier", identifier, "error", err)
		return "", fmt.Errorf("inserting url: %w", err)
	}

	s.Logger.Info("created short url", "operation", op, "identifier", identifier)
	return shortid.GetUrlFromShortID(s.BaseUrl, identifier), nil
}

func (s *UrlService) GetLongUrl(ctx context.Context, identifier string) (string, error) {
	const op = "get_long_url"

	longUrl, err := s.UrlRepo.SelectLongUrlFromIdentifier(ctx, identifier)
	if err != nil {
		s.Logger.Error("looking up long url failed", "operation", op, "identifier", identifier, "error", err)
		return "", fmt.Errorf("looking up long url: %w", err)
	}
	if longUrl == "" {
		s.Logger.Debug("short url not found", "operation", op, "identifier", identifier)
		return "", apperrors.ErrUrlNotFound
	}

	s.Logger.Debug("resolved short url", "operation", op, "identifier", identifier)
	return longUrl, nil
}

func (s *UrlService) IsValidUrl(url string) bool {
	if url == "" {
		return false
	}

	_, err := u.ParseRequestURI(url)
	if err != nil {
		return false
	}

	u, err := u.Parse(url)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	return true
}
