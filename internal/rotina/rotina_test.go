package rotina

import (
	"strings"
	"testing"
)

func TestValidacao(t *testing.T) {
	const id = "11111111-1111-1111-1111-111111111111"
	grams, zero := 80, 0
	meal := Item{Dog: id, Grams: &grams}
	walk := Item{Dog: id}
	for _, tc := range []struct {
		kind string
		dogs []Item
		ok   bool
	}{
		{"refeicao", []Item{meal}, true},
		{"passeio", []Item{walk}, true},
		{"passeio", []Item{meal}, false},
		{"passeio", []Item{{Dog: id, Confirm: id}}, false},
		{"passeio", nil, false},
		{"refeicao", []Item{walk}, false},
		{"refeicao", []Item{meal, meal}, false},
		{"refeicao", []Item{{Dog: id, Grams: &zero}}, false},
		{"refeicao", []Item{{Dog: id, Grams: &grams, Confirm: "sim"}}, false},
		{"medicamento", []Item{walk}, false},
	} {
		r := Request{Group: id, Key: strings.Repeat("a", 32), Kind: tc.kind, Dogs: tc.dogs}
		if err := r.validate(); (err == nil) != tc.ok {
			t.Errorf("%+v, erro %v", r, err)
		}
	}
}
