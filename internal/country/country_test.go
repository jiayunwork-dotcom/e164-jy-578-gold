package country

import "testing"

func TestLookupByDial(t *testing.T) {
	c, ok := LookupByDial("86")
	if !ok {
		t.Fatalf("expected to find dial code 86")
	}
	if c.ISO != "CN" || c.Name != "China" {
		t.Fatalf("unexpected country for 86: %+v", c)
	}
}

func TestLookupByDialUnknown(t *testing.T) {
	if _, ok := LookupByDial("999"); ok {
		t.Fatalf("did not expect to find dial code 999")
	}
}

func TestLookupByPrefix(t *testing.T) {
	c, ok := LookupByPrefix("861012345678")
	if !ok {
		t.Fatalf("expected to resolve prefix of 861012345678")
	}
	if c.ISO != "CN" {
		t.Fatalf("expected CN, got %s", c.ISO)
	}

	us, ok := LookupByPrefix("12125550199")
	if !ok || us.ISO != "US" {
		t.Fatalf("expected US for 12125550199, got %+v ok=%v", us, ok)
	}
}

func TestLookupByPrefixLongest(t *testing.T) {
	// "1242" must win over the NANP prefix "1".
	c, ok := LookupByPrefix("12425550199")
	if !ok {
		t.Fatalf("expected to resolve 12425550199")
	}
	if c.ISO != "BS" {
		t.Fatalf("expected BS (Bahamas) via longest match, got %s", c.ISO)
	}
}

func TestAllNonNil(t *testing.T) {
	all := All()
	if all == nil {
		t.Fatalf("All() returned nil")
	}
	if len(all) < 40 {
		t.Fatalf("expected at least 40 countries, got %d", len(all))
	}
}
