package interaction

import (
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
)

func TestCanPrompt(t *testing.T) {
	tests := map[string]struct {
		stdin, stdout, flag, env, want bool
	}{
		"eligible":      {stdin: true, stdout: true, want: true},
		"stdin pipe":    {stdout: true, want: false},
		"stdout file":   {stdin: true, want: false},
		"flag disables": {stdin: true, stdout: true, flag: true, want: false},
		"env disables":  {stdin: true, stdout: true, env: true, want: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			streams := iostreams.Test().IO
			streams.StdinIsTTY = func() bool { return tt.stdin }
			streams.StdoutIsTTY = func() bool { return tt.stdout }
			interaction := &Interaction{IO: streams, NoPromptFromFlag: tt.flag, NoPromptFromEnv: tt.env}
			if got := interaction.CanPrompt(); got != tt.want {
				t.Errorf("CanPrompt() = %v, want %v", got, tt.want)
			}
		})
	}
}
