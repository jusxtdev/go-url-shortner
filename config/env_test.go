package config_test

import (
	"testing"

	"github.com/jusxtdev/go-url-shortner/config"
)

func TestEnvShortURLBase(t *testing.T) {
	tests := []struct {
		name string
		env  config.Env
		want string
	}{
		{
			name: "development uses BASE_URL",
			env: config.Env{
				MODE:         config.ModeDevelopment,
				BASE_URL:     "http://localhost:8080",
				DEPLOYED_URL: "https://sho.rt",
			},
			want: "http://localhost:8080",
		},
		{
			name: "production uses DEPLOYED_URL",
			env: config.Env{
				MODE:         config.ModeProduction,
				BASE_URL:     "http://localhost:8080",
				DEPLOYED_URL: "https://sho.rt",
			},
			want: "https://sho.rt",
		},
		{
			name: "unset mode defaults to BASE_URL",
			env: config.Env{
				BASE_URL:     "http://localhost:8080",
				DEPLOYED_URL: "https://sho.rt",
			},
			want: "http://localhost:8080",
		},
		{
			name: "mode is case insensitive and whitespace tolerant",
			env: config.Env{
				MODE:         " Production ",
				BASE_URL:     "http://localhost:8080",
				DEPLOYED_URL: "https://sho.rt",
			},
			want: "https://sho.rt",
		},
		{
			name: "unknown mode falls back to BASE_URL",
			env: config.Env{
				MODE:         "staging",
				BASE_URL:     "http://localhost:8080",
				DEPLOYED_URL: "https://sho.rt",
			},
			want: "http://localhost:8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.env.ShortURLBase(); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
