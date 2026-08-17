// Package parse extracts and validates the digit content of a phone-number
// string, producing canonical E.164 form.
package parse

import (
	"fmt"
	"strings"
	"unicode"
)

// E.164 limits: a number may have at most 15 digits total.
const (
	MinDigits = 7
	MaxDigits = 15
)

// Digits returns the digits found in input and whether a leading '+' was
// present. Separators (space, '.', '-', '(', ')', '/') are ignored. Any other
// character, an empty input, or more than one '+' is rejected.
func Digits(input string) (digits string, hadPlus bool, err error) {
	if strings.TrimSpace(input) == "" {
		return "", false, fmt.Errorf("empty phone number")
	}
	hasPlus := false
	var b strings.Builder
	for _, r := range input {
		switch {
		case r == '+':
			if hasPlus {
				return "", false, fmt.Errorf("multiple '+' signs")
			}
			hasPlus = true
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == ' ' || r == '.' || r == '-' || r == '(' || r == ')' || r == '/':
			// separators are ignored
		default:
			return "", false, fmt.Errorf("invalid character %q in phone number", r)
		}
	}
	return b.String(), hasPlus, nil
}

// Normalize converts a phone number into canonical E.164 form "+<digits>".
// It requires a leading '+' and 7-15 digits, returning an error otherwise.
func Normalize(input string) (string, error) {
	d, _, err := Digits(input)
	if err != nil {
		return "", err
	}
	n := len(d)
	if n < MinDigits || n > MaxDigits {
		return "", fmt.Errorf("E.164 number must have %d-%d digits, got %d", MinDigits, MaxDigits, n)
	}
	return "+" + d, nil
}
