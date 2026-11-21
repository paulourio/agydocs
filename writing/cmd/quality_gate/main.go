package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"

	"writing/pkg/gate"
)

func main() {
	var profileName string
	var levelName string
	var format string
	var jsonOutput bool
	var verbose bool
	var useCache bool
	var cacheDir string
	var fixHints bool
	var workers int
	var maxViolations int

	flag.StringVar(&profileName, "profile", "essay", "Target writing profile band (rfc, paper, essay, tutorial, chat, briefing)")
	flag.StringVar(&profileName, "p", "essay", "Target writing profile band (shorthand)")
	flag.StringVar(&levelName, "level", "standard", "Strictness enforcement tier (draft, standard, strict)")
	flag.StringVar(&levelName, "l", "standard", "Strictness enforcement tier (shorthand)")
	flag.StringVar(&format, "format", "full", "Output format (full, compact, json)")
	flag.StringVar(&format, "f", "full", "Output format (shorthand)")
	flag.BoolVar(&jsonOutput, "json", false, "Emit structured JSON for automated agent loops and CI pipelines")
	flag.BoolVar(&verbose, "verbose", false, "Display extended diagnostic details")
	flag.BoolVar(&verbose, "v", false, "Display extended diagnostic details (shorthand)")
	flag.BoolVar(&useCache, "cache", true, "Enable SHA-256 result caching")
	flag.StringVar(&cacheDir, "cache-dir", "", "Custom cache directory (defaults to $XDG_CACHE_HOME/quality_gate)")
	flag.BoolVar(&fixHints, "fix-hints", true, "Show actionable fix recommendations for each violation")
	flag.IntVar(&workers, "workers", runtime.NumCPU(), "Number of parallel workers for multi-file processing")
	flag.IntVar(&maxViolations, "max-violations", 20, "Maximum number of violations to display (0 for unlimited)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [--profile {rfc,paper,essay,tutorial,chat,briefing}] [--level {draft,standard,strict}] [--format {full,compact,json}] [--json] [--cache[=false]] [--workers N] [FILE/DIR...]\n", os.Args[0])
		flag.PrintDefaults()
	}

	// Rearrange arguments so flags can appear before or after positional file paths
	valFlags := map[string]bool{
		"-profile": true, "--profile": true,
		"-p": true, "--p": true,
		"-level": true, "--level": true,
		"-l": true, "--l": true,
		"-format": true, "--format": true,
		"-f": true, "--f": true,
		"-cache-dir": true, "--cache-dir": true,
		"-workers": true, "--workers": true,
		"-max-violations": true, "--max-violations": true,
	}
	boolFlags := map[string]bool{
		"-json": true, "--json": true,
		"-verbose": true, "--verbose": true,
		"-v": true, "--v": true,
		"-cache": true, "--cache": true,
		"-fix-hints": true, "--fix-hints": true,
	}
	var flagArgs, posArgs []string
	rawArgs := os.Args[1:]
	sawDoubleDash := false
	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if arg == "--" {
			sawDoubleDash = true
			for _, p := range rawArgs[i+1:] {
				if p == "-" {
					p = "./-"
				}
				posArgs = append(posArgs, p)
			}
			break
		}
		if valFlags[arg] {
			if i+1 >= len(rawArgs) {
				fmt.Fprintf(os.Stderr, "Error: flag needs an argument: %s\n", arg)
				os.Exit(2)
			}
			flagArgs = append(flagArgs, arg, rawArgs[i+1])
			i++
		} else if boolFlags[arg] && i+1 < len(rawArgs) && (strings.EqualFold(rawArgs[i+1], "true") || strings.EqualFold(rawArgs[i+1], "false")) {
			flagArgs = append(flagArgs, arg+"="+strings.ToLower(rawArgs[i+1]))
			i++
		} else if strings.HasPrefix(arg, "-") && arg != "-" {
			flagArgs = append(flagArgs, arg)
		} else {
			posArgs = append(posArgs, arg)
		}
	}
	if sawDoubleDash {
		flagArgs = append(flagArgs, "--")
	}
	os.Args = append([]string{os.Args[0]}, append(flagArgs, posArgs...)...)

	flag.Parse()

	if _, ok := gate.Profiles[profileName]; !ok {
		keys := make([]string, 0, len(gate.Profiles))
		for k := range gate.Profiles {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(os.Stderr, "Error: Unknown profile '%s'. Available: %v\n", profileName, keys)
		os.Exit(2)
	}

	level := gate.Level(strings.ToLower(levelName))
	if level != gate.LevelDraft && level != gate.LevelStandard && level != gate.LevelStrict {
		fmt.Fprintf(os.Stderr, "Error: Unknown level '%s'. Available: draft, standard, strict\n", levelName)
		os.Exit(2)
	}

	format = strings.ToLower(format)
	if format != "full" && format != "compact" && format != "json" {
		fmt.Fprintf(os.Stderr, "Error: Unknown format '%s'. Available: full, compact, json\n", format)
		os.Exit(2)
	}
	if format == "json" {
		jsonOutput = true
	}
	if maxViolations < 0 {
		fmt.Fprintf(os.Stderr, "Error: --max-violations must be >= 0 (got %d)\n", maxViolations)
		os.Exit(2)
	}

	var cache *gate.Cache
	if useCache {
		resolvedCacheDir := cacheDir
		if resolvedCacheDir == "" {
			resolvedCacheDir = gate.DefaultCacheDir()
		}
		cache = gate.NewCache(resolvedCacheDir, true)
	}

	args := flag.Args()

	// Stdin mode
	if len(args) == 0 || (len(args) == 1 && args[0] == "-") {
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(2)
		}

		var report *gate.AuditReport
		if cache != nil {
			if cached, ok := cache.GetWithLevel(content, profileName, level); ok {
				report = cached
			}
		}

		if report == nil {
			rep, err := gate.AuditDocumentWithLevel(string(content), profileName, level)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(2)
			}
			report = rep
			if cache != nil {
				cache.PutWithLevel(content, profileName, level, report)
			}
		}

		if jsonOutput {
			data, _ := json.MarshalIndent(report, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Println(gate.FormatReport(report, format, fixHints, verbose, maxViolations))
		}

		if report.Passed {
			os.Exit(0)
		}
		os.Exit(1)
	}

	// Reject mixing stdin ('-') with file or directory paths cleanly
	if len(args) > 1 {
		for _, a := range args {
			if a == "-" {
				fmt.Fprintf(os.Stderr, "Error: stdin ('-') cannot be combined with file or directory paths\n")
				os.Exit(2)
			}
		}
	}

	// File / Directory collection
	files, err := gate.CollectFiles(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No matching Markdown files found\n")
		os.Exit(2)
	}

	// Single file execution
	if len(files) == 1 {
		report, err := gate.AuditFileWithLevel(files[0], profileName, level, cache)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(2)
		}

		if jsonOutput {
			data, _ := json.MarshalIndent(report, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Println(gate.FormatReport(report, format, fixHints, verbose, maxViolations))
		}

		if report.Passed {
			os.Exit(0)
		}
		os.Exit(1)
	}

	// Batch multi-file execution
	results := gate.ProcessFilesWithLevel(files, profileName, level, workers, cache)
	allPassed := true
	hasIOError := false

	if jsonOutput {
		data, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(data))
		for _, r := range results {
			if r.Error != "" {
				hasIOError = true
				allPassed = false
			} else if r.Report != nil && !r.Report.Passed {
				allPassed = false
			}
		}
	} else {
		passedCount := 0
		for _, r := range results {
			if format != "compact" {
				fmt.Println("=" + strings.Repeat("-", 74) + "=")
				fmt.Printf("File: %s\n", r.Path)
			}
			if r.Error != "" {
				fmt.Fprintf(os.Stderr, "Error: %s (%s)\n", r.Error, r.Path)
				hasIOError = true
				allPassed = false
				continue
			}
			if format == "compact" {
				fmt.Printf("[%s] ", r.Path)
			}
			fmt.Println(gate.FormatReport(r.Report, format, fixHints, verbose, maxViolations))
			if r.Report.Passed {
				passedCount++
			} else {
				allPassed = false
			}
		}
		fmt.Printf("\nBatch Summary: %d/%d files passed quality gate.\n", passedCount, len(results))
	}

	if hasIOError {
		os.Exit(2)
	}
	if allPassed {
		os.Exit(0)
	}
	os.Exit(1)
}
