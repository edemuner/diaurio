package caes

import (
	"strings"
	"testing"
	"time"
)

func TestAge(t *testing.T) {
	for day, want := range map[string]string{"2026-12-15": "2 anos", "2026-12-14": "1 ano", "2025-01-15": "1 mês", "2024-12-15": "menos de 1 mês"} {
		birth, _ := time.Parse(time.DateOnly, "2024-12-15")
		today, _ := time.Parse(time.DateOnly, day)
		if got := age(birth, today); got != want {
			t.Errorf("%s: %s", day, got)
		}
	}
}
func TestWeight(t *testing.T) {
	for value, want := range map[string]int{"0,001": 1, "12.310": 12310, "1": 1000, "-1": 0, "0": 0, "1.5555": 0, "NaN": 0} {
		if grams(value) != want {
			t.Error(value)
		}
	}
}
func TestInvalidPhoto(t *testing.T) {
	if _, err := (Service{Dir: t.TempDir()}).save(strings.NewReader("texto")); err != InvalidPhoto {
		t.Fatal(err)
	}
}
