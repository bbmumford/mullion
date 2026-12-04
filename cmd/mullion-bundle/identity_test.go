package main

import (
	"slices"
	"strings"
	"testing"
)

// The identity pickers read identities, which a background goroutine fills at
// startup. Until it ends, a picker must say it is loading and stay closed
// rather than offer "Automatic" over a list that has not arrived.
func TestIdentityPickersWaitForTheBackgroundLoad(t *testing.T) {
	devID := func(id string) bool { return strings.Contains(id, "Developer ID Application") }
	ids := []string{"Apple Development: A (1)", "Developer ID Application: B (2)"}

	label, offer, open := identityChoices("", "Automatic", false, nil, devID)
	if label != identityLoadingLabel || open || offer != nil {
		t.Errorf("before the load: label %q, offer %v, open %v; want %q, nothing offered, closed",
			label, offer, open, identityLoadingLabel)
	}
	if label, _, open := identityChoices(ids[1], "Automatic", false, nil, devID); label != ids[1] || open {
		t.Errorf("a pin before the load: label %q, open %v; want the pin, closed", label, open)
	}

	label, offer, open = identityChoices("", "Automatic (first Developer ID Application)", true, ids, devID)
	if label != "Automatic (first Developer ID Application)" || !open || !slices.Equal(offer, ids[1:]) {
		t.Errorf("after the load: label %q, offer %v, open %v; want the automatic label, %v, open",
			label, offer, open, ids[1:])
	}
	if _, offer, _ := identityChoices("", "Automatic", true, ids, nil); !slices.Equal(offer, ids) {
		t.Errorf("a picker that accepts every identity offers %v, want %v", offer, ids)
	}
}
