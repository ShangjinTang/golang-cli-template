package cmdutil

import "testing"

func TestResolveStringPrecedence(t *testing.T) {
	tests := map[string]struct {
		candidates StringCandidates
		source     ValueSource
	}{
		"flag":           {StringCandidates{Flag: OptionalString{Value: "flag", Set: true}, Environment: OptionalString{Value: "env", Set: true}}, SourceFlag},
		"environment":    {StringCandidates{Environment: OptionalString{Value: "env", Set: true}, Context: OptionalString{Value: "context", Set: true}}, SourceEnvironment},
		"context":        {StringCandidates{Context: OptionalString{Value: "context", Set: true}, ConfigDefault: OptionalString{Value: "config", Set: true}}, SourceContext},
		"config":         {StringCandidates{ConfigDefault: OptionalString{Value: "config", Set: true}}, SourceConfigDefault},
		"builtin":        {StringCandidates{Builtin: "default"}, SourceBuiltin},
		"explicit empty": {StringCandidates{Flag: OptionalString{Value: "", Set: true}, Environment: OptionalString{Value: "env", Set: true}}, SourceFlag},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := ResolveString(tt.candidates); got.Source != tt.source {
				t.Errorf("source = %q, want %q", got.Source, tt.source)
			}
		})
	}
}
