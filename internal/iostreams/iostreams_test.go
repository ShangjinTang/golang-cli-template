package iostreams

import "testing"

func TestCapabilities(t *testing.T) {
	tests := map[string]struct {
		stdin, stdout, force, noPrompt bool
		wantTerminal, wantColor        bool
	}{
		"terminal stdout":        {stdin: true, stdout: true, wantTerminal: true, wantColor: true},
		"piped stdout":           {stdin: true, stdout: false, wantTerminal: false, wantColor: false},
		"forced terminal output": {stdin: true, stdout: false, force: true, wantTerminal: true, wantColor: true},
		"color disabled":         {stdin: true, stdout: true, noPrompt: true, wantTerminal: true, wantColor: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			streams := Test().IO
			streams.StdinIsTTY = func() bool { return tt.stdin }
			streams.StdoutIsTTY = func() bool { return tt.stdout }
			streams.ForceTerminalOutput = tt.force
			streams.ColorDisabled = tt.noPrompt

			if got := streams.IsTerminalOutput(); got != tt.wantTerminal {
				t.Errorf("IsTerminalOutput() = %v, want %v", got, tt.wantTerminal)
			}
			if got := streams.ColorEnabled(); got != tt.wantColor {
				t.Errorf("ColorEnabled() = %v, want %v", got, tt.wantColor)
			}
		})
	}
}
