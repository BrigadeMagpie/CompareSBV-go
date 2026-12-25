package matcher

import (
	"testing"

	"github.com/magpie-bridge-brigade/compare-sbv/pkg/subtitle"
)

func sub(start, end string, lines ...string) *subtitle.Subtitle {
	return &subtitle.Subtitle{Start: start, End: end, Text: lines}
}

func TestIdenticalTimeRangeMatcher(t *testing.T) {
	b1 := subtitle.SubtitleList{
		sub("00:00:01.000", "00:00:03.000", "Old text"),
		sub("00:00:04.000", "00:00:06.000", "Only in 1"),
		sub("00:00:07.000", "00:00:09.000", "Same time diff end 1"),
	}
	b2 := subtitle.SubtitleList{
		sub("00:00:01.000", "00:00:03.000", "New revised text"),
		sub("00:00:07.000", "00:00:10.000", "Same time diff end 2"),
	}

	blocks := Merge(b1, b2, []SubtitleMatcher{NewIdenticalTimeRangeSubtitleMatcher()})
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d: %+v", len(blocks), blocks)
	}
	if !blocks[0].Match || blocks[0].B1[0].GetText() != "Old text" || blocks[0].B2[0].GetText() != "New revised text" {
		t.Errorf("expected identical time ranges to match even with different text, got %+v", blocks[0])
	}
	if blocks[1].Match || len(blocks[1].B1) != 2 || len(blocks[1].B2) != 1 {
		t.Errorf("unexpected unmatched block: %+v", blocks[1])
	}
}

func TestDiffSubtitleMatcher(t *testing.T) {
	b1 := subtitle.SubtitleList{
		sub("00:00:01.000", "00:00:03.000", "Hello world"),
		sub("00:00:04.000", "00:00:06.000", "Same line"),
		sub("00:00:07.000", "00:00:09.000", "Only in A"),
	}
	b2 := subtitle.SubtitleList{
		sub("00:00:01.000", "00:00:03.500", "Hello world!"),
		sub("00:00:04.000", "00:00:06.000", "Same line"),
		sub("00:00:10.000", "00:00:12.000", "Completely different"),
	}

	blocks := Merge(b1, b2, []SubtitleMatcher{NewDiffSubtitleMatcher()})
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d", len(blocks))
	}
	if !blocks[0].Match || len(blocks[0].B1) != 1 || len(blocks[0].B2) != 1 {
		t.Errorf("expected first block matched, got %+v", blocks[0])
	}
	if blocks[0].B1[0].GetText() != "Hello world" || blocks[0].B2[0].GetText() != "Hello world!" {
		t.Errorf("unexpected texts in first block: %q vs %q", blocks[0].B1[0].GetText(), blocks[0].B2[0].GetText())
	}
	if !blocks[1].Match || blocks[1].B1[0].GetText() != "Same line" {
		t.Errorf("expected second block matched, got %+v", blocks[1])
	}
	if blocks[2].Match || len(blocks[2].B1) != 1 || len(blocks[2].B2) != 1 {
		t.Errorf("expected third block unmatched, got %+v", blocks[2])
	}
}

func TestFuzzyTimeRangeMatcher(t *testing.T) {
	b1 := subtitle.SubtitleList{
		sub("00:00:01.000", "00:00:03.000", "First"),
		sub("00:00:10.000", "00:00:12.000", "Far only 1"),
	}
	b2 := subtitle.SubtitleList{
		sub("00:00:01.200", "00:00:03.100", "First shifted"),
		sub("00:00:40.000", "00:00:42.000", "Far only 2"),
	}

	blocks := Merge(b1, b2, []SubtitleMatcher{NewFuzzyTimeRangeSubtitleMatcher()})
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}
	if !blocks[0].Match || blocks[0].B1[0].GetText() != "First" || blocks[0].B2[0].GetText() != "First shifted" {
		t.Errorf("expected shifted subtitle to match, got %+v", blocks[0])
	}
	if blocks[1].Match || len(blocks[1].B1) != 1 || len(blocks[1].B2) != 1 {
		t.Errorf("expected far subtitles unmatched, got %+v", blocks[1])
	}
}

func TestMergeStripsTrailingWhitespace(t *testing.T) {
	b1 := subtitle.SubtitleList{sub("00:00:01.000", "00:00:03.000", "Line 1  ", "Line 2\t")}
	b2 := subtitle.SubtitleList{sub("00:00:01.000", "00:00:03.000", "Line 1", "Line 2")}

	blocks := Merge(b1, b2, []SubtitleMatcher{NewIdenticalTimeRangeSubtitleMatcher()})
	if blocks[0].B1[0].GetText() != "Line 1\nLine 2" {
		t.Errorf("expected trailing whitespace stripped, got %q", blocks[0].B1[0].GetText())
	}
}
