package iconargs

import "testing"

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		icon, color string
		ok          bool
	}{
		{"", "", true},
		{"pi pi-bolt", "", true},
		{"", "violet", true},
		{"pi pi-bolt", "orange", true},
		{"pi pi-rocket", "", false},
		{"bolt", "", false},
		{"", "fuchsia", false},
		{"", "#ff0000", false},
	} {
		if err := Check(tc.icon, tc.color); (err == nil) != tc.ok {
			t.Errorf("Check(%q, %q) = %v, want ok=%v", tc.icon, tc.color, err, tc.ok)
		}
	}
}

func TestApply(t *testing.T) {
	icon, color := "pi pi-bolt", "orange"

	// Omitted leaves both alone.
	if err := Apply(map[string]any{}, &icon, &color); err != nil || icon != "pi pi-bolt" || color != "orange" {
		t.Fatalf("omitted: %v %q %q", err, icon, color)
	}

	// Given sets; an empty string clears.
	if err := Apply(map[string]any{"icon": "pi pi-inbox", "color": ""}, &icon, &color); err != nil ||
		icon != "pi pi-inbox" || color != "" {
		t.Fatalf("given: %v %q %q", err, icon, color)
	}

	// A refused value sets nothing, not even the valid one beside it.
	if err := Apply(map[string]any{"icon": "pi pi-rocket", "color": "teal"}, &icon, &color); err == nil ||
		icon != "pi pi-inbox" || color != "" {
		t.Fatalf("refused: %v %q %q", err, icon, color)
	}
}
