package saude

import "testing"

func TestDose(t *testing.T) {
	for _, tc := range []struct {
		dose, unit string
		valid      bool
	}{
		{"0,000001", "mL", true}, {"999999999.999999", "mg", true}, {"001", "unidade", true},
		{"0", "mL", false}, {"0.000", "mg", false}, {"-1", "mg", false}, {"1e3", "mg", false},
		{"1,2.3", "mg", false}, {"1000000000", "mg", false}, {"0.0000001", "mg", false},
		{"1", "  ", false}, {"1", "mg\x00", false}, {"1", "123456789012345678901234567890123", false},
	} {
		if err := (Treatment{Dose: tc.dose, Unit: tc.unit}).validate(); (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
