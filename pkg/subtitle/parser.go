package subtitle

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var timestampRangeRe = regexp.MustCompile(`^\d{1,2}:\d{2}:\d{2}\.\d{3},\d{1,2}:\d{2}:\d{2}\.\d{3}$`)

// Subtitle represents a single subtitle/caption with start time, end time, and text.
type Subtitle struct {
	Start string
	End   string
	Text  []string
}

// SubtitleList represents a list of subtitles.
type SubtitleList []*Subtitle

// ParseSBV parses an SBV (SubRip Video) subtitle file and returns a list of subtitles.
// SBV format uses comma-separated timestamp ranges (H:MM:SS.mmm,H:MM:SS.mmm or HH:MM:SS.mmm,HH:MM:SS.mmm)
// and normalizes timestamps to HH:MM:SS.mmm. Empty subtitle blocks are skipped.
func ParseSBV(filePath string) (SubtitleList, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var subtitles SubtitleList
	scanner := bufio.NewScanner(file)
	// Allow long subtitle lines if encountered.
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		if firstLine {
			line = strings.TrimPrefix(line, "\ufeff")
			firstLine = false
		}

		// Check if line is a timestamp range
		if isTimestampRange(line) {
			start, end, err := parseTimestamps(line)
			if err != nil {
				continue
			}

			// Collect text lines until the next blank line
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

// isTimestampRange checks if a line contains a valid timestamp range (H:MM:SS.mmm,H:MM:SS.mmm or HH:MM:SS.mmm,HH:MM:SS.mmm).
func isTimestampRange(line string) bool {
	return timestampRangeRe.MatchString(strings.TrimSpace(line))
}

// parseTimestamps extracts start and end timestamps from a timestamp range line.
// Normalizes them to 2-digit format (HH:MM:SS.mmm).
func parseTimestamps(line string) (string, string, error) {
	parts := strings.Split(strings.TrimSpace(line), ",")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid timestamp format")
	}
	start := normalizeTimestamp(strings.TrimSpace(parts[0]))
	end := normalizeTimestamp(strings.TrimSpace(parts[1]))
	return start, end, nil
}

// normalizeTimestamp converts a timestamp to HH:MM:SS.mmm format with 2-digit hours.
func normalizeTimestamp(ts string) string {
	ms, err := TimestampToMilliseconds(ts)
	if err != nil {
		return ts
	}
	return MillisecondsToTimestamp(ms)
}

// TimestampToMilliseconds converts a timestamp string (H:MM:SS.mmm or HH:MM:SS.mmm) to milliseconds.
func TimestampToMilliseconds(ts string) (int64, error) {
	hmsAndMS := strings.Split(ts, ".")
	if len(hmsAndMS) != 2 {
		return 0, fmt.Errorf("invalid timestamp format: %q", ts)
	}

	hmsParts := strings.Split(hmsAndMS[0], ":")
	if len(hmsParts) != 3 {
		return 0, fmt.Errorf("invalid timestamp format: %q", ts)
	}

	hours, err := strconv.ParseInt(hmsParts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid hours in %q: %w", ts, err)
	}
	minutes, err := strconv.ParseInt(hmsParts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid minutes in %q: %w", ts, err)
	}
	seconds, err := strconv.ParseInt(hmsParts[2], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid seconds in %q: %w", ts, err)
	}
	millis, err := strconv.ParseInt(hmsAndMS[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid milliseconds in %q: %w", ts, err)
	}

	return ((hours*60+minutes)*60+seconds)*1000 + millis, nil
}

// MillisecondsToTimestamp converts milliseconds to a timestamp string (HH:MM:SS.mmm).
func MillisecondsToTimestamp(ms int64) string {
	hours := ms / 3600000
	ms %= 3600000
	minutes := ms / 60000
	ms %= 60000
	seconds := ms / 1000
	milliseconds := ms % 1000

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
