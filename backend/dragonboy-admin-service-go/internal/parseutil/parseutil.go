package parseutil

import "strconv"

// ParseFloatLenient parses a decimal string, returning 0 on error
// (mirror TS `Number(...) || 0`).
func ParseFloatLenient(s string) float64 {
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return 0
}
