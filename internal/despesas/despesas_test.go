package despesas

import (
	"slices"
	"testing"
	"time"
)

func TestCentavos(t *testing.T) {
	for input, want := range map[string]int64{"90": 9000, "1,1": 110, "0.01": 1, "999999999,99": 99999999999, "-1": 0, "0,00": 0, "1.234,56": 0, "0,009": 0, "": 0, "1e4": 0, "1.": 0, "1000000000": 0} {
		if got := cents(input); got != want {
			t.Errorf("%q = %d, esperado %d", input, got, want)
		}
	}
}
func TestRateio(t *testing.T) {
	for total, want := range map[int64][]int64{9000: {3000, 3000, 3000}, 9001: {3001, 3000, 3000}, 9002: {3001, 3001, 3000}, 1: {1, 0, 0}, 5: {5}, 10: {3, 3, 2, 2}} {
		if got := split(total, len(want)); !slices.Equal(got, want) {
			t.Errorf("%d = %v", total, got)
		}
	}
}
func TestDataCivil(t *testing.T) {
	const id = "00000000-0000-0000-0000-000000000001"
	r := Request{Value: "5", Date: "2025-01-01", Category: "Outros", Payer: id, Dogs: []string{id}}
	now := time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC)
	if r.validate(now, cents(r.Value)) != nil || r.validate(now.In(time.FixedZone("UTC-3", -3*3600)), cents(r.Value)) == nil {
		t.Fatal("virada local")
	}
	for _, date := range []string{"0000-01-01", "2024-02-30", "2025-1-1", ""} {
		r.Date = date
		if r.validate(now, cents(r.Value)) == nil {
			t.Error(date)
		}
	}
}
