package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/compare"
)

type cliOptions struct {
	configFile string
	outFile    string
	format     string
	noDiff     bool
	help       bool
	positional []string
}

// reorderArgs moves flags (and their values) before positional arguments so Go's
// flag.FlagSet behaves like Python's argparse when flags appear after file paths.
func reorderArgs(args []string) []string {
	valueFlags := map[string]bool{
		"-c":        true,
		"--config":  true,
		"-o":        true,
		"--outfile": true,
		"-f":        true,
		"--format":  true,
	}

	var flags, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && valueFlags[arg] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			positional = append(positional, arg)
		}
	}
	return append(flags, positional...)
}

func parseArgs(args []string) (*cliOptions, error) {
	fs := flag.NewFlagSet("compare-sbv", flag.ContinueOnError)
	fs.Usage = printUsage

	opts := &cliOptions{format: "review"}
	var configFile2, outFile2, format2 string
	var noDiff2, help2 bool

	fs.StringVar(&opts.configFile, "c", "", "configuration file with file paths")
	fs.StringVar(&configFile2, "config", "", "configuration file with file paths (long form)")
	fs.StringVar(&opts.outFile, "o", "", "output file path")
	fs.StringVar(&outFile2, "outfile", "", "output file path (long form)")
	fs.StringVar(&opts.format, "f", "review", "output format: 'review' or 'database'")
	fs.StringVar(&format2, "format", "review", "output format: 'review' or 'database' (long form)")
	fs.BoolVar(&opts.noDiff, "nd", false, "disable diff matching (for comparing different languages)")
	fs.BoolVar(&noDiff2, "no-diff", false, "disable diff matching (long form)")
	fs.BoolVar(&opts.help, "h", false, "show help message")
	fs.BoolVar(&help2, "help", false, "show help message (long form)")

	if err := fs.Parse(reorderArgs(args)); err != nil {
		return nil, err
	}

	if opts.configFile == "" && configFile2 != "" {
		opts.configFile = configFile2
	}
	if opts.outFile == "" && outFile2 != "" {
		opts.outFile = outFile2
	}
	if opts.format == "review" && format2 != "review" {
		opts.format = format2
	}
	if !opts.noDiff && noDiff2 {
		opts.noDiff = true
	}
	if !opts.help && help2 {
		opts.help = true
	}
	opts.positional = fs.Args()

	return opts, nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}

	if opts.help {
		printUsage()
		return
	}

	var fromFile, toFile, refFile string
	outFile := opts.outFile

	if opts.configFile != "" {
		if err := loadConfig(opts.configFile, &fromFile, &toFile, &refFile, &outFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config file: %v\n", err)
			os.Exit(1)
		}
	} else {
		if len(opts.positional) >= 1 {
			fromFile = opts.positional[0]
		}
		if len(opts.positional) >= 2 {
			toFile = opts.positional[1]
		}
		if len(opts.positional) >= 3 {
			refFile = opts.positional[2]
		}
	}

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
	if opts.format != "review" && opts.format != "database" {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s'. Must be 'review' or 'database'\n", opts.format)
		os.Exit(1)
	}

	var result *compare.CompareResult
	if opts.format == "review" {
		result, err = compare.ReviewCompare(fromFile, toFile, refFile, opts.noDiff)
	} else {
		result, err = compare.DatabaseCompare(fromFile, toFile)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during comparison: %v\n", err)
		os.Exit(1)
	}

	if opts.format == "review" {
		rows := result.FormatReviewRows(true)
		if outFile != "" {
			ext := strings.ToLower(filepath.Ext(outFile))
			switch ext {
			case ".xlsx":
				err = compare.NewExcelFormatter(outFile).WriteReview(rows, result.HasRef)
			case ".csv":
				err = compare.NewCSVFormatter(outFile).WriteReview(rows, result.HasRef)
			default:
				fmt.Fprintf(os.Stderr, "Error: unsupported output format '%s'. Use .xlsx or .csv\n", ext)
				os.Exit(1)
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Output written to: %s\n", outFile)
		} else {
			if err := compare.WriteReviewCSV(os.Stdout, rows, result.HasRef); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing CSV output: %v\n", err)
				os.Exit(1)
			}
		}
		return
	}

	// Database format
	rows := result.FormatDatabaseRows()
	if outFile != "" {
		ext := strings.ToLower(filepath.Ext(outFile))
		switch ext {
		case ".xlsx":
			err = compare.NewExcelFormatter(outFile).WriteDatabase(rows)
		case ".csv":
			err = compare.NewCSVFormatter(outFile).WriteDatabase(rows)
		default:
			fmt.Fprintf(os.Stderr, "Error: unsupported output format '%s'. Use .xlsx or .csv\n", ext)
			os.Exit(1)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Output written to: %s\n", outFile)
	} else {
		if err := compare.WriteDatabaseCSV(os.Stdout, rows); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing CSV output: %v\n", err)
			os.Exit(1)
		}
	}
}

// loadConfig loads simple KEY = "value" assignments from a Python config file,
// ignoring comments and blank lines.
func loadConfig(configFile string, fromFile, toFile, refFile, outFile *string) error {
	content, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	values := parseConfigAssignments(string(content))

	if v, ok := values["ORIGINAL_FILE"]; ok {
		*fromFile = v
	} else if v, ok := values["FROM_FILE"]; ok {
		*fromFile = v
	}

	if v, ok := values["REVISED_FILE"]; ok {
		*toFile = v
	} else if v, ok := values["TO_FILE"]; ok {
		*toFile = v
	}

	if v, ok := values["CHINESE_FILE"]; ok {
		*refFile = v
	} else if v, ok := values["REF_FILE"]; ok {
		*refFile = v
	}

	if v, ok := values["OUT_FILE"]; ok {
		*outFile = v
	}

	return nil
}

func parseConfigAssignments(content string) map[string]string {
	values := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eqIdx := strings.IndexByte(line, '=')
		if eqIdx == -1 {
			continue
		}
		key := strings.TrimSpace(line[:eqIdx])
		rawVal := strings.TrimSpace(line[eqIdx+1:])
		if val, ok := parsePythonString(rawVal); ok {
			values[key] = val
		}
	}
	return values
}

func parsePythonString(raw string) (string, bool) {
	if len(raw) < 2 {
		return "", false
	}
	isRaw := false
	if (raw[0] == 'r' || raw[0] == 'R') && (raw[1] == '"' || raw[1] == '\'') {
		isRaw = true
		raw = raw[1:]
	}
	quote := raw[0]
	if quote != '"' && quote != '\'' {
		return "", false
	}

	var b strings.Builder
	for i := 1; i < len(raw); i++ {
		ch := raw[i]
		if !isRaw && ch == '\\' && i+1 < len(raw) {
			i++
			switch raw[i] {
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte('\\')
				b.WriteByte(raw[i])
			}
			continue
		}
		if ch == quote {
			return b.String(), true
		}
		b.WriteByte(ch)
	}
	return "", false
}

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
  compare-sbv -o output.xlsx file1.sbv file2.sbv --no-diff

  # Database format
  compare-sbv -o output.csv file1.sbv file2.sbv -f database
`)
}
