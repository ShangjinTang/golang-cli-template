package observability

import (
	"log/slog"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]struct {
		input string
		want  slog.Level
		bad   bool
	}{
		"default": {want: slog.LevelWarn},
		"debug":   {input: "debug", want: slog.LevelDebug},
		"info":    {input: "INFO", want: slog.LevelInfo},
		"warn":    {input: "warn", want: slog.LevelWarn},
		"error":   {input: "error", want: slog.LevelError},
		"invalid": {input: "verbose", bad: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ParseLevel(tt.input)
			if (err != nil) != tt.bad || (!tt.bad && got != tt.want) {
				t.Errorf("ParseLevel(%q) = (%v, %v)", tt.input, got, err)
			}
		})
	}
}
