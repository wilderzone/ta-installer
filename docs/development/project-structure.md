---
order: 1
---

# Project Structure

TAI is built from a [single Git repository](https://github.com/wilderzone/ta-installer), with one subdirectory for each component.

| Component              | Directory        | Languages     | Description                                                                                              |
| :--------------------- | :--------------- | :------------ | :------------------------------------------------------------------------------------------------------- |
| Documentation          | `/docs`          | Markdown      | The content for this documentation website.                                                              |
| CLI                    | `/cli/tai`       | Go            | TAI CLI, as is built to `tai-cli.exe` (Windows) & `tai-cli` (Linux).                                     |
| Shared Go libraries    | `/cli/internal`  | Go            | Code shared by the CLI and the installation utilities, separated into dedicated libraries.               |
| Installation utilities | `/cli/utilities` | Go            | Runtime installation utilities, as built to `verify.exe`, `uninstall.exe`, etc.                          |
| GUI                    | `/gui`           | Rust, TS, Vue | TAI GUI, as is built to `ta-installer-windows.exe` (Windows) & `ta-installer-linux.run` (Linux).         |

All of the Go code belongs to a single Go module, defined by `go.mod` in the `/cli` directory. When run from there, commands such as `go test ./...` cover the CLI, the shared libraries, and the installation utilities.

Config values for the CLI and installation utilities are kept in `/cli/internal/config`.
