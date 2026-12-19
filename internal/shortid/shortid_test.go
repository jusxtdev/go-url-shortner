package shortid_test

import (
	"strings"
	"testing"

	"github.com/jusxtdev/go-url-shortner/internal/shortid"
)

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func TestGenerateShortID(t *testing.T) {
	t.Run("returns id with requested length", func(t *testing.T) {
		length := 8

		id, err := shortid.GenerateShortID(length)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(id) != length {
			t.Fatalf("expected length %d, got %d (%q)", length, len(id), id)
		}
	})

	t.Run("returns id containing only base62 characters", func(t *testing.T) {
		id, err := shortid.GenerateShortID(32)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		for i, c := range id {
			if !strings.ContainsRune(base62Chars, c) {
				t.Fatalf("invalid character %q at index %d in %q", c, i, id)
			}
		}
	})

	t.Run("returns empty string when length is zero", func(t *testing.T) {
		id, err := shortid.GenerateShortID(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "" {
			t.Fatalf("expected empty string, got %q", id)
		}
	})

	t.Run("generates different ids across calls", func(t *testing.T) {
		id1, err := shortid.GenerateShortID(8)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		id2, err := shortid.GenerateShortID(8)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Extremely unlikely to collide for 8 base62 chars; this asserts the function is not constant.
		if id1 == id2 {
			t.Fatalf("expected different ids across calls, got same value %q", id1)
		}
	})
}

func TestGetUrlFromShortID(t *testing.T) {
	t.Run("builds short url using base url and /s/ prefix", func(t *testing.T) {
		got := shortid.GetUrlFromShortID("http://localhost:8080", "abc12345")
		want := "http://localhost:8080/s/abc12345"

		if got != want {
			t.Fatalf("expected %q, got %q", want, got)
		}
	})

	t.Run("preserves base url as provided", func(t *testing.T) {
		got := shortid.GetUrlFromShortID("https://sho.rt", "A1b2C3d4")
		want := "https://sho.rt/s/A1b2C3d4"

		if got != want {
			t.Fatalf("expected %q, got %q", want, got)
		}
	})
}
