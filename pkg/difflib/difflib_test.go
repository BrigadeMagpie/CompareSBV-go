package difflib

import (
	"math"
	"reflect"
	"testing"
)

func TestStringRatio(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want float64
	}{
		{"identical", "hello", "hello", 1.0},
		{"both empty", "", "", 1.0},
		{"one empty", "abc", "", 0.0},
		{"single insert", "abcd", "xabcd", 8.0 / 9.0},
		{"unicode", "你好世界", "你好", 4.0 / 6.0},
		{"python doc example", "ab", "abx", 4.0 / 5.0},
		{"different", "abc", "xyz", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StringRatio(tt.a, tt.b)
			if math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("StringRatio(%q, %q) = %.15f, want %.15f", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestDifferCompare(t *testing.T) {
	a := []string{
		"00:00:01.000,00:00:03.000 Hello world",
		"00:00:04.000,00:00:06.000 Same line",
		"00:00:07.000,00:00:09.000 Only in A",
	}
	b := []string{
		"00:00:01.000,00:00:03.500 Hello world!",
		"00:00:04.000,00:00:06.000 Same line",
		"00:00:10.000,00:00:12.000 Completely different",
	}

	got := NewDiffer().Compare(a, b)
	want := []string{
		"- 00:00:01.000,00:00:03.000 Hello world",
		"?                       ^",
		"+ 00:00:01.000,00:00:03.500 Hello world!",
		"?                       ^              +",
		"  00:00:04.000,00:00:06.000 Same line",
		"- 00:00:07.000,00:00:09.000 Only in A",
		"+ 00:00:10.000,00:00:12.000 Completely different",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Differ.Compare() mismatch:\ngot:  %q\nwant: %q", got, want)
	}
}
