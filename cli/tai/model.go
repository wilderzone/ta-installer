package main

import (
	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/console"
)

// The CLI works in terms of the asset model defined in the assets package. These aliases
// let the rest of package main use the core types unqualified, while the behaviour over
// them lives in - and is unit-tested in - the assets package.
type (
	Asset      = assets.Asset
	File       = assets.File
	Manifest   = assets.Manifest
	FileResult = assets.FileResult
)

// These have a name of their own so that a variable can be called "console" without hiding the package.
type (
	Console   = console.Console
	Progress  = console.Progress
	UserError = console.UserError
)
