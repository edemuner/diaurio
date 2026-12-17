package web

import (
	"context"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
)

type home struct {
	User   string  `json:"usuario,omitempty"`
	Signed bool    `json:"autenticado"`
	Groups []group `json:"familias"`
}

type group struct {
	Expenses int64               `json:"gastos_centavos"`
	Agenda   []agenda.Occurrence `json:"agenda"`
	People   []familia.Member    `json:"membros"`
	ID       string              `json:"id"`
	Name     string              `json:"nome"`
	Zone     string              `json:"fuso"`
	Today    string              `json:"hoje"`
	Admin    bool                `json:"administrador"`
	Members  []string            `json:"responsaveis"`
	Dogs     []dog               `json:"caes"`
}

// O formato público é independente do JSON de perfil persistido no banco.
type dog struct {
	Latest     []rotina.Activity `json:"ultimas"`
	ID         string            `json:"id"`
	Name       string            `json:"nome"`
	Photo      bool              `json:"foto"`
	Birth      string            `json:"nascimento"`
	Age        string            `json:"idade"`
	Weight     string            `json:"peso"`
	Measured   string            `json:"data"`
	Breed      string            `json:"raca"`
	Sex        string            `json:"sexo"`
	Neutered   string            `json:"castrado"`
	Allergies  string            `json:"alergias"`
	Conditions string            `json:"condicoes"`
	Diet       string            `json:"restricoes"`
	Notes      string            `json:"notas"`
}

func guest() home { return home{Groups: []group{}} }

func (a *application) loadHome(ctx context.Context, user string) (home, error) {
	groups, err := a.service.Groups(ctx, user)
	if err != nil {
		return home{}, err
	}
	view := home{User: user, Signed: true, Groups: make([]group, 0, len(groups))}
	now := time.Now()
	for _, g := range groups {
		loc, err := time.LoadLocation(g.Zone)
		if err != nil {
			return home{}, err
		}
		today := now.In(loc).Format(time.DateOnly)
		dogs, err := a.dogs.List(ctx, user, g.ID, today)
		if err != nil {
			return home{}, err
		}
		latest, err := a.routine.Latest(ctx, user, g.ID, g.Zone)
		if err != nil {
			return home{}, err
		}
		h := group{ID: g.ID, Name: g.Name, Zone: g.Zone, Today: today, Admin: g.Admin, People: g.Members, Dogs: make([]dog, 0, len(dogs))}
		for _, member := range g.Members {
			h.Members = append(h.Members, member.Name)
		}
		h.Expenses, err = a.expenses.Total(ctx, user, g.ID, now.In(loc))
		if err != nil {
			return home{}, err
		}
		h.Agenda, err = a.schedule.List(ctx, user, g.ID, now.In(loc))
		if err != nil {
			return home{}, err
		}
		for _, d := range dogs {
			h.Dogs = append(h.Dogs, dog{
				Latest: append([]rotina.Activity{}, latest[d.ID]...), ID: d.ID, Name: d.Name, Photo: d.Photo, Birth: d.Birth, Age: d.Age, Weight: d.Weight, Measured: d.Measured,
				Breed: d.Breed, Sex: d.Sex, Neutered: d.Neutered, Allergies: d.Allergies, Conditions: d.Conditions, Diet: d.Diet, Notes: d.Notes,
			})
		}
		view.Groups = append(view.Groups, h)
	}
	return view, nil
}
