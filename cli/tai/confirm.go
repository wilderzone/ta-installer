package main

import "wilderzone.org/tai/internal/protocol"

// confirm asks whether to proceed, unless -y was passed.
func confirm(console *Console, arguments arguments) bool {
	return arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
}
