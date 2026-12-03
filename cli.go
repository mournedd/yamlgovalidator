package main

import (
	"fmt"
	"os"
	"strings"
)

func runCLI(args []string) error {
	mode := modeWorkflow
	var files []string

	for _, arg := range args {
		switch arg {
		case "--syntax-only", "-s":
			mode = modeSyntaxOnly
		case "--actionlint", "-a":
			mode = modeActionlint
		case "--help", "-h":
			printCLIHelp()
			return nil
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown flag: %s", arg)
			}
			files = append(files, arg)
		}
	}

	if len(files) == 0 {
		return fmt.Errorf("no files specified")
	}

	m := model{mode: mode}
	var allResults []string
	exitCode := 0

	for _, file := range files {
		results := m.validateFile(file)
		allResults = append(allResults, results...)
		for _, r := range results {
			if strings.HasPrefix(r, "❌") {
				exitCode = 1
			}
		}
	}

	for _, result := range allResults {
		fmt.Println(result)
	}

	if exitCode != 0 {
		os.Exit(exitCode)
	}

	return nil
}

func printCLIHelp() {
	fmt.Println("GitHub YAML Validator")
	fmt.Println()
	fmt.Println("Usage: gh-yaml-validator [options] <file1> [file2] ...")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -s, --syntax-only    Only check YAML syntax")
	fmt.Println("  -a, --actionlint     Also run actionlint (requires actionlint binary)")
	fmt.Println("  -h, --help           Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gh-yaml-validator .github/workflows/ci.yml")
	fmt.Println("  gh-yaml-validator -s config.yaml")
	fmt.Println("  gh-yaml-validator -a .github/workflows/*.yml")
	fmt.Println()
	fmt.Println("Without arguments, launches interactive TUI mode.")
}
