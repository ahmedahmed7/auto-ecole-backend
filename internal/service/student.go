package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type studentService struct{ repo port.StudentRepository }

func NewStudentService(repo port.StudentRepository) port.StudentService {
	return &studentService{repo: repo}
}

func (s *studentService) Create(moniteurID, nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, lunette bool, observation string) (domain.Candidat, error) {
	if moniteurID == "" {
		return domain.Candidat{}, errors.New("moniteur_id is required")
	}
	if nom == "" || prenom == "" || cin == "" {
		return domain.Candidat{}, errors.New("nom, prenom and cin are required")
	}
	if dateNaissance.IsZero() {
		return domain.Candidat{}, errors.New("date_naissance is required")
	}
	id := newID()
	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}
	return s.repo.Save(domain.Candidat{
		ID:          id,
		MoniteurID:  moniteurID,
		Lunette:     lunette,
		Observation: observation,
		Utilisateur: domain.Utilisateur{
			ID:            id,
			RoleType:      "candidat",
			Nom:           nom,
			Prenom:        prenom,
			DateNaissance: dateNaissance,
			Cin:           cin,
			Email:         emailPtr,
			NumTelephone:  numTelephone,
			Roles:         []string{"ROLE_CANDIDAT"},
			Password:      "",
		},
	})
}

func (s *studentService) Get(moniteurID, id string) (domain.Candidat, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Candidat{}, err
	}
	if c.MoniteurID != moniteurID {
		return domain.Candidat{}, errors.New("candidat not found")
	}
	return c, nil
}

func (s *studentService) Update(moniteurID, id, nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, lunette bool, observation string) (domain.Candidat, error) {
	if id == "" {
		return domain.Candidat{}, errors.New("id is required")
	}
	if moniteurID == "" {
		return domain.Candidat{}, errors.New("moniteur_id is required")
	}
	if nom == "" || prenom == "" || cin == "" {
		return domain.Candidat{}, errors.New("nom, prenom and cin are required")
	}
	if dateNaissance.IsZero() {
		return domain.Candidat{}, errors.New("date_naissance is required")
	}

	existing, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Candidat{}, errors.New("candidat not found")
	}
	if existing.MoniteurID != moniteurID {
		return domain.Candidat{}, errors.New("candidat not found")
	}

	existing.Lunette = lunette
	existing.Observation = observation
	existing.Utilisateur.Nom = nom
	existing.Utilisateur.Prenom = prenom
	existing.Utilisateur.Cin = cin
	existing.Utilisateur.DateNaissance = dateNaissance
	existing.Utilisateur.NumTelephone = numTelephone
	if email != "" {
		existing.Utilisateur.Email = &email
	} else {
		existing.Utilisateur.Email = nil
	}

	return s.repo.Save(existing)
}

func (s *studentService) List(moniteurID string) ([]domain.Candidat, error) {
	return s.repo.FindAll(moniteurID)
}

func (s *studentService) Delete(moniteurID, id string) error {
	return s.repo.Delete(id, moniteurID)
}
