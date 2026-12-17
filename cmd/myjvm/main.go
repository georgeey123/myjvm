package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/georgeey123/myjvm/internal/config"
	"github.com/georgeey123/myjvm/internal/detect"
	"github.com/georgeey123/myjvm/internal/jdk"
	"github.com/georgeey123/myjvm/internal/shell"
)

const (
	exitOK            = 0
	exitNotFound      = 1
	exitConfigMissing = 2
	exitInvalidInput  = 3
	exitInternal      = 10
)

var versionRegex = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) < 1 {
		printUsage(os.Stderr)
		return exitInvalidInput
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return exitOK
	case "init":
		return withNoArgs(cmd, rest, doInit)
	case "list", "ls":
		return withNoArgs(cmd, rest, doList)
	case "use":
		return doUse(rest)
	case "current":
		return withNoArgs(cmd, rest, doCurrent)
	case "doctor":
		return withNoArgs(cmd, rest, doDoctor)
	case "roots":
		return withNoArgs(cmd, rest, doRoots)
	case "shell-init":
		return withNoArgs(cmd, rest, doShellInit)
	default:
		fmt.Fprintf(os.Stderr, "myjvm: unknown command %q\n\n", cmd)
		printUsage(os.Stderr)
		return exitInvalidInput
	}
}

// withNoArgs rejects stray arguments instead of silently ignoring them.
func withNoArgs(cmd string, rest []string, fn func() int) int {
	if len(rest) > 0 {
		if rest[0] == "-h" || rest[0] == "--help" {
			printUsage(os.Stdout)
			return exitOK
		}
		fmt.Fprintf(os.Stderr, "myjvm %s: unexpected argument(s): %v\n", cmd, rest)
		return exitInvalidInput
	}
	return fn()
}

func printUsage(w *os.File) {
	fmt.Fprint(w, `Usage: myjvm <command> [args]

Commands:
  init               Detect JDKs and write ~/.myjvm/config.json
  list               List installed JDKs (highest first, * = active)
  use [<version>]    Switch JDK (uses default_version if omitted)
  current            Show the active JDK
  doctor             Check configuration health
  roots              List JDK root directories being scanned
  shell-init         Print the shell function; add to ~/.zshrc or ~/.bashrc:
                       eval "$(myjvm shell-init)"
  help               Show this help
`)
}

func doInit() int {
	// Keep anything the user already configured (custom roots, default version).
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: existing config unreadable, starting fresh: %v\n", err)
		cfg = &config.Config{}
	}

	currentRoot, err := detect.DetectCurrentJDKRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not detect current JDK: %v\n", err)
	}

	cfg.CommonRoots = config.DefaultCommonRoots()
	cfg.DetectedFromCurrent = currentRoot

	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		return exitInternal
	}

	valid := detect.ValidRoots(mergeRoots(cfg))
	fmt.Printf("Initialized myjvm configuration at %s\n", config.ConfigPath())
	if currentRoot != "" {
		fmt.Printf("Detected current JDK root: %s\n", currentRoot)
	}
	fmt.Printf("Found %d root(s) containing JDKs:\n", len(valid))
	for _, r := range valid {
		fmt.Printf("  %s\n", r)
	}
	return exitOK
}

// loadConfig returns the config, or a non-zero exit code if it's missing/broken.
func loadConfig() (*config.Config, int) {
	if !config.Exists() {
		fmt.Fprintln(os.Stderr, "No config found. Run `myjvm init` first.")
		return nil, exitConfigMissing
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		return nil, exitConfigMissing
	}
	return cfg, exitOK
}

func scan(cfg *config.Config) ([]jdk.JDK, int) {
	jdks, err := jdk.ScanRoots(mergeRoots(cfg))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to scan JDKs: %v\n", err)
		return nil, exitInternal
	}
	return jdks, exitOK
}

func doList() int {
	cfg, code := loadConfig()
	if cfg == nil {
		return code
	}
	jdks, code := scan(cfg)
	if code != exitOK {
		return code
	}
	if len(jdks) == 0 {
		fmt.Fprintln(os.Stderr, "No JDKs found")
		return exitNotFound
	}

	active := activeHome()
	for _, j := range jdks {
		marker := "  "
		if active != "" && samePath(active, j.Path) {
			marker = "* "
		}
		fmt.Printf("%s%-12s %s\n", marker, j.Version.String(), j.Path)
	}
	return exitOK
}

func doUse(args []string) int {
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "Usage: myjvm use <version>")
		return exitInvalidInput
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(os.Stderr, "Usage: myjvm use <version>")
		return exitInvalidInput // non-zero so the shell wrapper never evals help text
	}

	cfg, code := loadConfig()
	if cfg == nil {
		return code
	}

	input := cfg.DefaultVersion
	if len(args) == 1 {
		input = args[0]
	}
	if input == "" {
		fmt.Fprintln(os.Stderr, "Usage: myjvm use <version>")
		return exitInvalidInput
	}
	if !versionRegex.MatchString(input) {
		fmt.Fprintf(os.Stderr, "Invalid version format: %q\n", input)
		return exitInvalidInput
	}

	jdks, code := scan(cfg)
	if code != exitOK {
		return code
	}

	resolved, err := jdk.Resolve(jdks, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "No matching JDK found for %s. Run `myjvm list` to see what's installed.\n", input)
		return exitNotFound
	}

	// Remove every known JDK's bin dir (plus the current JAVA_HOME) from PATH
	// so switching never leaves an old java stacked up in PATH.
	stale := []string{os.Getenv("JAVA_HOME")}
	for _, j := range jdks {
		stale = append(stale, j.Path)
	}
	fmt.Print(shell.GenerateExportsWithPath(resolved.Path, os.Getenv("PATH"), stale))

	if isTerminal(os.Stdout) {
		// Run directly (not via eval): the exports above can't affect the parent shell.
		fmt.Fprintf(os.Stderr, "\n# myjvm only printed the exports. To switch this shell, add\n#   eval \"$(myjvm shell-init)\"\n# to ~/.zshrc or ~/.bashrc, or run: eval \"$(myjvm use %s)\"\n", input)
	} else {
		fmt.Fprintf(os.Stderr, "Using Java %s (%s)\n", resolved.Version.String(), resolved.Path)
	}
	return exitOK
}

func doCurrent() int {
	home, err := detect.DetectCurrentJDKHome()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not detect current JDK: %v\n", err)
		return exitNotFound
	}
	if v, err := jdk.DetectVersion(home); err == nil {
		fmt.Printf("%s (%s)\n", v.String(), home)
	} else {
		fmt.Println(home)
	}
	return exitOK
}

func doDoctor() int {
	issues := 0
	ok := func(f string, a ...any) { fmt.Printf("[OK]    "+f+"\n", a...) }
	bad := func(f string, a ...any) { fmt.Printf("[ERROR] "+f+"\n", a...); issues++ }
	warn := func(f string, a ...any) { fmt.Printf("[WARN]  "+f+"\n", a...) }

	if !config.Exists() {
		bad("Config not found at %s (run `myjvm init`)", config.ConfigPath())
		return exitConfigMissing
	}
	cfg, err := config.Load()
	if err != nil {
		bad("Config load failed: %v", err)
		return exitConfigMissing
	}
	ok("Config: %s", config.ConfigPath())

	for _, r := range cfg.JDKRoots {
		if _, err := os.Stat(r); err != nil {
			bad("Configured root missing: %s", r)
		}
	}

	roots := mergeRoots(cfg)
	if valid := detect.ValidRoots(roots); len(valid) == 0 {
		bad("No root directories containing JDKs found")
	} else {
		ok("%d root(s) contain JDKs", len(valid))
	}

	jdks, _ := jdk.ScanRoots(roots)
	if len(jdks) == 0 {
		bad("No JDKs detected")
	} else {
		ok("%d JDK(s) detected", len(jdks))
	}

	if cfg.DefaultVersion != "" {
		if _, err := jdk.Resolve(jdks, cfg.DefaultVersion); err != nil {
			bad("default_version %q matches no installed JDK", cfg.DefaultVersion)
		}
	}

	if jh := os.Getenv("JAVA_HOME"); jh == "" {
		warn("JAVA_HOME is not set")
	} else if !jdk.IsValidJDK(jh) {
		bad("JAVA_HOME=%s has no executable bin/java", jh)
	} else {
		ok("JAVA_HOME=%s", jh)
	}

	if issues == 0 {
		fmt.Println("All checks passed")
		return exitOK
	}
	return exitNotFound
}

func doRoots() int {
	cfg, code := loadConfig()
	if cfg == nil {
		return code
	}
	for _, r := range mergeRoots(cfg) {
		status := "missing"
		if detect.RootContainsJDK(r) {
			status = "has-jdks"
		} else if _, err := os.Stat(r); err == nil {
			status = "empty"
		}
		fmt.Printf("%-9s %s\n", status, r)
	}
	return exitOK
}

func doShellInit() int {
	fmt.Print(shell.Wrapper())
	return exitOK
}

// mergeRoots returns the effective, de-duplicated roots to scan:
// user roots, the root detected at init, configured common roots and the
// built-in defaults (so new defaults apply without re-running init).
func mergeRoots(cfg *config.Config) []string {
	all := append([]string{}, cfg.JDKRoots...)
	if cfg.DetectedFromCurrent != "" {
		all = append(all, cfg.DetectedFromCurrent)
	}
	all = append(all, cfg.CommonRoots...)
	all = append(all, config.DefaultCommonRoots()...)
	return config.NormalizeAndDeduplicate(all)
}

func activeHome() string {
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		return jh
	}
	h, _ := detect.DetectCurrentJDKHome()
	return h
}

func samePath(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
