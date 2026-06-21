package subtitle

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// Subtitle represents a single subtitle/caption with start time, end time, and text.
type Subtitle struct {
	Start string
	End   string
	Text  []string
}

// SubtitleList represents a list of subtitles.
type SubtitleList []*Subtitle

// ParseSBV parses an SBV (SubRip Video) subtitle file and returns a list of subtitles.
// SBV format similar to WebVTT but with different timestamp format (HH:MM:SS.mmm).
func ParseSBV(filePath string) (SubtitleList, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var subtitles SubtitleList
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		// Check if line is a timestamp range
		if isTimestampRange(line) {
			start, end, err := parseTimestamps(line)
			if err != nil {
				continue
			}

			// Collect text lines
			var textLines []string
			for scanner.Scan() {
				textLine := scanner.Text()
				if textLine == "" {
					break
				}
				textLines = append(textLines, textLine)
			}

			if len(textLines) > 0 {
				subtitles = append(subtitles, &Subtitle{
					Start: start,
					End:   end,
					Text:  textLines,
				})
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return subtitles, nil
}

// isTimestampRange checks if a line contains a valid timestamp range (HH:MM:SS.mmm,HH:MM:SS.mmm).
func isTimestampRange(line string) bool {
	// Pattern: HH:MM:SS.mmm,HH:MM:SS.mmm
	pattern := `^\d{2}:\d{2}:\d{2}\.\d{3},\d{2}:\d{2}:\d{2}\.\d{3}`
	matched, _ := regexp.MatchString(pattern, line)
	return matched
}

// parseTimestamps extracts start and end timestamps from a timestamp range line.
func parseTimestamps(line string) (string, string, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid timestamp format")
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}

// TimestampToMilliseconds converts a timestamp string (HH:MM:SS.mmm) to milliseconds.
func TimestampToMilliseconds(ts string) (int64, error) {
	parts := strings.Split(ts, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid timestamp format")
	}

	var hours, minutes int64
	var seconds float64
	_, err := fmt.Sscanf(parts[0], "%d", &hours)
	if err != nil {
		return 0, err
	}
	_, err = fmt.Sscanf(parts[1], "%d", &minutes)
	if err != nil {
		return 0, err
	}
	_, err = fmt.Sscanf(parts[2], "%f", &seconds)
	if err != nil {
		return 0, err
	}

	totalMS := (hours*60+minutes)*60*1000 + int64(seconds*1000)
	return totalMS, nil
}

// MillisecondsToTimestamp converts milliseconds to a timestamp string (HH:MM:SS.mmm).
func MillisecondsToTimestamp(ms int64) string {
	duration := time.Duration(ms) * time.Millisecond
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60
	milliseconds := int(duration.Milliseconds()) % 1000

	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, seconds, milliseconds)
}

// String returns the subtitle as a formatted string.
func (s *Subtitle) String() string {
	return fmt.Sprintf("%s,%s\n%s", s.Start, s.End, strings.Join(s.Text, "\n"))
}

// GetText returns the full text of the subtitle (newline-joined).
func (s *Subtitle) GetText() string {
	return strings.Join(s.Text, "\n")
}

// SetText sets the text of the subtitle from a string (splitting by newlines).
func (s *Subtitle) SetText(text string) {
	s.Text = strings.Split(text, "\n")
}
