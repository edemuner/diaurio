package agenda

import (
	"testing"
	"time"
)

func TestRecorrencia(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ start, repeat, want string }{
		{"2026-03-07T08:00", "diaria", "2026-03-08T08:00"},
		{"2026-03-07T08:00", "intervalo", "2026-03-08T09:00"},
		{"2026-03-07T02:30", "diaria", "2026-03-09T02:30"},
		{"2026-10-31T08:00", "intervalo", "2026-11-01T07:00"},
		{"2026-10-31T08:00", "semanal", "2026-11-07T08:00"},
		{"2026-10-31T01:30", "diaria", "2026-11-01T01:30"},
		{"2026-12-31T23:55", "diaria", "2027-01-01T23:55"},
		{"2026-12-31T23:55", "unica", "0001-01-01T00:00"},
	} {
		start, err := time.ParseInLocation(localMinute, tc.start, loc)
		if err != nil {
			t.Fatal(err)
		}
		if got := next(start, start, tc.repeat, 24).Format(localMinute); got != tc.want {
			t.Errorf("%v: %s", tc, got)
		}
	}
}

func TestValidacao(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	task := Task{Title: "Escovar", Start: "2026-03-08T08:00", Repeat: "intervalo", Hours: 6, End: "2026-03-08"}
	if _, err := task.validate(now); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Task){
		func(r *Task) { r.Start = "2026-03-08T02:30" },
		func(r *Task) { r.Start = "2025-01-01T08:30" },
		func(r *Task) { r.End = "2026-03-07" },
		func(r *Task) { r.Repeat = "mensal" },
		func(r *Task) { r.Title = " " },
		func(r *Task) { r.Hours = 0 },
		func(r *Task) { r.Lead = -1 },
	} {
		r := task
		change(&r)
		if _, err := r.validate(now); err == nil {
			t.Errorf("aceitou %+v", r)
		}
	}
}

func TestViradaSemMeiaNoite(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2018, 11, 4, 9, 0, 0, 0, loc)
	start := dayStart(at, 0)
	if start.Format(localMinute) != "2018-11-04T01:00" || !start.Equal(dayStart(at.AddDate(0, 0, -1), 1)) {
		t.Fatal(start)
	}
}
