package mocks

import (
	"context"
)

type MockUrlRepo struct {
	urls map[string]string // long_url -> short_url
}

func NewMockUrlRepo() *MockUrlRepo {
	return &MockUrlRepo{
		urls: make(map[string]string),
	}
}

func (m *MockUrlRepo) ExistsLongUrl(ctx context.Context, longUrl string) (bool, error) {
	_, ok := m.urls[longUrl]
	return ok, nil
}

func (m *MockUrlRepo) SelectIdentifierFromLongUrl(ctx context.Context, longUrl string) (string, error) {
	identifier, ok := m.urls[longUrl]
	if !ok {
		return "", nil
	}
	return identifier, nil
}

func (m *MockUrlRepo) InsertUrl(ctx context.Context, longUrl string, identifier string) error {
	m.urls[longUrl] = identifier
	return nil
}

func (m *MockUrlRepo) SelectLongUrlFromIdentifier(ctx context.Context, identifier string) (string, error) {
	for longUrl, id := range m.urls {
		if id == identifier {
			return longUrl, nil
		}
	}
	return "", nil
}

/* Functions which are not part of the original UrlRepository interface and used only for testing */
func (m *MockUrlRepo) StoreUrl(longUrl string, identifier string) {
	m.urls[longUrl] = identifier
}
