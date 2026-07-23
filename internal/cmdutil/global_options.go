package cmdutil

// GlobalOptions stores raw global flag values for one command execution.
type GlobalOptions struct {
	NoPrompt       bool
	LogLevel       string
	Config         string
	ConfigFlagSet  bool
	Context        string
	ContextFlagSet bool
}
