package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseByteCount accepts plain decimal integers, including zero.
func parseByteCount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("enter a non-negative whole number of bytes")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("enter a non-negative whole number of bytes (no commas or decimal points)")
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("byte count is too large")
	}
	return n, nil
}
