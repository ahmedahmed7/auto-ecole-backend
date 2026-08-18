package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type paymentService struct {
	repo        port.PaymentRepository
	studentRepo port.StudentRepository
}

func NewPaymentService(repo port.PaymentRepository, studentRepo port.StudentRepository) port.PaymentService {
	return &paymentService{repo: repo, studentRepo: studentRepo}
}

func (s *paymentService) Record(moniteurID, candidatID string, montant float64, datePaiement time.Time) (domain.Paiement, error) {
	if moniteurID == "" {
		return domain.Paiement{}, errors.New("moniteur_id is required")
	}
	if candidatID == "" {
		return domain.Paiement{}, errors.New("candidat_id is required")
	}
	if montant <= 0 {
		return domain.Paiement{}, errors.New("montant must be positive")
	}
	if datePaiement.IsZero() {
		datePaiement = time.Now()
	}
	if _, err := s.studentRepo.FindByID(candidatID); err != nil {
		return domain.Paiement{}, errors.New("candidat not found")
	}
	return s.repo.Save(domain.Paiement{
		ID:           newID(),
		CandidatID:   candidatID,
		MoniteurID:   moniteurID,
		Montant:      montant,
		DatePaiement: datePaiement,
	})
}

func (s *paymentService) List(moniteurID string) ([]domain.Paiement, error) {
	return s.repo.FindAll(moniteurID)
}
