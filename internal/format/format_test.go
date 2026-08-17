package format

import "testing"

func TestFormatE164(t *testing.T) {
	if got := FormatE164("86", "1012345678"); got != "+861012345678" {
		t.Fatalf("expected +861012345678, got %q", got)
	}
}

func TestFormatTelURI(t *testing.T) {
	if got := FormatTelURI("1", "2125550199"); got != "tel:+12125550199" {
		t.Fatalf("expected tel:+12125550199, got %q", got)
	}
}

func TestFormatNational10(t *testing.T) {
	if got := FormatNational("2125550199"); got != "(212) 555-0199" {
		t.Fatalf("expected (212) 555-0199, got %q", got)
	}
}

func TestFormatNational7(t *testing.T) {
	if got := FormatNational("5550199"); got != "555-0199" {
		t.Fatalf("expected 555-0199, got %q", got)
	}
}

func TestFormatNationalDefault(t *testing.T) {
	if got := FormatNational("123456789"); got != "123456789" {
		t.Fatalf("expected passthrough, got %q", got)
	}
}
