// Package interaction determines whether a command may prompt the user.
package interaction

import "github.com/ShangjinTang/golang-cli-template/internal/iostreams"

// Interaction holds the prompt policy for one command execution.
type Interaction struct {
	IO *iostreams.IOStreams

	NoPromptFromFlag bool
	NoPromptFromEnv  bool
}

// PromptDisabled reports whether an explicit policy forbids prompting.
func (i *Interaction) PromptDisabled() bool {
	return i != nil && (i.NoPromptFromFlag || i.NoPromptFromEnv)
}

// CanPrompt reports whether both policy and physical terminals permit prompts.
func (i *Interaction) CanPrompt() bool {
	return i != nil && !i.PromptDisabled() && i.IO != nil && i.IO.IsStdinTTY() && i.IO.IsStdoutTTY()
}
