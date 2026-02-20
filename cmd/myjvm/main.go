package main

import (
	"fmt"
	"os"
	"regexp"

	"myjvm/internal/config"
	"myjvm/internal/detect"
	"myjvm/internal/jdk"
	"myjvm/internal/shell"
)

var versionRegex = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(3)
	}

	switch os.Args[1] {
	case "init":
		doInit()
	case "list":
		doList()
	case "use":
		doUse()
	case "current":
		doCurrent()
	case "doctor":
		doDoctor()
	case "roots":
		doRoots()
	default:
		printUsage()
		os.Exit(3)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s <command>\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Commands: init, list, use, current, doctor, roots\n")
}

func doInit() {
	currentRoot, err := detect.DetectCurrentJDKRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not detect current JDK: %v\n", err)
	}

	commonRoots := config.DefaultCommonRoots()
	validRoots := detect.ValidRoots(commonRoots)

	cfg := &config.Config{
		CommonRoots:         commonRoots,
		JDKRoots:            validRoots,
		DetectedFromCurrent: currentRoot,
	}

	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		os.Exit(10)
	}

	fmt.Println("Initialized myjvm configuration")
	if currentRoot != "" {
		fmt.Printf("Detected current JDK: %s\n", currentRoot)
	}
	fmt.Printf("Found %d valid JDK roots\n", len(validRoots))
}

func doList() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(10)
	}

	roots := mergeRoots(cfg)
	jdks, err := jdk.ScanRoots(roots)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to scan JDKs: %v\n", err)
		os.Exit(10)
	}

	if len(jdks) == 0 {
		fmt.Println("No JDKs found")
		os.Exit(1)
	}

	for _, j := range jdks {
		fmt.Printf("%s (%s)\n", j.Version.String(), j.Path)
	}
}

func doUse() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s use <version>\n", os.Args[0])
		os.Exit(3)
	}

	input := os.Args[2]
	if !versionRegex.MatchString(input) {
		fmt.Fprintf(os.Stderr, "Invalid version format: %s\n", input)
		os.Exit(3)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(2)
	}

	roots := mergeRoots(cfg)
	jdks, err := jdk.ScanRoots(roots)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to scan JDKs: %v\n", err)
		os.Exit(10)
	}

	resolved, err := jdk.Resolve(jdks, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "No matching JDK found for %s\n", input)
		os.Exit(1)
	}

	fmt.Print(shell.GenerateExports(resolved.Path))
}

func doCurrent() {
	root, err := detect.DetectCurrentJDKRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not detect current JDK: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(root)
}

func doDoctor() {
	issues := 0

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("[ERROR] Config load failed: %v\n", err)
		issues++
	}

	if cfg != nil {
		if len(cfg.JDKRoots) == 0 && len(cfg.CommonRoots) == 0 {
			fmt.Println("[ERROR] No JDK roots configured")
			issues++
		}

		validRoots := detect.ValidRoots(mergeRoots(cfg))
		if len(validRoots) == 0 {
			fmt.Println("[ERROR] No valid JDK roots found")
			issues++
		}
	}

	if issues == 0 {
		fmt.Println("[OK] All checks passed")
		os.Exit(0)
	}
	os.Exit(1)
}

func doRoots() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(2)
	}

	roots := mergeRoots(cfg)
	for _, r := range roots {
		fmt.Println(r)
	}
}

func mergeRoots(cfg *config.Config) []string {
	m := make(map[string]bool)
	var result []string

	for _, r := range cfg.JDKRoots {
		if r != "" && !m[r] {
			m[r] = true
			result = append(result, r)
		}
	}

	for _, r := range cfg.CommonRoots {
		if r != "" && !m[r] {
			m[r] = true
			result = append(result, r)
		}
	}

	return result
}
