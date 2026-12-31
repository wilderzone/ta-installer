package main

import "wilderzone.org/tai/internal/protocol"

// reportOutcome sums up a batch of work, given how much of it failed.
func reportOutcome(console *Console, failed int, total int, success protocol.Line, partial protocol.Line, failure protocol.Line) {
	switch failed {
		case 0:
			console.Log(success)

		case total:
			console.Report(failure)

		default:
			console.Report(partial)
	}
}
