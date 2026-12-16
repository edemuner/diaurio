package web

import (
	"context"

	"github.com/edemuner/diaurio/internal/caes"
	"github.com/edemuner/diaurio/internal/rotina"
)

type home struct {
	Signed bool    `json:"autenticado"`
	Groups []group `json:"familias"`
}

type group struct {
	ID      string   `json:"id"`
	Name    string   `json:"nome"`
	Zone    string   `json:"fuso"`
	Today   string   `json:"hoje"`
	Admin   bool     `json:"administrador"`
	Members []string `json:"responsaveis"`
	Dogs    []dog    `json:"caes"`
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
	view := home{Signed: true, Groups: make([]group, 0, len(groups))}
	for _, g := range groups {
		today, err := caes.Today(g.Zone)
		if err != nil {
			return home{}, err
		}
		dogs, err := a.dogs.List(ctx, user, g.ID, today)
		if err != nil {
			return home{}, err
		}
		latest, err := a.routine.Latest(ctx, user, g.ID, g.Zone)
		if err != nil {
			return home{}, err
		}
		h := group{ID: g.ID, Name: g.Name, Zone: g.Zone, Today: today, Admin: g.Admin, Members: g.Members, Dogs: make([]dog, 0, len(dogs))}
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
