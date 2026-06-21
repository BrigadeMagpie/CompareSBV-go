package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/compare"
)

func main() {
	// Define command-line flags
	configFile := flag.String("c", "", "configuration file with file paths")
	configFile2 := flag.String("config", "", "configuration file with file paths (long form)")
	outFile := flag.String("o", "", "output file path")
	outFile2 := flag.String("outfile", "", "output file path (long form)")
	formatFlag := flag.String("f", "review", "output format: 'review' or 'database'")
	formatFlag2 := flag.String("format", "review", "output format: 'review' or 'database' (long form)")
	noDiff := flag.Bool("nd", false, "disable diff matching (for comparing different languages)")
	noDiff2 := flag.Bool("no-diff", false, "disable diff matching (long form)")
	help := flag.Bool("h", false, "show help message")
	help2 := flag.Bool("help", false, "show help message (long form)")

	flag.Parse()

	// Handle help flags
	if *help || *help2 {
		printUsage()
		return
	}

	// Use long form flags if short form not provided
	if *configFile == "" && *configFile2 != "" {
		configFile = configFile2
	}
	if *outFile == "" && *outFile2 != "" {
		outFile = outFile2
	}
	if *formatFlag == "review" && *formatFlag2 != "review" {
		formatFlag = formatFlag2
	}
	if !*noDiff && *noDiff2 {
		noDiff = noDiff2
	}

	var fromFile, toFile, refFile string

	// Load configuration from file if provided
	if *configFile != "" {
		err := loadConfig(*configFile, &fromFile, &toFile, &refFile, outFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config file: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Get positional arguments
		args := flag.Args()
		if len(args) >= 1 {
			fromFile = args[0]
		}
		if len(args) >= 2 {
			toFile = args[1]
		}
		if len(args) >= 3 {
			refFile = args[2]
		}
	}

	// Validate required arguments
	if fromFile == "" {
		fmt.Fprintf(os.Stderr, "Error: FROM_FILE is required\n")
		printUsage()
		os.Exit(1)
	}
	if toFile == "" {
		fmt.Fprintf(os.Stderr, "Error: TO_FILE is required\n")
		printUsage()
		os.Exit(1)
	}

	// Validate format flag
	if *formatFlag != "review" && *formatFlag != "database" {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s'. Must be 'review' or 'database'\n", *formatFlag)
		os.Exit(1)
	}

	// Perform comparison
	var result *compare.CompareResult
	var err error

	if *formatFlag == "review" {
		result, err = compare.ReviewCompare(fromFile, toFile, refFile, *noDiff)
	} else {
		result, err = compare.DatabaseCompare(fromFile, toFile)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during comparison: %v\n", err)
		os.Exit(1)
	}

	// Format and output results
	if *formatFlag == "review" {
		rows := result.FormatReviewRows(true)

		if *outFile != "" {
			// Determine output format based on file extension
			ext := filepath.Ext(*outFile)
			if ext == ".xlsx" {
				formatter := compare.NewExcelFormatter(*outFile)
				err = formatter.WriteReview(rows)
			} else if ext == ".csv" {
				// For CSV, write database format instead
				dbRows := result.FormatDatabaseRows()
				formatter := compare.NewCSVFormatter(*outFile)
				err = formatter.WriteDatabase(dbRows)
			} else {
				fmt.Fprintf(os.Stderr, "Error: unsupported output format '%s'. Use .xlsx or .csv\n", ext)
				os.Exit(1)
			}

			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Output written to: %s\n", *outFile)
		} else {
			// Print to stdout as CSV
			for _, row := range rows {
				fmt.Printf("%s,%s,%s,%s,%s,%v\n",
					row.Start, row.End, row.Chinese, row.Original, row.Revised, row.WordDiff)
			}
		}
	} else {
		// Database format
		rows := result.FormatDatabaseRows()

		if *outFile != "" {
			ext := filepath.Ext(*outFile)
			if ext == ".xlsx" {
				formatter := compare.NewExcelFormatter(*outFile)
				err = formatter.WriteDatabase(rows)
			} else if ext == ".csv" {
				formatter := compare.NewCSVFormatter(*outFile)
				err = formatter.WriteDatabase(rows)
			} else {
				fmt.Fprintf(os.Stderr, "Error: unsupported output format '%s'. Use .xlsx or .csv\n", ext)
				os.Exit(1)
			}

			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Output written to: %s\n", *outFile)
		} else {
			// Print to stdout as CSV
			for _, row := range rows {
				fmt.Printf("%s,%s,%s,%s,%s,%s\n",
					row.Start1, row.End1, row.Text1, row.Start2, row.End2, row.Text2)
			}
		}
	}
}

// loadConfig loads configuration from a Python file.
// For simplicity, this expects a basic format with variable assignments.
func loadConfig(configFile string, fromFile, toFile, refFile *string, outFile *string) error {
	content, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse simple Python-like config format
	lines := string(content)

	// Extract ORIGINAL_FILE or FROM_FILE
	if match := extractConfigValue(lines, "ORIGINAL_FILE"); match != "" {
		*fromFile = match
	} else if match := extractConfigValue(lines, "FROM_FILE"); match != "" {
		*fromFile = match
	}

	// Extract REVISED_FILE or TO_FILE
	if match := extractConfigValue(lines, "REVISED_FILE"); match != "" {
		*toFile = match
	} else if match := extractConfigValue(lines, "TO_FILE"); match != "" {
		*toFile = match
	}

	// Extract CHINESE_FILE or REF_FILE
	if match := extractConfigValue(lines, "CHINESE_FILE"); match != "" {
		*refFile = match
	} else if match := extractConfigValue(lines, "REF_FILE"); match != "" {
		*refFile = match
	}

	// Extract OUT_FILE
	if match := extractConfigValue(lines, "OUT_FILE"); match != "" {
		*outFile = match
	}

	return nil
}

// extractConfigValue extracts a value from a Python config file.
func extractConfigValue(content, key string) string {
	// Simple implementation - finds key = "value" or key = 'value'
	lines := string(content)

	// Look for the key with = delimiter
	keyPattern := key + " = "
	idx := indexOf(lines, keyPattern)
	if idx == -1 {
		return ""
	}

	startIdx := idx + len(keyPattern)
	// Skip whitespace
	for startIdx < len(lines) && (lines[startIdx] == ' ' || lines[startIdx] == '\t') {
		startIdx++
	}

	if startIdx >= len(lines) {
		return ""
	}

	// Extract quoted string
	quote := lines[startIdx]
	if quote != '"' && quote != '\'' {
		return ""
	}

	endIdx := indexOf(lines[startIdx+1:], string(quote))
	if endIdx == -1 {
		return ""
	}

	return lines[startIdx+1 : startIdx+1+endIdx]
}

// indexOf is a helper function to find substring index (similar to Python's str.find).
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// printUsage prints the usage information.
func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage: compare-sbv [OPTIONS] [FROM_FILE] [TO_FILE] [REF_FILE]

Utility for comparing different versions of subtitle files.

Options:
  -c, --config CONFIG_FILE    Configuration file with file paths
  -o, --outfile OUT_FILE      Output file path (.xlsx or .csv)
  -f, --format FORMAT         Output format: 'review' (default) or 'database'
  -nd, --no-diff              Disable diff matching (for different languages)
  -h, --help                  Show this help message

Arguments:
  FROM_FILE                   File to compare from
  TO_FILE                     File to compare to
  REF_FILE                    Reference file (optional)

Examples:
  # Using command-line arguments
  compare-sbv -o output.xlsx file1.sbv file2.sbv

  # Using configuration file
  compare-sbv -c config.py

  # Different languages (skip diff matching)
  compare-sbv -o output.xlsx -nd file1.sbv file2.sbv

  # Database format
  compare-sbv -f database -o output.csv file1.sbv file2.sbv
`)
}
