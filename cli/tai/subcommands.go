package main

import (
	"context"

	"wilderzone.org/tai/internal/protocol"
)

// subcommand is one of the actions that the CLI can perform.
type subcommand struct {
	name        string
	run         func(ctx context.Context, console *Console, arguments arguments) error
	needsPath   bool // Requires a valid absolute installation path.
	needsRepo   bool // Requires a valid repository URL (defaulted when empty).
	needsName   bool // Requires a valid asset name.
	pathOrRepo  bool // Requires either a path or a repo (overrides the requirements above).
	// Logged if it's cancelled part-way through, instead of INTERRUPTED. It names the subcommand
	// that picks up where this one left off, so an interrupted run is never a dead end.
	interrupted protocol.Line
}

var SUBCOMMANDS = []subcommand{
	{name: "asset",         run: GenerateAssetFile,    needsPath: true, needsName: true},
	{name: "manifest",      run: GenerateManifestFile, needsPath: true},
	{name: "list",          run: List,                 pathOrRepo: true},
	{name: "check",         run: Check,                needsPath: true},
	{name: "check-repo",    run: CheckRepo,            needsRepo: true},
	{name: "check-updates", run: CheckUpdates,         needsPath: true, needsRepo: true},
	{name: "install",       run: Install,              needsPath: true, needsRepo: true, interrupted: protocol.INSTALL_INTERRUPTED},
	{name: "verify",        run: Verify,               needsPath: true, needsRepo: true, interrupted: protocol.VERIFY_INTERRUPTED},
	{name: "version",       run: Version},
	{name: "update",        run: Update,               needsPath: true, needsRepo: true, interrupted: protocol.UPDATE_INTERRUPTED},
	{name: "uninstall",     run: Uninstall,            needsPath: true, interrupted: protocol.UNINSTALL_INTERRUPTED},
}
