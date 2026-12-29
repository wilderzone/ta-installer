package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"wilderzone.org/tai/internal/config"
)

var methods = [...]string{
	"asset",
	"manifest",
	"list",
	"check",
	"check-repo",
	"check-updates",
	"install",
	"verify",
	"version",
	"update",
	"uninstall",
}

// commandSpec describes which arguments a subcommand requires.
type commandSpec struct {
	needsPath  bool // Requires a valid absolute installation path.
	needsRepo  bool // Requires a valid repository URL (defaulted when empty).
	needsName  bool // Requires a valid asset name.
	pathOrRepo bool // Requires either a path or a repo (overrides the flags above).
}

var commands = map[string]commandSpec{
	"asset":         {needsPath: true, needsName: true},
	"manifest":      {needsPath: true},
	"list":          {pathOrRepo: true},
	"check":         {needsPath: true},
	"check-repo":    {needsRepo: true},
	"check-updates": {needsPath: true, needsRepo: true},
	"install":       {needsPath: true, needsRepo: true},
	"verify":        {needsPath: true, needsRepo: true},
	"version":       {},
	"update":        {needsPath: true, needsRepo: true},
	"uninstall":     {needsPath: true},
}

// Guard against `methods` and `commands` drifting out of sync.
func init() {
	if len(methods) != len(commands) {
		panic("methods and commands are out of sync")
	}
	for _, method := range methods {
		if _, ok := commands[method]; !ok {
			panic("missing command spec for subcommand: " + method)
		}
	}
}

type arguments struct {
	method         string
	path           string
	repo           string
	name           string
	include        []string
	exclude        []string
	remove         []string
	keep           []string
	// Also remove the game's settings, which are kept outside the installation on Windows.
	removeSettings bool
	shortcuts      bool
	progress       bool
	machine        bool
	silent         bool
	verbose        bool
	yes            bool
	// Stop where the drive may not have room for the downloads, rather than asking whether
	// to go ahead. See stoppedShort.
	stopIfShort    bool
	// Colour the output, even when the output device isn't a terminal.
	colour         bool
}

// Write a usage summary to the given writer.
func usage(w io.Writer) {
	fmt.Fprint(w, "\nUsage: tai <subcommand> [options] [flags]\n\n")
	fmt.Fprintf(w, "Subcommands:\n  %s\n", strings.Join(methods[:], ", "))
	fmt.Fprint(w, "\nOptions:\n")
	fmt.Fprint(w, "  --path=<path>            The installation directory.\n")
	fmt.Fprint(w, "  --repo=<url>             The repository URL to download from.\n")
	fmt.Fprint(w, "  --shortcuts=true|false   Create desktop shortcuts for the game (when installing). Applications Menu and Start Menu shortcuts are always created.\n")
	fmt.Fprint(w, "  --include=<a,b,...>      Install/list only these assets (by type or name).\n")
	fmt.Fprint(w, "  --exclude=<a,b,...>      Install/list everything except these assets (by type or name).\n")
	fmt.Fprint(w, "  --remove=<a,b,...>       Uninstall only these assets (by type or name).\n")
	fmt.Fprint(w, "  --keep=<a,b,...>         Uninstall everything except these assets (by type or name).\n")
	fmt.Fprint(w, "  --name=<name>            Name the generated asset (when using the \"asset\" subcommand).\n")
	fmt.Fprint(w, "  --remove-settings        Also remove the game's settings and logs from \"Documents\\My Games\" (Windows only). Can't be combined with --remove or --keep.\n")
	fmt.Fprint(w, "  --stop-if-short          Stop before downloading if there may not be enough free space, even with -y.\n")
	fmt.Fprint(w, "\nFlags:\n")
	fmt.Fprint(w, "  -c                       Colour the output, even when it's piped, redirected, or NO_COLOR is set.\n")
	fmt.Fprint(w, "  -m                       Output machine-readable JSON.\n")
	fmt.Fprint(w, "  -p                       Output download progress updates in JSON.\n")
	fmt.Fprint(w, "  -s                       Suppress all output.\n")
	fmt.Fprint(w, "  -v                       Enable verbose logging.\n")
	fmt.Fprint(w, "  -y                       Skip confirmation prompts.\n")
}

// parseList splits a comma-separated flag value into trimmed, non-empty terms.
// TrimSpace only trims the ends of each term, so an asset name with internal
// spaces (e.g. "Arx Novena") is preserved.
func parseList(value string) []string {
	terms := strings.Split(value, ",")
	for i := range terms {
		terms[i] = strings.TrimSpace(terms[i])
	}
	return slices.DeleteFunc(terms, func(term string) bool {
		return term == ""
	})
}

func getArguments() (arguments, error) {
	args := arguments{}

	// The subcommand must be the first argument.
	if len(os.Args) < 2 {
		return args, errors.New("No subcommand provided.")
	}
	args.method = os.Args[1]
	if !slices.Contains(methods[:], args.method) {
		return args, fmt.Errorf("Unknown subcommand %q.", args.method)
	}

	// Parse the remaining flags. Repeated flags take their last occurrence.
	fs := flag.NewFlagSet(args.method, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // Errors are surfaced to the caller instead.
	fs.StringVar(&args.path, "path", "", "")
	fs.StringVar(&args.repo, "repo", "", "")
	fs.StringVar(&args.name, "name", "", "")
	fs.BoolVar(&args.shortcuts, "shortcuts", true, "")
	fs.BoolVar(&args.colour, "c", false, "")
	fs.BoolVar(&args.machine, "m", false, "")
	fs.BoolVar(&args.progress, "p", false, "")
	fs.BoolVar(&args.silent, "s", false, "")
	fs.BoolVar(&args.verbose, "v", false, "")
	fs.BoolVar(&args.yes, "y", false, "")
	fs.BoolVar(&args.stopIfShort, "stop-if-short", false, "")
	fs.BoolVar(&args.removeSettings, "remove-settings", false, "")
	fs.Func("include", "", func(value string) error {
		args.include = parseList(value)
		return nil
	})
	fs.Func("exclude", "", func(value string) error {
		args.exclude = parseList(value)
		return nil
	})
	fs.Func("remove", "", func(value string) error {
		args.remove = parseList(value)
		return nil
	})
	fs.Func("keep", "", func(value string) error {
		args.keep = parseList(value)
		return nil
	})

	err := fs.Parse(os.Args[2:])
	if err != nil {
		// `-h`/`--help` is not a failure: print usage and exit cleanly.
		if errors.Is(err, flag.ErrHelp) {
			usage(os.Stdout)
			os.Exit(0)
		}
		return args, err
	}

	// Reject stray positional arguments (e.g. `tai install extrajunk`).
	if fs.NArg() > 0 {
		return args, fmt.Errorf("Unexpected argument %q.", fs.Arg(0))
	}

	// Silent mode can't answer prompts, so it implies -y.
	if args.silent {
		args.yes = true
	}

	return args, nil
}

// evaluateSymlinks returns the path name after the evaluation of any symbolic links. Trailing nonexistent directories are included in the returned path.
func evaluateSymlinks(path string) (string, error) {
	// Use `strings.Split()` and `strings.Join()` instead of filepath operations, to maintain control of the raw path transformation.
	separator := string(filepath.Separator)
	cleanPath := filepath.Clean(path)
	segments := strings.Split(cleanPath, separator)
	canonicalPath := segments[0]
	for index, segment := range segments[1:] {
		testPath := canonicalPath + separator + segment
		evaluatedPath, errEval := filepath.EvalSymlinks(testPath)

		if errEval == nil {
			canonicalPath = evaluatedPath
			continue
		}

		if errors.Is(errEval, os.ErrNotExist) {
			_, errLstat := os.Lstat(testPath)
			// The segment doesn't exist at all.
			if errors.Is(errLstat, os.ErrNotExist) {
				remainder := strings.Join(segments[index + 1:], separator)
				return canonicalPath + separator + remainder, nil
			}
			// The segment is a broken symlink.
			return "", fmt.Errorf("evaluate symlinks: %s: broken symlink", testPath)
		} else {
			return "", fmt.Errorf("evaluate symlinks: %w", errEval)
		}
	}
	return filepath.Clean(canonicalPath), nil
}

// Validate that `path` is a valid path for the current OS, and normalize it.
func validatePath(path string) (string, error) {
	if len(path) == 0 {
		return "", fmt.Errorf("The provided path %q is invalid.", path)
	}
	cleanPath := filepath.Clean(path)
	absolutePath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", fmt.Errorf("The provided path %q is invalid.", path)
	}
	canonicalPath, err := evaluateSymlinks(absolutePath)
	if err != nil {
		return "", fmt.Errorf("The provided path %q is invalid.", path)
	}
	return canonicalPath, nil
}

// Validate a command that accepts either an installation path or a repo URL.
func validatePathOrRepo(arguments *arguments) error {
	path, errPath := validatePath(arguments.path)
	if errPath == nil {
		arguments.path = path
		return nil
	}
	_, errRepo := url.ParseRequestURI(arguments.repo)
	if errRepo == nil {
		return nil
	}
	if len(arguments.path) != 0 {
		return errPath
	} else if len(arguments.repo) != 0 {
		return fmt.Errorf("The provided repo URL %q is not valid.", arguments.repo)
	} else {
		return errors.New("Provide an installation path or repository URL to list package contents.")
	}
}

func validateArguments(arguments *arguments) error {
	spec := commands[arguments.method]

	// Some commands accept either a path or a repo (e.g. `list`).
	if spec.pathOrRepo {
		return validatePathOrRepo(arguments)
	}

	// Path.
	if spec.needsPath {
		path, err := validatePath(arguments.path)
		if err != nil {
			return err
		}
		arguments.path = path
	}

	// Repo.
	if spec.needsRepo {
		if len(arguments.repo) == 0 {
			arguments.repo = config.DEFAULT_REPO
		}
		_, err := url.ParseRequestURI(arguments.repo)
		if err != nil {
			return errors.New("The provided repository URL is not valid.")
		}
	}

	// Name.
	if spec.needsName {
		match, _ := regexp.MatchString("^[a-zA-Z0-9_]+$", arguments.name)
		if !match {
			return errors.New("The provided asset name is not valid. Please use only letters, numbers, and underscores.")
		}
	}

	return nil
}
