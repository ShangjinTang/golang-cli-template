package app

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
)

func TestExitCode(t *testing.T) {
	tests := map[string]struct {
		err      error
		signaled bool
		want     int
	}{
		"success":               {want: 0},
		"usage":                 {err: cmdutil.NewUsageError(errors.New("bad flag")), want: 2},
		"general":               {err: errors.New("failed"), want: 1},
		"signal cancellation":   {err: context.Canceled, signaled: true, want: 130},
		"internal cancellation": {err: context.Canceled, want: 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := exitCode(tt.err, tt.signaled); got != tt.want {
				t.Errorf("exitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunWritesErrorOnceToStderr(t *testing.T) {
	streams := iostreams.Test()
	code := Run(context.Background(), RunOptions{
		Args:      []string{"--unknown"},
		IOStreams: streams.IO,
		LookupEnv: func(string) (string, bool) { return "", false },
	})

	if code != 2 {
		t.Errorf("Run() code = %d, want 2", code)
	}
	if got := streams.Stderr.String(); got == "" || bytes.Count([]byte(got), []byte("error:")) != 1 {
		t.Errorf("stderr = %q, want exactly one error", got)
	}
	if got := streams.Stdout.String(); got != "" {
		t.Errorf("stdout = %q, want empty", got)
	}
}
