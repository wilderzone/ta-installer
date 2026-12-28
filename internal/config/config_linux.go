package config

const CLI_NAME = "tai-cli"

// The compatibility runtime lives inside the installation, so that uninstalling the game
// is still "remove one directory" and so that each installation pins the runtime it was
// tested against. What it takes to *run* the game through it belongs to the play utility;
// the installer only puts it there and keeps it healthy.
const RUNTIME_DIRECTORY = "Runtime"
