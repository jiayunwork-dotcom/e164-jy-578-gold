package parse

import "testing"

func TestDigitsSeparators(t *testing.T) {
	d, hadPlus, err := Digits("(86) 10-1234-5678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != "861012345678" {
		t.Fatalf("expected 861012345678, got %q", d)
	}
	if hadPlus {
		t.Fatalf("did not expect a plus sign")
	}
}

func TestDigitsWithPlus(t *testing.T) {
	d, hadPlus, err := Digits("+1 (212) 555-0199")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != "12125550199" {
		t.Fatalf("expected 12125550199, got %q", d)
	}
	if !hadPlus {
		t.Fatalf("expected hadPlus to be true")
	}
}

func TestDigitsInvalidChar(t *testing.T) {
	if _, _, err := Digits("12a3"); err == nil {
		t.Fatalf("expected error for invalid character")
	}
}

func TestDigitsMultiplePlus(t *testing.T) {
	if _, _, err := Digits("++123"); err == nil {
		t.Fatalf("expected error for multiple plus signs")
	}
}

func TestDigitsEmpty(t *testing.T) {
	if _, _, err := Digits("   "); err == nil {
		t.Fatalf("expected error for empty input")
	}
}

func TestNormalizeValid(t *testing.T) {
	got, err := Normalize("+1 (212) 555-0199")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "+12125550199" {
		t.Fatalf("expected +12125550199, got %q", got)
	}
}

func TestNormalizeNoPlus(t *testing.T) {
	if _, err := Normalize("12125550199"); err == nil {
		t.Fatalf("expected error when '+' is missing")
	}
}

func TestNormalizeTooShort(t *testing.T) {
	if _, err := Normalize("+123456"); err == nil {
		t.Fatalf("expected error for too few digits")
	}
}

func TestNormalizeTooLong(t *testing.T) {
	if _, err := Normalize("+1234567890123456"); err == nil {
		t.Fatalf("expected error for too many digits")
	}
}
