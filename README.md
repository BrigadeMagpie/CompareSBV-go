# CompareSBV-go

A Go implementation of the CompareSBV tool for comparing YouTube SBV (SubRip Video) subtitle files and generating Excel or CSV reports.

This is a port of the original [CompareSBV](https://github.com/magpie-bridge-brigade/CompareSBV) Python project to Go for improved performance and portability.

## Features

- **Parse SBV files**: Reads and parses SBV subtitle files
- **Intelligent matching**: Uses three-pass matching algorithm:
  1. Identical time range matching
  2. Text diff-based matching (optional)
  3. Fuzzy time range matching using LCS algorithm
- **Multiple output formats**:
  - Review format (Excel .xlsx) - with color-coded word change indicators
  - Database format (CSV or Excel .xlsx)
- **Reference file support**: Optionally merge a reference file (e.g., Chinese translations) with comparison results
- **Language support**: Can skip diff matching for comparing different languages

## Installation

### Build from Source

Requirements:
- Go 1.21 or higher

```bash
cd CompareSBV-go
go build ./cmd/compare-sbv
```

This creates a `compare-sbv` executable in the project root.

### Using the Binary

```bash
./compare-sbv [OPTIONS] [FROM_FILE] [TO_FILE] [REF_FILE]
```

## Usage

### Basic Comparison

Compare two SBV files and output to Excel:

```bash
./compare-sbv -o output.xlsx file1.sbv file2.sbv
```

### With Reference File

Include a reference file (e.g., Chinese translations):

```bash
./compare-sbv -o output.xlsx file1.sbv file2.sbv reference.sbv
```

### Database Format

Output in database format (CSV):

```bash
./compare-sbv -f database -o output.csv file1.sbv file2.sbv
```

### Different Languages

When comparing files in different languages, disable diff matching:

```bash
./compare-sbv -nd -o output.xlsx english.sbv chinese.sbv
```

### Configuration File

Use a Python configuration file:

```bash
./compare-sbv -c config.py
```

Configuration file format:
```python
FROM_FILE = "/path/to/file1.sbv"
TO_FILE = "/path/to/file2.sbv"
REF_FILE = "/path/to/reference.sbv"  # Optional
OUT_FILE = "/path/to/output.xlsx"
```

## Command-Line Options

```
-c, --config CONFIG_FILE    Configuration file with file paths
-o, --outfile OUT_FILE      Output file path (.xlsx or .csv)
-f, --format FORMAT         Output format: 'review' (default) or 'database'
-nd, --no-diff              Disable diff matching (for different languages)
-h, --help                  Show help message
```

## Output Formats

### Review Format (Default)

Excel spreadsheet with columns:
- **start**: Subtitle start time
- **end**: Subtitle end time
- **Chinese**: Reference text (if ref file provided)
- **Translation**: Text from the first file
- **Revised**: Text from the second file
- **word change**: Similarity ratio (0-1, color-coded):
  - Green (≤0.399): Minor changes
  - Red (0.4-0.99): Major changes
  - Yellow (>0.99): Complete replacement

### Database Format

CSV with columns:
- **start1, end1, text1**: From first file
- **start2, end2, text2**: From second file

## Project Structure

```
CompareSBV-go/
├── cmd/
│   └── compare-sbv/
│       └── main.go              # CLI entry point
├── pkg/
│   ├── compare/
│   │   ├── compare.go           # Comparison logic
│   │   └── output.go            # Output formatters (Excel, CSV)
│   ├── matcher/
│   │   └── matcher.go           # Subtitle matching algorithms
│   └── subtitle/
│       └── parser.go            # SBV file parser
├── go.mod                       # Go module definition
├── go.sum                       # Go dependencies lock file
└── README.md                    # This file
```

## Architecture

### Subtitle Parsing
The parser reads SBV files and extracts subtitle entries with start time, end time, and text content.

### Matching Algorithms

1. **IdenticalTimeRangeSubtitleMatcher**: Matches subtitles with identical start and end times
2. **DiffSubtitleMatcher**: Uses text diffing to find similar subtitles
3. **FuzzyTimeRangeSubtitleMatcher**: Uses a modified Longest Common Subsequence (LCS) algorithm for fuzzy time range matching

### Output Generation
- Review format generates an Excel file with formatting and conditional color highlighting
- Database format outputs plain CSV data

## Implementation Details

### Differences from Python Version

The Go implementation maintains feature parity with the original Python version:
- Same three-pass matching algorithm
- Same output formats (Excel review format with styling, CSV database format)
- Same command-line interface
- Configuration file support (Python-style format)

Performance improvements:
- Compiled binary (no runtime interpreter needed)
- Faster file I/O and processing
- Concurrent processing potential

### Dependencies

- `github.com/xuri/excelize/v2`: Excel file writing library

## Testing

Test the implementation with sample files:

```bash
# Basic comparison
./compare-sbv -o test.xlsx docs/sample1.sbv docs/sample2.sbv

# With reference file
./compare-sbv -o test.xlsx docs/sample1.sbv docs/sample2.sbv docs/reference.sbv

# Database format
./compare-sbv -f database -o test.csv docs/sample1.sbv docs/sample2.sbv
```

## Development

### Building in Development Mode

```bash
go build -o compare-sbv ./cmd/compare-sbv
```

### Running Tests

```bash
go test ./...
```

## License

[Insert appropriate license information]

## Credits

This is a Go port of the original [CompareSBV](https://github.com/magpie-bridge-brigade/CompareSBV) project by the Magpie Bridge Brigade.

## Related Projects

- [CompareSBV](https://github.com/magpie-bridge-brigade/CompareSBV) - Original Python implementation
- [Magpie Dict](https://github.com/magpie-bridge-brigade/magpie-dict) - Dictionary lookup tool
