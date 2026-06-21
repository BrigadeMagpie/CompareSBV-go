package matcher

import (
	"github.com/magpie-bridge-brigade/compare-sbv/pkg/subtitle"
)

// Block represents a matching block between two subtitle blocks.
// Match: whether the blocks are considered matched
// B1: subtitles from first file
// B2: subtitles from second file
// PassNum: which pass number this was created in
type Block struct {
	Match   bool
	B1      []*subtitle.Subtitle
	B2      []*subtitle.Subtitle
	PassNum int
}

// SubtitleMatcher is an interface for subtitle matching strategies.
type SubtitleMatcher interface {
	Match(passNum int, blocks []Block) []Block
}

// IdenticalTimeRangeSubtitleMatcher matches subtitles with identical time ranges.
type IdenticalTimeRangeSubtitleMatcher struct{}

// NewIdenticalTimeRangeSubtitleMatcher creates a new IdenticalTimeRangeSubtitleMatcher.
func NewIdenticalTimeRangeSubtitleMatcher() *IdenticalTimeRangeSubtitleMatcher {
	return &IdenticalTimeRangeSubtitleMatcher{}
}

// Match implements SubtitleMatcher.
func (m *IdenticalTimeRangeSubtitleMatcher) Match(passNum int, blocks []Block) []Block {
	var result []Block
	for _, block := range blocks {
		if block.Match {
			result = append(result, block)
		} else {
			matched := m.matchBlocks(passNum, block.B1, block.B2)
			result = append(result, matched...)
		}
	}
	return result
}

// matchBlocks performs the matching logic for unmatched blocks.
func (m *IdenticalTimeRangeSubtitleMatcher) matchBlocks(passNum int, b1, b2 []*subtitle.Subtitle) []Block {
	var result []Block

	if len(b1) == 0 && len(b2) == 0 {
		result = append(result, Block{Match: true, B1: b1, B2: b2, PassNum: passNum})
		return result
	}

	if len(b1) == 0 || len(b2) == 0 {
		result = append(result, Block{Match: false, B1: b1, B2: b2, PassNum: passNum})
		return result
	}

	var block1, block2 []*subtitle.Subtitle
	i1, i2 := 0, 0

	for i1 < len(b1) && i2 < len(b2) {
		s1 := b1[i1]
		s2 := b2[i2]

		if s1.Start == s2.Start {
			if s1.End == s2.End {
				// Exact match
				if len(block1) > 0 || len(block2) > 0 {
					result = append(result, Block{Match: false, B1: block1, B2: block2, PassNum: passNum})
					block1, block2 = nil, nil
				}
				result = append(result, Block{Match: true, B1: []*subtitle.Subtitle{s1}, B2: []*subtitle.Subtitle{s2}, PassNum: passNum})
			} else {
				// Same start, different end
				block1 = append(block1, s1)
				block2 = append(block2, s2)
			}
			i1++
			i2++
		} else if s1.Start < s2.Start {
			block1 = append(block1, s1)
			i1++
		} else {
			block2 = append(block2, s2)
			i2++
		}
	}

	// Append remaining subtitles
	if i1 < len(b1) {
		block1 = append(block1, b1[i1:]...)
	}
	if i2 < len(b2) {
		block2 = append(block2, b2[i2:]...)
	}

	if len(block1) > 0 || len(block2) > 0 {
		result = append(result, Block{Match: false, B1: block1, B2: block2, PassNum: passNum})
	}

	return result
}

// DiffSubtitleMatcher uses text diffing to find matching subtitles.
type DiffSubtitleMatcher struct{}

// NewDiffSubtitleMatcher creates a new DiffSubtitleMatcher.
func NewDiffSubtitleMatcher() *DiffSubtitleMatcher {
	return &DiffSubtitleMatcher{}
}

// Match implements SubtitleMatcher.
func (m *DiffSubtitleMatcher) Match(passNum int, blocks []Block) []Block {
	var result []Block

	for _, block := range blocks {
		if block.Match {
			result = append(result, block)
			continue
		}

		matched := m.matchBlock(passNum, block.B1, block.B2)
		result = append(result, matched...)
	}

	return result
}

// DiffOp represents a single diff operation
type DiffOp struct {
	Op   byte   // ' ', '-', '+', '?'
	Text string
}

// matchBlock performs the diff-based matching for a single unmatched block.
func (m *DiffSubtitleMatcher) matchBlock(passNum int, b1, b2 []*subtitle.Subtitle) []Block {
	var result []Block

	// Extract texts from subtitles
	texts1 := make([]string, len(b1))
	texts2 := make([]string, len(b2))
	for i, s := range b1 {
		texts1[i] = s.GetText()
	}
	for i, s := range b2 {
		texts2[i] = s.GetText()
	}

	// Get diff operations
	diffs := diffTexts(texts1, texts2)

	var b []*subtitle.Subtitle
	usable := false

	for _, op := range diffs {
		code := op.Op
		text := op.Text

		if code == ' ' {
			// Matching line
			result = append(result, Block{Match: true, B1: []*subtitle.Subtitle{findSubtitleWithText(b1, text)}, 
				B2: []*subtitle.Subtitle{findSubtitleWithText(b2, text)}, PassNum: passNum})
			continue
		}

		if code == '-' || code == '+' {
			b = append(b, findSubtitleWithText(append(b1, b2...), text))
		}

		if code == '?' {
			if len(b) == 0 {
				continue
			}
			usable = true

			if usable && len(b) >= 2 {
				lastOp := b[len(b)-1]
				firstOps := b[:len(b)-1]

				if len(firstOps) > 0 {
					result = append(result, Block{Match: false, B1: firstOps, B2: []*subtitle.Subtitle{}, PassNum: passNum})
				}
				result = append(result, Block{Match: true, B1: []*subtitle.Subtitle{lastOp}, B2: []*subtitle.Subtitle{}, PassNum: passNum})

				usable = false
				b = nil
			}
		}
	}

	if len(b) > 0 {
		result = append(result, Block{Match: false, B1: b, B2: []*subtitle.Subtitle{}, PassNum: passNum})
	}

	return result
}

// diffTexts performs a simple text diff between two lists of strings.
func diffTexts(texts1, texts2 []string) []DiffOp {
	var result []DiffOp

	// Simple implementation - can be enhanced with better diff algorithm
	for i := 0; i < len(texts1); i++ {
		found := false
		for j := 0; j < len(texts2); j++ {
			if texts1[i] == texts2[j] {
				result = append(result, DiffOp{Op: ' ', Text: texts1[i]})
				found = true
				break
			}
		}
		if !found {
			result = append(result, DiffOp{Op: '-', Text: texts1[i]})
		}
	}

	for j := 0; j < len(texts2); j++ {
		found := false
		for i := 0; i < len(texts1); i++ {
			if texts1[i] == texts2[j] {
				found = true
				break
			}
		}
		if !found {
			result = append(result, DiffOp{Op: '+', Text: texts2[j]})
		}
	}

	return result
}

// findSubtitleWithText finds a subtitle with the given text.
func findSubtitleWithText(subtitles []*subtitle.Subtitle, text string) *subtitle.Subtitle {
	for _, s := range subtitles {
		if s.GetText() == text {
			return s
		}
	}
	return &subtitle.Subtitle{}
}

// FuzzyTimeRangeSubtitleMatcher uses LCS algorithm for fuzzy time range matching.
type FuzzyTimeRangeSubtitleMatcher struct{}

// NewFuzzyTimeRangeSubtitleMatcher creates a new FuzzyTimeRangeSubtitleMatcher.
func NewFuzzyTimeRangeSubtitleMatcher() *FuzzyTimeRangeSubtitleMatcher {
	return &FuzzyTimeRangeSubtitleMatcher{}
}

// Match implements SubtitleMatcher.
func (m *FuzzyTimeRangeSubtitleMatcher) Match(passNum int, blocks []Block) []Block {
	var result []Block

	for _, block := range blocks {
		if block.Match {
			result = append(result, block)
			continue
		}

		b1 := block.B1
		b2 := block.B2

		trVals1 := m.appendTRVals(b1)
		trVals2 := m.appendTRVals(b2)

		pairs := m.lcs(trVals1, trVals2)

		i1, i2 := 0, 0

		for _, pair := range pairs {
			j1, j2 := pair[0], pair[1]
			_b1 := b1[i1:j1]
			_b2 := b2[i2:j2]

			if len(_b1) > 0 || len(_b2) > 0 {
				result = append(result, Block{Match: false, B1: _b1, B2: _b2, PassNum: passNum})
			}

			result = append(result, Block{Match: true, B1: []*subtitle.Subtitle{b1[j1]}, B2: []*subtitle.Subtitle{b2[j2]}, PassNum: passNum})
			i1 = j1 + 1
			i2 = j2 + 1
		}

		if i1 < len(b1) || i2 < len(b2) {
			_b1 := b1[i1:]
			_b2 := b2[i2:]
			if len(_b1) > 0 || len(_b2) > 0 {
				result = append(result, Block{Match: false, B1: _b1, B2: _b2, PassNum: passNum})
			}
		}
	}

	return result
}

// TimeRange represents a time range with start and end in milliseconds.
type TimeRange struct {
	Start int64
	End   int64
}

// SubtitleWithTimeRange wraps a subtitle with parsed time range.
type SubtitleWithTimeRange struct {
	Subtitle  *subtitle.Subtitle
	TimeRange TimeRange
}

// appendTRVals converts subtitles to subtitle + time range pairs.
func (m *FuzzyTimeRangeSubtitleMatcher) appendTRVals(subs []*subtitle.Subtitle) []SubtitleWithTimeRange {
	var result []SubtitleWithTimeRange
	for _, s := range subs {
		start, _ := subtitle.TimestampToMilliseconds(s.Start)
		end, _ := subtitle.TimestampToMilliseconds(s.End)
		result = append(result, SubtitleWithTimeRange{
			Subtitle:  s,
			TimeRange: TimeRange{Start: start, End: end},
		})
	}
	return result
}

// lcs finds the longest common subsequence with scoring.
func (m *FuzzyTimeRangeSubtitleMatcher) lcs(x, y []SubtitleWithTimeRange) [][2]int {
	lenX := len(x)
	lenY := len(y)

	// Build scoring matrix
	m_ := make([][]float64, lenX+1)
	M := make([][]float64, lenX+1)
	for i := range m_ {
		m_[i] = make([]float64, lenY+1)
		M[i] = make([]float64, lenY+1)
	}

	for i := 1; i <= lenX; i++ {
		for j := 1; j <= lenY; j++ {
			score := m.score(x[i-1].TimeRange, y[j-1].TimeRange)
			m_[i][j] = score
			M[i][j] = maxF(M[i-1][j], M[i][j-1], score+M[i-1][j-1])
		}
	}

	// Backtrack to find pairs
	var pairs [][2]int
	i, j := lenX, lenY

	for i > 0 && j > 0 {
		mScore := M[i][j]
		if mScore == M[i-1][j] {
			i--
		} else if mScore == M[i][j-1] {
			j--
		} else if mScore == (M[i-1][j-1] + m_[i][j]) {
			if m_[i][j] >= 1 {
				pairs = append([][2]int{{i - 1, j - 1}}, pairs...)
			}
			i--
			j--
		} else {
			i--
			j--
		}
	}

	return pairs
}

// score calculates similarity score between two time ranges.
func (m *FuzzyTimeRangeSubtitleMatcher) score(x, y TimeRange) float64 {
	dx := x.End - x.Start
	dy := y.End - y.Start

	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}

	minDur := dx
	if dy < minDur {
		minDur = dy
	}
	maxDur := dx
	if dy > maxDur {
		maxDur = dy
	}

	if maxDur == 0 {
		return 0
	}

	top := float64(minDur) / float64(maxDur)

	xMid := x.Start + (x.End-x.Start)/2
	yMid := y.Start + (y.End-y.Start)/2

	r := float64(absInt64(xMid - yMid)) + 1

	return top * 10000 / r
}

// Helper functions
func maxF(a, b, c float64) float64 {
	if a > b {
		if a > c {
			return a
		}
		return c
	}
	if b > c {
		return b
	}
	return c
}

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// Merge applies all matchers to merge two subtitle lists.
func Merge(subs1, subs2 subtitle.SubtitleList, matchers []SubtitleMatcher) []Block {
	// Convert subtitles to initial blocks
	blocks := []Block{
		{
			Match:   false,
			B1:      subs1,
			B2:      subs2,
			PassNum: 0,
		},
	}

	// Apply each matcher
	for i, matcher := range matchers {
		blocks = matcher.Match(i+1, blocks)
	}

	return blocks
}
