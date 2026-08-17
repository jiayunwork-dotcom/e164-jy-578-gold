package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"e164/internal/country"
	"e164/internal/format"
	"e164/internal/parse"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: e164 <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  normalize <NUMBER>        canonical +<digits> form")
	fmt.Fprintln(os.Stderr, "  country   <NUMBER>        identify country by dial code")
	fmt.Fprintln(os.Stderr, "  fmt       <NUMBER> [mode] render e164|tel|national (default e164)")
}

// reorderArgs moves every flag (tokens starting with '-') to the front so
// Go's flag parser, which stops at the first positional argument, still sees
// flags that appear after positionals.
func reorderArgs(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func main() {
	args := reorderArgs(os.Args[1:])
	fs := flag.NewFlagSet("e164", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		usage()
		os.Exit(2)
	}
	pos := fs.Args()
	if len(pos) == 0 {
		usage()
		os.Exit(2)
	}

	var err error
	switch pos[0] {
	case "normalize":
		err = cmdNormalize(pos[1:])
	case "country":
		err = cmdCountry(pos[1:])
	case "fmt":
		err = cmdFmt(pos[1:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdNormalize(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: e164 normalize <NUMBER>")
	}
	norm, err := parse.Normalize(rest[0])
	if err != nil {
		return err
	}
	fmt.Println(norm)
	return nil
}

func cmdCountry(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: e164 country <NUMBER>")
	}
	norm, err := parse.Normalize(rest[0])
	if err != nil {
		return err
	}
	digits := norm[1:]
	c, ok := country.LookupByPrefix(digits)
	if !ok {
		fmt.Printf("%s\tunknown\n", norm)
		return nil
	}
	fmt.Printf("%s\t%s\t%s\t+%s\n", norm, c.ISO, c.Name, c.Dial)
	return nil
}

func cmdFmt(rest []string) error {
	if len(rest) < 1 {
		return fmt.Errorf("usage: e164 fmt <NUMBER> [e164|tel|national]")
	}
	mode := "e164"
	if len(rest) >= 2 {
		mode = rest[1]
	}
	norm, err := parse.Normalize(rest[0])
	if err != nil {
		return err
	}
	digits := norm[1:]
	c, ok := country.LookupByPrefix(digits)
	if !ok {
		fmt.Println(norm)
		return nil
	}
	national := digits[len(c.Dial):]
	switch mode {
	case "tel":
		fmt.Println(format.FormatTelURI(c.Dial, national))
	case "national":
		fmt.Println(format.FormatNational(national))
	default:
		fmt.Println(format.FormatE164(c.Dial, national))
	}
	return nil
}
