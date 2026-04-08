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

func (s *vehiculeService) Add(carNumber, vType, model string, klm int, insuranceValidity, roadPaper, dateOfCirculation time.Time) (domain.Vehicule, error) {
	if carNumber == "" || vType == "" || model == "" {
		return domain.Vehicule{}, errors.New("car_number, type and model are required")
	}
	if vType != "voiture" && vType != "moto" {
		return domain.Vehicule{}, errors.New("type must be 'voiture' or 'moto'")
	}
	return s.repo.Save(domain.Vehicule{
		ID:                newID(),
		CarNumber:         carNumber,
		Klm:               klm,
		Type:              vType,
		Model:             model,
		InsuranceValidity: insuranceValidity,
		RoadPaper:         roadPaper,
		DateOfCirculation: dateOfCirculation,
		CreatedAt:         time.Now(),
	})
}

func (s *vehiculeService) List() ([]domain.Vehicule, error) {
	return s.repo.FindAll()
}

func (s *vehiculeService) Delete(id string) error {
	return s.repo.Delete(id)
}
