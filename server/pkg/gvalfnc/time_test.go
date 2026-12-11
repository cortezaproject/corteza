package gvalfnc

import (
	"fmt"
	"testing"
	"time"
)

func TestQuarter(t *testing.T) {
	for m := 1; m <= 12; m++ {
		in := fmt.Sprintf("2026-%02d-15T12:00:00Z", m)
		want := (m-1)/3 + 1
		t.Run(in, func(t *testing.T) {
			got, err := Quarter(in)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("Quarter(%q) = %d, want %d", in, got, want)
			}
		})
	}

	t.Run("time.Time on a quarter boundary", func(t *testing.T) {
		for _, c := range []struct {
			in   time.Time
			want int
		}{
			{time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC), 1},
			{time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC), 2},
			{time.Date(2026, time.September, 30, 23, 59, 59, 0, time.UTC), 3},
			{time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC), 4},
		} {
			if got, err := Quarter(c.in); err != nil || got != c.want {
				t.Errorf("Quarter(%v) = %d, %v, want %d", c.in, got, err, c.want)
			}
		}
	})

	t.Run("unexpected input type", func(t *testing.T) {
		if _, err := Quarter(42); err == nil {
			t.Error("expected an error for an int input")
		}
	})
}
