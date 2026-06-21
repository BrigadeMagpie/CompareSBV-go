package compare

import (
	"fmt"
	"strings"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/matcher"
	"github.com/magpie-bridge-brigade/compare-sbv/pkg/subtitle"
)

// CompareResult contains the result of a comparison between two subtitle files.
type CompareResult struct {
	Blocks []matcher.Block
}

// ReviewRow represents a single row in the review format output.
type ReviewRow struct {
	Start    string
	End      string
	Chinese  string
	Original string
	Revised  string
	WordDiff float64
}

// DatabaseRow represents a single row in the database format output.
type DatabaseRow struct {
	Start1   string
	End1     string
	Text1    string
	Start2   string
	End2     string
	Text2    string
}

// ReviewCompare performs a review-style comparison between two subtitle files.
// It compares fromFile and toFile, optionally includes refFile as reference,
// and can skip diff matching for different languages.
func ReviewCompare(fromFile, toFile, refFile string, noDiff bool) (*CompareResult, error) {
	subA, err := subtitle.ParseSBV(fromFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse from_file: %w", err)
	}

	subB, err := subtitle.ParseSBV(toFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse to_file: %w", err)
	}

	var matchers []matcher.SubtitleMatcher
	matchers = append(matchers, matcher.NewIdenticalTimeRangeSubtitleMatcher())
	if !noDiff {
		matchers = append(matchers, matcher.NewDiffSubtitleMatcher())
	}
	matchers = append(matchers, matcher.NewFuzzyTimeRangeSubtitleMatcher())

	blocks := matcher.Merge(subA, subB, matchers)

	result := &CompareResult{Blocks: blocks}

	// Load reference file if provided
	if refFile != "" {
		subRef, err := subtitle.ParseSBV(refFile)
		if err != nil {
			fmt.Printf("Warning: failed to parse ref_file: %v\n", err)
		} else {
			// Merge reference data into result
			mergeReferenceData(result, subRef)
		}
	}

	return result, nil
}

// DatabaseCompare performs a database-style comparison between two subtitle files.
func DatabaseCompare(fromFile, toFile string) (*CompareResult, error) {
	subA, err := subtitle.ParseSBV(fromFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse from_file: %w", err)
	}

	subB, err := subtitle.ParseSBV(toFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse to_file: %w", err)
	}

	var matchers []matcher.SubtitleMatcher
	matchers = append(matchers, matcher.NewIdenticalTimeRangeSubtitleMatcher())
	matchers = append(matchers, matcher.NewFuzzyTimeRangeSubtitleMatcher())

	blocks := matcher.Merge(subA, subB, matchers)
	return &CompareResult{Blocks: blocks}, nil
}

// FormatReviewRows converts blocks to review format rows.
func (cr *CompareResult) FormatReviewRows(includeWordCount bool) []ReviewRow {
	var rows []ReviewRow

	for _, block := range cr.Blocks {
		if block.Match {
			if len(block.B1) > 0 && len(block.B2) > 0 {
				b1 := block.B1[0]
				b2 := block.B2[0]

				if includeWordCount {
					diff := calculateWordDifference(b1.GetText(), b2.GetText())
					if diff > 0 {
						rows = append(rows, ReviewRow{
							Start:    b2.Start,
							End:      b2.End,
							Original: b1.GetText(),
							Revised:  b2.GetText(),
							WordDiff: diff,
						})
					} else {
						rows = append(rows, ReviewRow{
							Start:    b2.Start,
							End:      b2.End,
							Original: b1.GetText(),
							Revised:  b2.GetText(),
						})
					}
				} else {
					rows = append(rows, ReviewRow{
						Start:    b2.Start,
						End:      b2.End,
						Original: b1.GetText(),
						Revised:  b2.GetText(),
					})
				}
			}
		} else {
			// Unmatched blocks
			captions := []ReviewRow{}
			for _, b := range block.B1 {
				captions = append(captions, ReviewRow{
					Start:    b.Start,
					End:      b.End,
					Original: b.GetText(),
					Revised:  "",
				})
			}
			for _, b := range block.B2 {
				captions = append(captions, ReviewRow{
					Start:    b.Start,
					End:      b.End,
					Original: "",
					Revised:  b.GetText(),
				})
			}

			// Sort by start time
			sortRowsByTime(captions)
			rows = append(rows, captions...)
		}
	}

	return rows
}

// FormatDatabaseRows converts blocks to database format rows.
func (cr *CompareResult) FormatDatabaseRows() []DatabaseRow {
	var rows []DatabaseRow

	for _, block := range cr.Blocks {
		if block.Match {
			if len(block.B1) > 0 && len(block.B2) > 0 {
				b1 := block.B1[0]
				b2 := block.B2[0]
				rows = append(rows, DatabaseRow{
					Start1: b1.Start,
					End1:   b1.End,
					Text1:  b1.GetText(),
					Start2: b2.Start,
					End2:   b2.End,
					Text2:  b2.GetText(),
				})
			}
		} else {
			// Unmatched blocks
			for _, b := range block.B1 {
				rows = append(rows, DatabaseRow{
					Start1: b.Start,
					End1:   b.End,
					Text1:  b.GetText(),
				})
			}
			for _, b := range block.B2 {
				rows = append(rows, DatabaseRow{
					Start2: b.Start,
					End2:   b.End,
					Text2:  b.GetText(),
				})
			}
		}
	}

	return rows
}

// calculateWordDifference calculates the word difference ratio between two strings.
// Returns a value between 0 and 1, where 1 means completely different.
func calculateWordDifference(text1, text2 string) float64 {
	if text1 == text2 {
		return 0
	}

	// Simple approach: count matching characters
	matching := 0
	total := len(text1)
	if len(text2) > total {
		total = len(text2)
	}

	if total == 0 {
		return 0
	}

	for i := 0; i < len(text1) && i < len(text2); i++ {
		if text1[i] == text2[i] {
			matching++
		}
	}

	similarity := float64(matching) / float64(total)
	return 1 - similarity
}

// sortRowsByTime sorts review rows by start time.
func sortRowsByTime(rows []ReviewRow) {
	// Simple bubble sort for small lists
	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			if compareTimestamps(rows[j].Start, rows[i].Start) < 0 {
				rows[i], rows[j] = rows[j], rows[i]
			}
		}
	}
}

// compareTimestamps compares two timestamp strings.
// Returns -1 if t1 < t2, 0 if equal, 1 if t1 > t2.
func compareTimestamps(t1, t2 string) int {
	ms1, err1 := subtitle.TimestampToMilliseconds(t1)
	ms2, err2 := subtitle.TimestampToMilliseconds(t2)

	if err1 != nil || err2 != nil {
		return strings.Compare(t1, t2)
	}

	if ms1 < ms2 {
		return -1
	} else if ms1 > ms2 {
		return 1
	}
	return 0
}

// mergeReferenceData merges reference file data into the comparison result.
func mergeReferenceData(result *CompareResult, refSubs subtitle.SubtitleList) {
	for _, block := range result.Blocks {
		if block.Match && len(block.B1) > 0 && len(block.B2) > 0 {
			// Find matching reference subtitle
			b1 := block.B1[0]
			for _, refSub := range refSubs {
				if refSub.Start == b1.Start && refSub.End == b1.End {
					// Note: The reference data would need to be stored in a different structure
					// to properly integrate with ReviewRow. This is a simplified version.
					break
				}
			}
		}
	}
}
