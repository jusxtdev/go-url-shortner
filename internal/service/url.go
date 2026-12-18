package service

import (
	"context"
	"fmt"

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
}

func NewUrlService(urlRepo UrlRepository, baseUrl string) *UrlService {
	return &UrlService{
		UrlRepo: urlRepo,
		BaseUrl: baseUrl,
	}
}

func (s *UrlService) AddUrl(ctx context.Context, longUrl string) (string, error) {
	// check if long url exists
	exists, err := s.UrlRepo.ExistsLongUrl(ctx, longUrl)
	if err != nil {
		return "", fmt.Errorf("internal server error : %v", err)
	}
	if exists {
		// respond with existing short url
		identifier, err := s.UrlRepo.SelectIdentifierFromLongUrl(ctx, longUrl)
		if err != nil {
			return "", fmt.Errorf("internal server error : %v", err)
		}

		shortUrl := shortid.GetUrlFromShortID(s.BaseUrl, identifier)
		return shortUrl, nil
	}

	// generate new identifier
	identifier, err := shortid.GenerateShortID(8)
	if err != nil {
		return "", fmt.Errorf("internal server error : %v", err)
	}

	// store long_url and it's identifier
	err = s.UrlRepo.InsertUrl(ctx, longUrl, identifier)
	if err != nil {
		return "", fmt.Errorf("internal server error : %v", err)
	}

	shortUrl := shortid.GetUrlFromShortID(s.BaseUrl, identifier)
	return shortUrl, nil
}

func (s *UrlService) GetLongUrl(ctx context.Context, identifier string) (string, error) {
	longUrl, err := s.UrlRepo.SelectLongUrlFromIdentifier(ctx, identifier)
	if err != nil {
		return "", fmt.Errorf("internal server error : %v", err)
	}
	if longUrl == "" {
		return "", apperrors.ErrUrlNotFound
	}
	return longUrl, nil
}
