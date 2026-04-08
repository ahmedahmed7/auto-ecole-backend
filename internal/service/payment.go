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

func (s *paymentService) Record(studentID string, amountCents int, description string) (domain.Payment, error) {
	if studentID == "" {
		return domain.Payment{}, errors.New("student_id is required")
	}
	if amountCents <= 0 {
		return domain.Payment{}, errors.New("amount_cents must be positive")
	}
	if _, err := s.studentRepo.FindByID(studentID); err != nil {
		return domain.Payment{}, errors.New("student not found")
	}
	return s.repo.Save(domain.Payment{
		ID:          newID(),
		StudentID:   studentID,
		AmountCents: amountCents,
		Description: description,
		PaidAt:      time.Now(),
		CreatedAt:   time.Now(),
	})
}

func (s *paymentService) List(studentID string) ([]domain.Payment, error) {
	return s.repo.FindAll(studentID)
}
