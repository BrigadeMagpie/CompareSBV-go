package subtitle

import (
	"os"
	"path/filepath"
	"testing"
)

// TestTimestampToMilliseconds tests timestamp parsing.
func TestTimestampToMilliseconds(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{
			name:  "valid timestamp",
			input: "00:00:01.500",
			want:  1500,
		},
		{
			name:  "one hour",
			input: "01:00:00.000",
			want:  3600000,
		},
		{
			name:  "complex time",
			input: "01:23:45.678",
			want:  5025678,
		},
		{
			name:    "invalid format",
			input:   "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TimestampToMilliseconds(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("TimestampToMilliseconds() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("TimestampToMilliseconds() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestMillisecondsToTimestamp tests millisecond to timestamp conversion.
func TestMillisecondsToTimestamp(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{
			name:  "1.5 seconds",
			input: 1500,
			want:  "00:00:01.500",
		},
		{
			name:  "one hour",
			input: 3600000,
			want:  "01:00:00.000",
		},
		{
			name:  "complex time",
			input: 5025678,
			want:  "01:23:45.678",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MillisecondsToTimestamp(tt.input)
			if got != tt.want {
				t.Errorf("MillisecondsToTimestamp() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestParseSBV tests SBV file parsing.
func TestParseSBV(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.sbv")

	// Write test SBV content
	content := `00:00:01.000,00:00:03.000
Hello world

00:00:05.000,00:00:07.000
Second subtitle
Line 2

`

	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Parse the file
	subs, err := ParseSBV(testFile)
	if err != nil {
		t.Fatalf("ParseSBV() error = %v", err)
	}

	// Check results
	if len(subs) != 2 {
		t.Errorf("Expected 2 subtitles, got %d", len(subs))
	}

	// Check first subtitle
	if subs[0].Start != "00:00:01.000" || subs[0].End != "00:00:03.000" {
		t.Errorf("First subtitle time range incorrect")
	}
	if len(subs[0].Text) != 1 || subs[0].Text[0] != "Hello world" {
		t.Errorf("First subtitle text incorrect: %v", subs[0].Text)
	}

	// Check second subtitle
	if subs[1].Start != "00:00:05.000" || subs[1].End != "00:00:07.000" {
		t.Errorf("Second subtitle time range incorrect")
	}
	if len(subs[1].Text) != 2 {
		t.Errorf("Second subtitle should have 2 lines, got %d", len(subs[1].Text))
	}
}

// TestSubtitleMethods tests Subtitle methods.
func TestSubtitleMethods(t *testing.T) {
	sub := &Subtitle{
		Start: "00:00:01.000",
		End:   "00:00:03.000",
		Text:  []string{"Line 1", "Line 2"},
	}

	// Test GetText
	expectedText := "Line 1\nLine 2"
	if sub.GetText() != expectedText {
		t.Errorf("GetText() = %q, want %q", sub.GetText(), expectedText)
	}

	// Test SetText
	sub.SetText("New line 1\nNew line 2\nNew line 3")
	if len(sub.Text) != 3 {
		t.Errorf("SetText() should set 3 lines, got %d", len(sub.Text))
	}
	if sub.Text[0] != "New line 1" {
		t.Errorf("SetText() first line incorrect: %q", sub.Text[0])
	}

	// Test String
	str := sub.String()
	if len(str) == 0 {
		t.Errorf("String() returned empty string")
	}
}

// BenchmarkParseSBV benchmarks SBV file parsing.
func BenchmarkParseSBV(b *testing.B) {
	// Create a test file
	tmpDir := b.TempDir()
	testFile := filepath.Join(tmpDir, "bench.sbv")

	// Create content with many subtitles
	content := ""
	for i := 0; i < 1000; i++ {
		content += "00:00:01.000,00:00:03.000\n"
		content += "Subtitle text line\n\n"
	}

	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		b.Fatalf("Failed to create test file: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseSBV(testFile)
		if err != nil {
			b.Fatalf("ParseSBV() error = %v", err)
		}
	}
}
