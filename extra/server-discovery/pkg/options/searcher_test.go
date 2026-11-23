package options

import "testing"

func TestSearcherKeepsEveryAllowedRole(t *testing.T) {
	t.Setenv(envKeyClientKey, "key")
	t.Setenv(envKeyClientSecret, "secret")
	t.Setenv(envKeyAllowedRole, "111 222  333")

	o, err := Searcher()
	if err != nil {
		t.Fatal(err)
	}

	for _, role := range []string{"111", "222", "333"} {
		if !o.AllowedRole[role] {
			t.Errorf("role %s is not allowed: %v", role, o.AllowedRole)
		}
	}
	if len(o.AllowedRole) != 3 {
		t.Errorf("expected 3 roles, got %v", o.AllowedRole)
	}
}
