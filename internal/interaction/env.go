package interaction

import (
	"fmt"
	"strings"
)

// ParseBoolEnv strictly parses a boolean environment variable while preserving
// the distinction between an unset variable and an explicitly false value.
func ParseBoolEnv(lookup func(string) (string, bool), name string) (value bool, set bool, err error) {
	raw, set := lookup(name)
	if !set {
		return false, false, nil
	}

	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "0", "false", "no", "off":
		return false, true, nil
	case "1", "true", "yes", "on":
		return true, true, nil
	default:
		return false, true, fmt.Errorf("invalid boolean value for %s: %q", name, raw)
	}
}
