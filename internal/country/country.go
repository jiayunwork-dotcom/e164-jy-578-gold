// Package country provides a small embedded table of ITU dial codes and
// helpers to resolve a country from the digits of an E.164 number.
package country

import "sort"

// Country describes one dial-code entry.
type Country struct {
	ISO    string // ISO 3166-1 alpha-2
	Name   string
	Dial   string // ITU dial code, digits only
	MinLen int    // typical national-number length (lower bound)
	MaxLen int    // typical national-number length (upper bound)
}

var byDial = map[string]Country{
	"1":    {"US", "United States / Canada (NANP)", "1", 10, 10},
	"1242": {"BS", "Bahamas", "1242", 7, 7},
	"1246": {"BB", "Barbados", "1246", 7, 7},
	"44":   {"GB", "United Kingdom", "44", 10, 10},
	"86":   {"CN", "China", "86", 11, 11},
	"81":   {"JP", "Japan", "81", 10, 11},
	"82":   {"KR", "Korea (Republic of)", "82", 9, 11},
	"49":   {"DE", "Germany", "49", 10, 12},
	"33":   {"FR", "France", "33", 9, 10},
	"7":    {"RU", "Russia", "7", 10, 10},
	"91":   {"IN", "India", "91", 10, 10},
	"61":   {"AU", "Australia", "61", 9, 10},
	"55":   {"BR", "Brazil", "55", 10, 11},
	"65":   {"SG", "Singapore", "65", 8, 8},
	"852":  {"HK", "Hong Kong, China", "852", 8, 8},
	"886":  {"TW", "Taiwan, China", "886", 9, 9},
	"39":   {"IT", "Italy", "39", 9, 11},
	"34":   {"ES", "Spain", "34", 9, 9},
	"31":   {"NL", "Netherlands", "31", 9, 9},
	"46":   {"SE", "Sweden", "46", 7, 10},
	"41":   {"CH", "Switzerland", "41", 9, 9},
	"52":   {"MX", "Mexico", "52", 10, 10},
	"27":   {"ZA", "South Africa", "27", 9, 10},
	"20":   {"EG", "Egypt", "20", 10, 11},
	"971":  {"AE", "United Arab Emirates", "971", 9, 9},
	"966":  {"SA", "Saudi Arabia", "966", 9, 9},
	"66":   {"TH", "Thailand", "66", 9, 9},
	"62":   {"ID", "Indonesia", "62", 9, 12},
	"60":   {"MY", "Malaysia", "60", 9, 10},
	"63":   {"PH", "Philippines", "63", 10, 10},
	"64":   {"NZ", "New Zealand", "64", 8, 10},
	"48":   {"PL", "Poland", "48", 9, 9},
	"90":   {"TR", "Turkey", "90", 10, 10},
	"30":   {"GR", "Greece", "30", 10, 10},
	"351":  {"PT", "Portugal", "351", 9, 9},
	"353":  {"IE", "Ireland", "353", 9, 9},
	"43":   {"AT", "Austria", "43", 10, 11},
	"32":   {"BE", "Belgium", "32", 9, 9},
	"45":   {"DK", "Denmark", "45", 8, 8},
	"358":  {"FI", "Finland", "358", 9, 10},
	"47":   {"NO", "Norway", "47", 8, 9},
	"420":  {"CZ", "Czechia", "420", 9, 9},
	"36":   {"HU", "Hungary", "36", 9, 9},
	"972":  {"IL", "Israel", "972", 9, 9},
}

// LookupByDial returns the country for an exact dial code.
func LookupByDial(dial string) (Country, bool) {
	c, ok := byDial[dial]
	return c, ok
}

// LookupByPrefix finds the country whose dial code is the longest prefix of
// the given digit string (the digits after the E.164 '+'). It returns the
// longest match so e.g. "1242..." resolves to Bahamas rather than NANP "1".
func LookupByPrefix(digits string) (Country, bool) {
	best := Country{}
	found := false
	for i := len(digits); i >= 1; i-- {
		if c, ok := byDial[digits[:i]]; ok {
			best = c
			found = true
			break
		}
	}
	return best, found
}

// All returns every known country. The result is never nil.
func All() []Country {
	out := make([]Country, 0, len(byDial))
	for _, c := range byDial {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dial < out[j].Dial })
	return out
}
