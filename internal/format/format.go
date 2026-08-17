// Package format renders E.164 numbers in different display formats.
package format

import "fmt"

// FormatE164 renders "+<cc><national>".
func FormatE164(cc, national string) string {
	return "+" + cc + national
}

// FormatTelURI renders an RFC 3966 tel URI "tel:+<cc><national>".
func FormatTelURI(cc, national string) string {
	return "tel:+" + cc + national
}

// FormatNational renders a human-friendly national number using simple
// grouping for common lengths, falling back to the raw digits otherwise.
func FormatNational(national string) string {
	n := len(national)
	switch {
	case n == 10:
		return fmt.Sprintf("(%s) %s-%s", national[:3], national[3:6], national[6:])
	case n == 7:
		return national[:3] + "-" + national[3:]
	case n == 11:
		return fmt.Sprintf("%s %s %s", national[:3], national[3:7], national[7:])
	default:
		return national
	}
}
