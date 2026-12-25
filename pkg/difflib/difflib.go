package difflib

import (
	"sort"
	"strings"
)

// Match represents a contiguous matching block between two sequences:
// a[A : A+Size] == b[B : B+Size].
type Match struct {
	A    int
	B    int
	Size int
}

// OpCode describes how to turn a[I1:I2] into b[J1:J2].
// Tag is one of "replace", "delete", "insert", or "equal".
type OpCode struct {
	Tag string
	I1  int
	I2  int
	J1  int
	J2  int
}

// SequenceMatcher mirrors Python's difflib.SequenceMatcher for any comparable slice.
type SequenceMatcher[T comparable] struct {
	isJunk         func(T) bool
	autoJunk       bool
	a              []T
	b              []T
	b2j            map[T][]int
	bJunk          map[T]bool
	bPopular       map[T]bool
	fullBCount     map[T]int
	matchingBlocks []Match
	opCodes        []OpCode
}

// NewSequenceMatcher creates a new SequenceMatcher with autojunk enabled by default,
// matching Python's difflib.SequenceMatcher(isjunk, a, b, autojunk=True).
func NewSequenceMatcher[T comparable](isJunk func(T) bool, a, b []T) *SequenceMatcher[T] {
	sm := &SequenceMatcher[T]{
		isJunk:   isJunk,
		autoJunk: true,
	}
	sm.SetSeqs(a, b)
	return sm
}

// SetSeqs sets both sequences to compare.
func (sm *SequenceMatcher[T]) SetSeqs(a, b []T) {
	sm.SetSeq1(a)
	sm.SetSeq2(b)
}

// SetSeq1 sets the first sequence to compare.
func (sm *SequenceMatcher[T]) SetSeq1(a []T) {
	sm.a = a
	sm.matchingBlocks = nil
	sm.opCodes = nil
}

// SetSeq2 sets the second sequence to compare and rebuilds the index.
func (sm *SequenceMatcher[T]) SetSeq2(b []T) {
	sm.b = b
	sm.matchingBlocks = nil
	sm.opCodes = nil
	sm.fullBCount = nil
	sm.chainB()
}

func (sm *SequenceMatcher[T]) chainB() {
	b := sm.b
	b2j := make(map[T][]int, len(b))
	for i, elt := range b {
		b2j[elt] = append(b2j[elt], i)
	}

	bJunk := make(map[T]bool)
	if sm.isJunk != nil {
		for elt := range b2j {
			if sm.isJunk(elt) {
				bJunk[elt] = true
			}
		}
		for elt := range bJunk {
			delete(b2j, elt)
		}
	}

	bPopular := make(map[T]bool)
	n := len(b)
	if sm.autoJunk && n >= 200 {
		ntest := n/100 + 1
		for elt, idxs := range b2j {
			if len(idxs) > ntest {
				bPopular[elt] = true
			}
		}
		for elt := range bPopular {
			delete(b2j, elt)
		}
	}

	sm.b2j = b2j
	sm.bJunk = bJunk
	sm.bPopular = bPopular
}

// FindLongestMatch finds the longest matching block in a[alo:ahi] and b[blo:bhi].
func (sm *SequenceMatcher[T]) FindLongestMatch(alo, ahi, blo, bhi int) Match {
	a, b, b2j, bJunk := sm.a, sm.b, sm.b2j, sm.bJunk
	bestI, bestJ, bestSize := alo, blo, 0

	j2len := make(map[int]int)
	for i := alo; i < ahi; i++ {
		newJ2Len := make(map[int]int)
		for _, j := range b2j[a[i]] {
			if j < blo {
				continue
			}
			if j >= bhi {
				break
			}
			k := j2len[j-1] + 1
			newJ2Len[j] = k
			if k > bestSize {
				bestI = i - k + 1
				bestJ = j - k + 1
				bestSize = k
			}
		}
		j2len = newJ2Len
	}

	// Extend the best by non-junk elements on each end (matches Python's fix for popular elements).
	for bestI > alo && bestJ > blo && !bJunk[b[bestJ-1]] && a[bestI-1] == b[bestJ-1] {
		bestI--
		bestJ--
		bestSize++
	}
	for bestI+bestSize < ahi && bestJ+bestSize < bhi && !bJunk[b[bestJ+bestSize]] && a[bestI+bestSize] == b[bestJ+bestSize] {
		bestSize++
	}

	// Now extend by junk elements on each end.
	for bestI > alo && bestJ > blo && bJunk[b[bestJ-1]] && a[bestI-1] == b[bestJ-1] {
		bestI--
		bestJ--
		bestSize++
	}
	for bestI+bestSize < ahi && bestJ+bestSize < bhi && bJunk[b[bestJ+bestSize]] && a[bestI+bestSize] == b[bestJ+bestSize] {
		bestSize++
	}

	return Match{A: bestI, B: bestJ, Size: bestSize}
}

// GetMatchingBlocks returns a list of triples describing matching subsequences,
// terminated by the sentinel (len(a), len(b), 0).
func (sm *SequenceMatcher[T]) GetMatchingBlocks() []Match {
	if sm.matchingBlocks != nil {
		return sm.matchingBlocks
	}

	la, lb := len(sm.a), len(sm.b)
	type region struct{ alo, ahi, blo, bhi int }
	queue := []region{{0, la, 0, lb}}
	var matchingBlocks []Match

	for len(queue) > 0 {
		r := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		m := sm.FindLongestMatch(r.alo, r.ahi, r.blo, r.bhi)
		if m.Size > 0 {
			matchingBlocks = append(matchingBlocks, m)
			if r.alo < m.A && r.blo < m.B {
				queue = append(queue, region{r.alo, m.A, r.blo, m.B})
			}
			if m.A+m.Size < r.ahi && m.B+m.Size < r.bhi {
				queue = append(queue, region{m.A + m.Size, r.ahi, m.B + m.Size, r.bhi})
			}
		}
	}

	sort.Slice(matchingBlocks, func(i, j int) bool {
		if matchingBlocks[i].A != matchingBlocks[j].A {
			return matchingBlocks[i].A < matchingBlocks[j].A
		}
		if matchingBlocks[i].B != matchingBlocks[j].B {
			return matchingBlocks[i].B < matchingBlocks[j].B
		}
		return matchingBlocks[i].Size < matchingBlocks[j].Size
	})

	// Collapse adjacent equal blocks.
	var nonAdjacent []Match
	i1, j1, k1 := 0, 0, 0
	for _, m := range matchingBlocks {
		if i1+k1 == m.A && j1+k1 == m.B {
			k1 += m.Size
		} else {
			if k1 > 0 {
				nonAdjacent = append(nonAdjacent, Match{A: i1, B: j1, Size: k1})
			}
			i1, j1, k1 = m.A, m.B, m.Size
		}
	}
	if k1 > 0 {
		nonAdjacent = append(nonAdjacent, Match{A: i1, B: j1, Size: k1})
	}
	nonAdjacent = append(nonAdjacent, Match{A: la, B: lb, Size: 0})

	sm.matchingBlocks = nonAdjacent
	return sm.matchingBlocks
}

// GetOpCodes returns a list of OpCodes describing how to turn a into b.
func (sm *SequenceMatcher[T]) GetOpCodes() []OpCode {
	if sm.opCodes != nil {
		return sm.opCodes
	}

	i, j := 0, 0
	var answer []OpCode
	for _, m := range sm.GetMatchingBlocks() {
		tag := ""
		if i < m.A && j < m.B {
			tag = "replace"
		} else if i < m.A {
			tag = "delete"
		} else if j < m.B {
			tag = "insert"
		}
		if tag != "" {
			answer = append(answer, OpCode{Tag: tag, I1: i, I2: m.A, J1: j, J2: m.B})
		}
		i, j = m.A+m.Size, m.B+m.Size
		if m.Size > 0 {
			answer = append(answer, OpCode{Tag: "equal", I1: m.A, I2: i, J1: m.B, J2: j})
		}
	}

	sm.opCodes = answer
	return sm.opCodes
}

// Ratio returns a measure of the sequences' similarity as a float in [0, 1].
func (sm *SequenceMatcher[T]) Ratio() float64 {
	matches := 0
	for _, m := range sm.GetMatchingBlocks() {
		matches += m.Size
	}
	return calculateRatio(matches, len(sm.a)+len(sm.b))
}

// QuickRatio returns an upper bound on Ratio() relatively quickly.
func (sm *SequenceMatcher[T]) QuickRatio() float64 {
	if sm.fullBCount == nil {
		fullBCount := make(map[T]int, len(sm.b))
		for _, elt := range sm.b {
			fullBCount[elt]++
		}
		sm.fullBCount = fullBCount
	}

	avail := make(map[T]int, len(sm.a))
	matches := 0
	for _, elt := range sm.a {
		var numb int
		if v, ok := avail[elt]; ok {
			numb = v
		} else {
			numb = sm.fullBCount[elt]
		}
		avail[elt] = numb - 1
		if numb > 0 {
			matches++
		}
	}
	return calculateRatio(matches, len(sm.a)+len(sm.b))
}

// RealQuickRatio returns an upper bound on Ratio() very quickly.
func (sm *SequenceMatcher[T]) RealQuickRatio() float64 {
	la, lb := len(sm.a), len(sm.b)
	if la < lb {
		return calculateRatio(la, la+lb)
	}
	return calculateRatio(lb, la+lb)
}

func calculateRatio(matches, length int) float64 {
	if length > 0 {
		return 2.0 * float64(matches) / float64(length)
	}
	return 1.0
}

// StringRatio computes Python's SequenceMatcher(None, a, b).ratio() on Unicode code points.
func StringRatio(a, b string) float64 {
	return NewSequenceMatcher(nil, []rune(a), []rune(b)).Ratio()
}

// IsCharacterJunk mirrors Python's difflib.IS_CHARACTER_JUNK.
func IsCharacterJunk(ch rune) bool {
	return ch == ' ' || ch == '\t'
}

// Differ mirrors Python's difflib.Differ.
type Differ struct {
	lineJunk func(string) bool
	charJunk func(rune) bool
}

// NewDiffer creates a Differ matching Python's Differ(linejunk=None, charjunk=None).
func NewDiffer() *Differ {
	return &Differ{
		lineJunk: nil,
		charJunk: nil,
	}
}

// Compare compares two sequences of lines and produces Differ-style delta lines
// prefixed with "  ", "- ", "+ ", or "? ".
func (d *Differ) Compare(a, b []string) []string {
	cruncher := NewSequenceMatcher(d.lineJunk, a, b)
	var out []string
	for _, op := range cruncher.GetOpCodes() {
		switch op.Tag {
		case "replace":
			out = append(out, d.fancyReplace(a, op.I1, op.I2, b, op.J1, op.J2)...)
		case "delete":
			out = append(out, d.dump("-", a, op.I1, op.I2)...)
		case "insert":
			out = append(out, d.dump("+", b, op.J1, op.J2)...)
		case "equal":
			out = append(out, d.dump(" ", a, op.I1, op.I2)...)
		}
	}
	return out
}

func (d *Differ) dump(tag string, x []string, lo, hi int) []string {
	out := make([]string, 0, hi-lo)
	for i := lo; i < hi; i++ {
		out = append(out, tag+" "+x[i])
	}
	return out
}

func (d *Differ) plainReplace(a []string, alo, ahi int, b []string, blo, bhi int) []string {
	var first, second []string
	if bhi-blo < ahi-alo {
		first = d.dump("+", b, blo, bhi)
		second = d.dump("-", a, alo, ahi)
	} else {
		first = d.dump("-", a, alo, ahi)
		second = d.dump("+", b, blo, bhi)
	}
	return append(first, second...)
}

func (d *Differ) fancyReplace(a []string, alo, ahi int, b []string, blo, bhi int) []string {
	bestRatio := 0.74
	const cutoff = 0.75
	cruncher := NewSequenceMatcher(d.charJunk, nil, nil)
	eqi, eqj := -1, -1
	bestI, bestJ := -1, -1

	for j := blo; j < bhi; j++ {
		bj := b[j]
		bjRunes := []rune(bj)
		cruncher.SetSeq2(bjRunes)
		for i := alo; i < ahi; i++ {
			ai := a[i]
			if ai == bj {
				if eqi == -1 {
					eqi, eqj = i, j
				}
				continue
			}
			cruncher.SetSeq1([]rune(ai))
			if cruncher.RealQuickRatio() > bestRatio &&
				cruncher.QuickRatio() > bestRatio &&
				cruncher.Ratio() > bestRatio {
				bestRatio = cruncher.Ratio()
				bestI, bestJ = i, j
			}
		}
	}

	if bestRatio < cutoff {
		if eqi == -1 {
			return d.plainReplace(a, alo, ahi, b, blo, bhi)
		}
		bestI, bestJ, bestRatio = eqi, eqj, 1.0
	} else {
		eqi = -1
	}

	var out []string
	out = append(out, d.fancyHelper(a, alo, bestI, b, blo, bestJ)...)

	aelt, belt := a[bestI], b[bestJ]
	if eqi == -1 {
		var atags, btags strings.Builder
		cruncher.SetSeqs([]rune(aelt), []rune(belt))
		for _, op := range cruncher.GetOpCodes() {
			la, lb := op.I2-op.I1, op.J2-op.J1
			switch op.Tag {
			case "replace":
				atags.WriteString(strings.Repeat("^", la))
				btags.WriteString(strings.Repeat("^", lb))
			case "delete":
				atags.WriteString(strings.Repeat("-", la))
			case "insert":
				btags.WriteString(strings.Repeat("+", lb))
			case "equal":
				atags.WriteString(strings.Repeat(" ", la))
				btags.WriteString(strings.Repeat(" ", lb))
			}
		}
		out = append(out, d.qformat(aelt, belt, atags.String(), btags.String())...)
	} else {
		out = append(out, "  "+aelt)
	}

	out = append(out, d.fancyHelper(a, bestI+1, ahi, b, bestJ+1, bhi)...)
	return out
}

func (d *Differ) fancyHelper(a []string, alo, ahi int, b []string, blo, bhi int) []string {
	if alo < ahi {
		if blo < bhi {
			return d.fancyReplace(a, alo, ahi, b, blo, bhi)
		}
		return d.dump("-", a, alo, ahi)
	} else if blo < bhi {
		return d.dump("+", b, blo, bhi)
	}
	return nil
}

func (d *Differ) qformat(aLine, bLine, aTags, bTags string) []string {
	var out []string
	aRunes := []rune(aLine)
	bRunes := []rune(bLine)
	common := countLeading(aRunes, '\t')
	if ct := countLeading(bRunes, '\t'); ct < common {
		common = ct
	}
	if ct := countLeading([]rune(aTags[:minInt(common, len(aTags))]), ' '); ct < common {
		common = ct
	}
	if ct := countLeading([]rune(bTags[:minInt(common, len(bTags))]), ' '); ct < common {
		common = ct
	}
	aTags = strings.TrimRight(aTags[minInt(common, len(aTags)):], " \t\n\r")
	bTags = strings.TrimRight(bTags[minInt(common, len(bTags)):], " \t\n\r")

	out = append(out, "- "+aLine)
	if aTags != "" {
		out = append(out, "? "+strings.Repeat("\t", common)+aTags)
	}
	out = append(out, "+ "+bLine)
	if bTags != "" {
		out = append(out, "? "+strings.Repeat("\t", common)+bTags)
	}
	return out
}

func countLeading(line []rune, ch rune) int {
	i := 0
	for i < len(line) && line[i] == ch {
		i++
	}
	return i
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
