package config

import (
	"context"
	"log/slog"
	"testing"
)

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input string
		want  slog.Level
	}{
		{"", slog.LevelInfo},
		{"DEBUG", slog.LevelDebug},
		{"debug", slog.LevelDebug},
		{"INFO", slog.LevelInfo},
		{" warn ", slog.LevelWarn},
		{"WARNING", slog.LevelWarn},
		{"ERROR", slog.LevelError},
		{"unknown", slog.LevelInfo},
	}

	for _, tt := range tests {
		if got := parseLogLevel(tt.input); got != tt.want {
			t.Errorf("parseLogLevel(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestNewLogger(t *testing.T) {
	logger := NewLogger("warn")
	if _, ok := logger.Handler().(*slog.JSONHandler); !ok {
		t.Fatalf("expected *slog.JSONHandler, got %T", logger.Handler())
	}

	ctx := context.Background()
	if logger.Enabled(ctx, slog.LevelInfo) {
		t.Error("INFO should be disabled when LOG_LEVEL=warn")
	}
	if !logger.Enabled(ctx, slog.LevelWarn) {
		t.Error("WARN should be enabled when LOG_LEVEL=warn")
	}
	if !logger.Enabled(ctx, slog.LevelError) {
		t.Error("ERROR should be enabled when LOG_LEVEL=warn")
	}
}
