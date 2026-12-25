package matcher

import (
	"math"
	"strings"
	"unicode"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/difflib"
	"github.com/magpie-bridge-brigade/compare-sbv/pkg/subtitle"
)

// Block represents a matching block between two subtitle lists.
// Match: whether the blocks are considered matched.
// B1: subtitles from first file.
// B2: subtitles from second file.
// PassNum: which pass number this was created in.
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

// IdenticalTimeRangeSubtitleMatcher matches subtitles with identical start and end time ranges.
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

// matchBlocks matches subtitles with identical start and end timestamps.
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
				// Exact time range match
				if len(block1) > 0 || len(block2) > 0 {
					result = append(result, Block{Match: false, B1: block1, B2: block2, PassNum: passNum})
					block1, block2 = nil, nil
				}
				result = append(result, Block{Match: true, B1: []*subtitle.Subtitle{s1}, B2: []*subtitle.Subtitle{s2}, PassNum: passNum})
			} else {
				// Same start time, different end time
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

// DiffSubtitleMatcher uses Python-compatible difflib.Differ single-line diffing
// to match similar subtitles across unmatched blocks.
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

// matchBlock mirrors Python's DiffSubtitleMatcher.match for a single unmatched block.
func (m *DiffSubtitleMatcher) matchBlock(passNum int, b1, b2 []*subtitle.Subtitle) []Block {
	lines1 := subtitlesToLines(b1)
	lines2 := subtitlesToLines(b2)

	diff := difflib.NewDiffer().Compare(lines1, lines2)

	var result []Block
	var buf []string
	usable := false

	for _, line := range diff {
		if len(line) < 2 {
			continue
		}
		code := line[0]
		s := line[2:]

		switch code {
		case ' ':
			sub := lineToSubtitle(s)
			result = append(result, Block{
				Match:   true,
				B1:      []*subtitle.Subtitle{sub},
				B2:      []*subtitle.Subtitle{sub},
				PassNum: passNum,
			})
			continue
		case '-', '+':
			buf = append(buf, line)
		case '?':
			if len(buf) == 0 {
				continue
			}
			usable = true
		}

		if usable && len(buf) > 0 {
			lastLine := buf[len(buf)-1]
			if lastLine[0] == '+' {
				if len(buf) > 2 {
					fb1, fb2 := parseDiffToBlocks(buf[:len(buf)-2])
					result = append(result, Block{Match: false, B1: fb1, B2: fb2, PassNum: passNum})
				}
				start := len(buf) - 2
				if start < 0 {
					start = 0
				}
				mb1, mb2 := parseDiffToBlocks(buf[start:])
				result = append(result, Block{Match: true, B1: mb1, B2: mb2, PassNum: passNum})
				usable = false
				buf = nil
			}
		}
	}

	if len(buf) > 0 {
		fb1, fb2 := parseDiffToBlocks(buf)
		result = append(result, Block{Match: false, B1: fb1, B2: fb2, PassNum: passNum})
	}

	return result
}

func parseDiffToBlocks(diff []string) ([]*subtitle.Subtitle, []*subtitle.Subtitle) {
	var b1, b2 []*subtitle.Subtitle
	for _, d := range diff {
		if len(d) < 2 {
			continue
		}
		code := d[0]
		sub := lineToSubtitle(d[2:])
		switch code {
		case ' ':
			b1 = append(b1, sub)
			b2 = append(b2, sub)
		case '-':
			b1 = append(b1, sub)
		case '+':
			b2 = append(b2, sub)
		}
	}
	return b1, b2
}

// FuzzyTimeRangeSubtitleMatcher uses a modified Longest Common Subsequence algorithm
// to fuzzy-match subtitle time ranges.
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

			result = append(result, Block{
				Match:   true,
				B1:      []*subtitle.Subtitle{b1[j1]},
				B2:      []*subtitle.Subtitle{b2[j2]},
				PassNum: passNum,
			})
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

func (m *FuzzyTimeRangeSubtitleMatcher) appendTRVals(subs []*subtitle.Subtitle) []SubtitleWithTimeRange {
	result := make([]SubtitleWithTimeRange, 0, len(subs))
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

func (m *FuzzyTimeRangeSubtitleMatcher) lcs(x, y []SubtitleWithTimeRange) [][2]int {
	lenX := len(x)
	lenY := len(y)

	mScoreMatrix := make([][]float64, lenX+1)
	dp := make([][]float64, lenX+1)
	for i := range mScoreMatrix {
		mScoreMatrix[i] = make([]float64, lenY+1)
		dp[i] = make([]float64, lenY+1)
	}

	for i := 1; i <= lenX; i++ {
		for j := 1; j <= lenY; j++ {
			score := m.score(x[i-1].TimeRange, y[j-1].TimeRange)
			mScoreMatrix[i][j] = score
			dp[i][j] = maxF(dp[i-1][j], dp[i][j-1], score+dp[i-1][j-1])
		}
	}

	var pairs [][2]int
	i, j := lenX, lenY
	for i > 0 && j > 0 {
		mScore := dp[i][j]
		if mScore == dp[i-1][j] {
			i--
		} else if mScore == dp[i][j-1] {
			j--
		} else if mScore == (dp[i-1][j-1] + mScoreMatrix[i][j]) {
			if mScoreMatrix[i][j] >= 1 {
				pairs = append(pairs, [2]int{i - 1, j - 1})
			}
			i--
			j--
		} else {
			break
		}
	}

	// Reverse pairs so they are in ascending order.
	for l, r := 0, len(pairs)-1; l < r; l, r = l+1, r-1 {
		pairs[l], pairs[r] = pairs[r], pairs[l]
	}

	return pairs
}

func (m *FuzzyTimeRangeSubtitleMatcher) score(x, y TimeRange) float64 {
	dx := x.End - x.Start
	dy := y.End - y.Start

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
	xMid := float64(x.Start) + float64(x.End-x.Start)/2.0
	yMid := float64(y.Start) + float64(y.End-y.Start)/2.0
	r := math.Abs(xMid-yMid) + 1.0

	return top * 10000.0 / r
}

func maxF(a, b, c float64) float64 {
	if a >= b && a >= c {
		return a
	}
	if b >= c {
		return b
	}
	return c
}

// normalizeSubtitles strips trailing whitespace from each subtitle line,
// matching Python's sbv_to_block(): lines = [line.rstrip() for line in caption.lines].
func normalizeSubtitles(subs subtitle.SubtitleList) []*subtitle.Subtitle {
	out := make([]*subtitle.Subtitle, len(subs))
	for i, s := range subs {
		lines := make([]string, len(s.Text))
		for j, line := range s.Text {
			lines[j] = strings.TrimRightFunc(line, unicode.IsSpace)
		}
		out[i] = &subtitle.Subtitle{
			Start: s.Start,
			End:   s.End,
			Text:  lines,
		}
	}
	return out
}

func subtitlesToLines(subs []*subtitle.Subtitle) []string {
	lines := make([]string, len(subs))
	for i, s := range subs {
		lines[i] = s.Start + "," + s.End + " " + strings.Join(s.Text, `\n`)
	}
	return lines
}

func lineToSubtitle(line string) *subtitle.Subtitle {
	idx := strings.IndexByte(line, ' ')
	if idx == -1 {
		return &subtitle.Subtitle{}
	}
	tsr := line[:idx]
	rawText := line[idx+1:]
	parts := strings.SplitN(tsr, ",", 2)
	if len(parts) != 2 {
		return &subtitle.Subtitle{}
	}
	return &subtitle.Subtitle{
		Start: parts[0],
		End:   parts[1],
		Text:  strings.Split(rawText, `\n`),
	}
}

// Merge applies all matchers in sequence to merge two subtitle lists.
func Merge(subs1, subs2 subtitle.SubtitleList, matchers []SubtitleMatcher) []Block {
	blocks := []Block{
		{
			Match:   false,
			B1:      normalizeSubtitles(subs1),
			B2:      normalizeSubtitles(subs2),
			PassNum: 0,
		},
	}

	for i, m := range matchers {
		blocks = m.Match(i+1, blocks)
	}

	return blocks
}
