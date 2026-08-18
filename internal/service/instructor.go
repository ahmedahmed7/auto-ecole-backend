package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type instructorService struct {
	repo     port.InstructorRepository
	userRepo port.UserRepository
}

func NewInstructorService(repo port.InstructorRepository, userRepo port.UserRepository) port.InstructorService {
	return &instructorService{repo: repo, userRepo: userRepo}
}

func (s *instructorService) Create(nom, prenom, cin, email, numTelephone, specialite string, dateNaissance, dateValiditePermis, dateValiditeLiscence time.Time) (domain.Moniteur, error) {
	if nom == "" || prenom == "" || cin == "" || specialite == "" {
		return domain.Moniteur{}, errors.New("nom, prenom, cin and specialite are required")
	}
	if dateNaissance.IsZero() || dateValiditePermis.IsZero() || dateValiditeLiscence.IsZero() {
		return domain.Moniteur{}, errors.New("date_naissance and license validity dates are required")
	}
	id := newID()
	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}
	return s.repo.Save(domain.Moniteur{
		ID:                   id,
		DateValiditePermis:   dateValiditePermis,
		DateValiditeLiscence: dateValiditeLiscence,
		Specialite:           specialite,
		Status:               "active",
		Utilisateur: domain.Utilisateur{
			ID:            id,
			RoleType:      "moniteur",
			Nom:           nom,
			Prenom:        prenom,
			DateNaissance: dateNaissance,
			Cin:           cin,
			Email:         emailPtr,
			NumTelephone:  numTelephone,
			Roles:         []string{"ROLE_MONITEUR"},
			Password:      "",
		},
	})
}

func (s *instructorService) Get(id string) (domain.Moniteur, error) {
	return s.repo.FindByID(id)
}

func (s *instructorService) PromoteFromUser(userID, specialite string, dateValiditePermis, dateValiditeLiscence time.Time) (domain.Moniteur, error) {
	if userID == "" {
		return domain.Moniteur{}, errors.New("user_id is required")
	}
	if specialite == "" {
		return domain.Moniteur{}, errors.New("specialite is required")
	}
	if dateValiditePermis.IsZero() || dateValiditeLiscence.IsZero() {
		return domain.Moniteur{}, errors.New("license validity dates are required")
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return domain.Moniteur{}, errors.New("utilisateur introuvable")
	}
	if existing, err := s.repo.FindByID(userID); err == nil {
		if existing.Status == "inactive" {
			existing.DateValiditePermis = dateValiditePermis
			existing.DateValiditeLiscence = dateValiditeLiscence
			existing.Specialite = specialite
			existing.Status = "active"
			existing.Utilisateur = user
			user.RoleType = "moniteur"
			user.Roles = []string{"ROLE_MONITEUR"}
			if _, err := s.userRepo.Save(user); err != nil {
				return domain.Moniteur{}, err
			}
			return s.repo.Save(existing)
		}
		return domain.Moniteur{}, errors.New("profil moniteur existe déjà")
	}
	user.RoleType = "moniteur"
	user.Roles = []string{"ROLE_MONITEUR"}
	if _, err := s.userRepo.Save(user); err != nil {
		return domain.Moniteur{}, err
	}

	return s.repo.Save(domain.Moniteur{
		ID:                   userID,
		DateValiditePermis:   dateValiditePermis,
		DateValiditeLiscence: dateValiditeLiscence,
		Specialite:           specialite,
		Status:               "active",
		Utilisateur:          user,
	})
}

func (s *instructorService) List() ([]domain.Moniteur, error) {
	return s.repo.FindAll()
}

func (s *instructorService) Delete(id string) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return err
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	user.RoleType = "utilisateur"
	user.Roles = []string{"ROLE_USER"}
	if _, err := s.userRepo.Save(user); err != nil {
		return err
	}
	return nil
}
