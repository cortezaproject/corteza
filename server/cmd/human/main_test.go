package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The server must resolve timezones on an image without system zone data,
// which only the embedded database guarantees.
func TestServerEmbedsTimezoneData(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}

	for _, pkg := range strings.Split(string(out), "\n") {
		if pkg == "time/tzdata" {
			return
		}
	}

	t.Fatal("the server binary does not embed time/tzdata")
}
