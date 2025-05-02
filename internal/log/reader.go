package log

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ahhzaky/mklog/internal/config"
	"github.com/ahhzaky/mklog/pkg/types"
)

// readLogEntries reads all entries from the log file
func ReadLogEntries() ([]types.LogEntry, error) {
	file, err := os.Open(config.LogFileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var entries []types.LogEntry
	isFirstLine := true

	for scanner.Scan() {
		line := scanner.Text()
		// Skip the header line
		if isFirstLine {
			isFirstLine = false
			continue
		}

		// Parse log entry
		entry, err := parseLogEntry(line)
		if err != nil {
			continue // Skip malformed entries
		}
		entries = append(entries, entry)
	}

	// Sort entries in reverse chronological order (newest first)
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	return entries, scanner.Err()
}

// parseLogEntry parses a log line into a LogEntry struct
func parseLogEntry(line string) (types.LogEntry, error) {
	var entry types.LogEntry

	// Simple parsing based on brackets
	timestampStart := strings.Index(line, "[")
	timestampEnd := strings.Index(line, "]")
	if timestampStart == -1 || timestampEnd == -1 || timestampStart >= timestampEnd {
		return entry, fmt.Errorf("invalid timestamp format")
	}
	entry.Timestamp = line[timestampStart+1 : timestampEnd]

	// Extract status
	statusStart := strings.Index(line[timestampEnd+1:], "[") + timestampEnd + 1
	statusEnd := strings.Index(line[statusStart:], "]") + statusStart
	if statusStart == -1 || statusEnd == -1 || statusStart >= statusEnd {
		return entry, fmt.Errorf("invalid status format")
	}
	entry.Status = line[statusStart+1 : statusEnd]

	// Extract comment
	commentStart := strings.Index(line[statusEnd+1:], "[") + statusEnd + 1
	commentEnd := strings.Index(line[commentStart:], "]") + commentStart
	if commentStart == -1 || commentEnd == -1 || commentStart >= commentEnd {
		return entry, fmt.Errorf("invalid comment format")
	}
	// Remove quotes from comment
	comment := line[commentStart+1 : commentEnd]
	entry.Comment = strings.Trim(comment, "\"")

	// Extract description
	descStart := strings.Index(line[commentEnd+1:], "[") + commentEnd + 1
	descEnd := strings.Index(line[descStart:], "]") + descStart
	if descStart == -1 || descEnd == -1 || descStart >= descEnd {
		return entry, fmt.Errorf("invalid description format")
	}
	// Remove quotes from description
	description := line[descStart+1 : descEnd]
	entry.Description = strings.Trim(description, "\"")

	return entry, nil
}
