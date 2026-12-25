package compare

import (
	"fmt"
	"sort"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/difflib"
	"github.com/magpie-bridge-brigade/compare-sbv/pkg/matcher"
	"github.com/magpie-bridge-brigade/compare-sbv/pkg/subtitle"
)

// CompareResult contains the result of a comparison between two subtitle files.
type CompareResult struct {
	Blocks  []matcher.Block
	RefData subtitle.SubtitleList // Reference file data for outer join
	HasRef  bool                  // True when a reference file was provided
}

// ReviewRow represents a single row in the review format output.
type ReviewRow struct {
	Start       string
	End         string
	Chinese     string
	Translation string
	Revised     string
	WordDiff    float64
}

// DatabaseRow represents a single row in the database format output.
type DatabaseRow struct {
	Start1 string
	End1   string
	Text1  string
	Start2 string
	End2   string
	Text2  string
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

	matchers := []matcher.SubtitleMatcher{matcher.NewIdenticalTimeRangeSubtitleMatcher()}
	if !noDiff {
		matchers = append(matchers, matcher.NewDiffSubtitleMatcher())
	}
	matchers = append(matchers, matcher.NewFuzzyTimeRangeSubtitleMatcher())

	blocks := matcher.Merge(subA, subB, matchers)
	result := &CompareResult{Blocks: blocks}

	if refFile != "" {
		subRef, err := subtitle.ParseSBV(refFile)
		if err != nil {
			return nil, fmt.Errorf("failed to parse ref_file: %w", err)
		}
		result.RefData = subRef
		result.HasRef = true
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

	matchers := []matcher.SubtitleMatcher{
		matcher.NewIdenticalTimeRangeSubtitleMatcher(),
		matcher.NewFuzzyTimeRangeSubtitleMatcher(),
	}

	blocks := matcher.Merge(subA, subB, matchers)
	return &CompareResult{Blocks: blocks}, nil
}

// FormatReviewRows converts blocks to review format rows with optional reference data outer join.
func (cr *CompareResult) FormatReviewRows(includeWordCount bool) []ReviewRow {
	var rows []ReviewRow

	for _, block := range cr.Blocks {
		if block.Match {
			if len(block.B1) > 0 && len(block.B2) > 0 {
				b1 := block.B1[0]
				b2 := block.B2[0]

				row := ReviewRow{
					Start:       b2.Start,
					End:         b2.End,
					Translation: b1.GetText(),
					Revised:     b2.GetText(),
				}

				if includeWordCount {
					if diff := calculateWordDifference(row.Translation, row.Revised); diff != 0 {
						row.WordDiff = diff
					}
				}

				rows = append(rows, row)
			}
		} else {
			captions := make([]ReviewRow, 0, len(block.B1)+len(block.B2))
			for _, b := range block.B1 {
				captions = append(captions, ReviewRow{
					Start:       b.Start,
					End:         b.End,
					Translation: b.GetText(),
				})
			}
			for _, b := range block.B2 {
				captions = append(captions, ReviewRow{
					Start:   b.Start,
					End:     b.End,
					Revised: b.GetText(),
				})
			}

			sort.SliceStable(captions, func(i, j int) bool {
				return captions[i].Start+captions[i].End < captions[j].Start+captions[j].End
			})
			rows = append(rows, captions...)
		}
	}

	if cr.HasRef {
		rows = outerJoinWithReference(cr.RefData, rows)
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
			captions := make([]DatabaseRow, 0, len(block.B1)+len(block.B2))
			for _, b := range block.B1 {
				captions = append(captions, DatabaseRow{
					Start1: b.Start,
					End1:   b.End,
					Text1:  b.GetText(),
				})
			}
			for _, b := range block.B2 {
				captions = append(captions, DatabaseRow{
					Start2: b.Start,
					End2:   b.End,
					Text2:  b.GetText(),
				})
			}

			// Matches Python's captions.sort(key=lambda c: c[0] + c[1])
			sort.SliceStable(captions, func(i, j int) bool {
				return captions[i].Start1+captions[i].End1 < captions[j].Start1+captions[j].End1
			})
			rows = append(rows, captions...)
		}
	}

	return rows
}

// calculateWordDifference returns 1 - SequenceMatcher(None, text1, text2).ratio().
func calculateWordDifference(text1, text2 string) float64 {
	if text1 == text2 {
		return 0
	}
	return 1.0 - difflib.StringRatio(text1, text2)
}

type timeKey struct {
	start string
	end   string
}

// outerJoinWithReference performs an outer join on (start, end) sorted ascending,
// mirroring pandas' df_f.join(df_, how='outer').
func outerJoinWithReference(refSubs subtitle.SubtitleList, compRows []ReviewRow) []ReviewRow {
	refByKey := make(map[timeKey][]*subtitle.Subtitle, len(refSubs))
	compByKey := make(map[timeKey][]ReviewRow, len(compRows))
	keySet := make(map[timeKey]struct{}, len(refSubs)+len(compRows))

	for _, ref := range refSubs {
		k := timeKey{start: ref.Start, end: ref.End}
		refByKey[k] = append(refByKey[k], ref)
		keySet[k] = struct{}{}
	}
	for _, row := range compRows {
		k := timeKey{start: row.Start, end: row.End}
		compByKey[k] = append(compByKey[k], row)
		keySet[k] = struct{}{}
	}

	keys := make([]timeKey, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].start != keys[j].start {
			return keys[i].start < keys[j].start
		}
		return keys[i].end < keys[j].end
	})

	result := make([]ReviewRow, 0, len(keys))
	for _, k := range keys {
		refs := refByKey[k]
		comps := compByKey[k]

		switch {
		case len(refs) > 0 && len(comps) > 0:
			for _, ref := range refs {
				refText := ref.GetText()
				for _, comp := range comps {
					comp.Chinese = refText
					result = append(result, comp)
				}
			}
		case len(refs) > 0:
			for _, ref := range refs {
				result = append(result, ReviewRow{
					Start:   ref.Start,
					End:     ref.End,
					Chinese: ref.GetText(),
				})
			}
		default:
			result = append(result, comps...)
		}
	}

	return result
}
