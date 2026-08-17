package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type vehiculeService struct{ repo port.VehiculeRepository }

func NewVehiculeService(repo port.VehiculeRepository) port.VehiculeService {
	return &vehiculeService{repo: repo}
}

func (s *vehiculeService) Add(moniteurID, immatriculation, vType, categorie string, nbKlm int, feuilleDeRoute, dateVisiteTechnique, dateAssurance, dateMiseEnCirculation time.Time) (domain.Vehicule, error) {
	if moniteurID == "" {
		return domain.Vehicule{}, errors.New("moniteur_id is required")
	}
	if immatriculation == "" || vType == "" || categorie == "" {
		return domain.Vehicule{}, errors.New("immatriculation, type and categorie are required")
	}
	if feuilleDeRoute.IsZero() || dateVisiteTechnique.IsZero() || dateAssurance.IsZero() || dateMiseEnCirculation.IsZero() {
		return domain.Vehicule{}, errors.New("all vehicle dates are required")
	}
	return s.repo.Save(domain.Vehicule{
		ID:                    newID(),
		MoniteurID:            moniteurID,
		Immatriculation:       immatriculation,
		Type:                  vType,
		Categorie:             categorie,
		NbKlm:                 nbKlm,
		FeuilleDeRoute:        feuilleDeRoute,
		DateVisiteTechnique:   dateVisiteTechnique,
		DateAssurance:         dateAssurance,
		DateMiseEnCirculation: dateMiseEnCirculation,
	})
}

func (s *vehiculeService) List(moniteurID string) ([]domain.Vehicule, error) {
	return s.repo.FindAll(moniteurID)
}

func (s *vehiculeService) Delete(moniteurID, id string) error {
	return s.repo.Delete(id, moniteurID)
}
