package main

import "context"

// Windows runs the game directly, so it has no compatibility layer to look after.

// preflight reports anything about this machine that would stop the game running, before
// TAI commits to a multi-gigabyte download.
//
// Returns true if the preflight check was successful.
func preflight(console *Console) bool {
	return true
}

// verifyRuntime installs DirectX 9 if it's missing (eg, if the install was interrupted), since the
// game may not start without it.
func verifyRuntime(ctx context.Context, console *Console, arguments arguments) error {
	err := prerequisites(ctx, console, arguments)
	if cancelled := ctx.Err(); cancelled != nil {
		return cancelled
	}
	if err != nil {
		return userErrorOr(err, "DirectX 9 couldn't be installed. The game may not start until DirectX 9 is present.")
	}
	return nil
}
