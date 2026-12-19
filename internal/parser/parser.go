package parser

import (
	"regexp"
	"strconv"
	"strings"

	"task-todo/internal/apperr"
)

// tokenPattern matches an optional decimal number plus a unit suffix (d, h, m, min).
var tokenPattern = regexp.MustCompile(`^(\d+(?:\.\d+)?)(d|h|m(?:in)?)$`)

// ParseDuration converts a human-friendly duration string to total seconds.
// Accepts: "30m", "2h", "1d", "2h 30m", "1.5h", "1d 4h", "90min".
// Returns: total_seconds, error.
func ParseDuration(input string) (int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, apperr.New(apperr.CodeDurationEmpty, "empty duration string")
	}

	// Tokenize by spaces
	tokens := strings.Fields(trimmed)
	if len(tokens) == 0 {
		return 0, apperr.New(apperr.CodeDurationEmpty, "empty duration string")
	}

	total := 0
	for _, token := range tokens {
		n, err := parseToken(token)
		if err != nil {
			return 0, err
		}
		total += n
	}

	return total, nil
}

// parseToken extracts the numeric value from a single token like "2h", "30m", "1.5h", "1d".
func parseToken(token string) (int, error) {
	matches := tokenPattern.FindStringSubmatch(token)
	if matches == nil {
		return 0, apperr.New(apperr.CodeDurationTokenInvalid, "invalid duration token %q", token)
	}

	valueStr := matches[1]
	unit := matches[2]

	// Reject negative numbers (regex only matches digits + optional decimal)
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil || value < 0 {
		return 0, apperr.New(apperr.CodeDurationNumberInvalid, "invalid number in duration %q", valueStr)
	}

	switch unit {
	case "d":
		return int(value * 28800), nil // 1 day = 8 hours
	case "h":
		return int(value * 3600), nil
	case "m", "min":
		return int(value * 60), nil
	default:
		return 0, apperr.New(apperr.CodeDurationUnitInvalid, "unknown duration unit %q", unit)
	}
}
