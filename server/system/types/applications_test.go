package types

import "testing"

func TestIsProjectsApplication(t *testing.T) {
	cases := map[string]bool{
		"project/":     true,
		"desk/":        true,
		"compliance/":  true,
		"/Compliance":  true,
		" compliance ": true,
		"admin/":       false,
		"app/1":        false,
		"compliance/x": false,
	}
	for url, want := range cases {
		a := &Application{Unify: &ApplicationUnify{Url: url}}
		if got := a.IsProjectsApplication(); got != want {
			t.Errorf("%q: got %v, want %v", url, got, want)
		}
	}
	if (&Application{}).IsProjectsApplication() {
		t.Error("an application without unify settings is not one of them")
	}
}
