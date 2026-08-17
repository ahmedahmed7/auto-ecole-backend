// Package port defines the secondary ports (driven side).
// These interfaces describe what the application needs from the outside world
// (persistence, email, etc.). The service layer depends on these interfaces,
// not on any concrete implementation.
package port

import "github.com/ahmedhachicha/workers/internal/domain"

type StudentRepository interface {
	Save(c domain.Candidat) (domain.Candidat, error)
	FindByID(id string) (domain.Candidat, error)
	FindAll(moniteurID string) ([]domain.Candidat, error)
	Delete(id, moniteurID string) error
}

type InstructorRepository interface {
	Save(m domain.Moniteur) (domain.Moniteur, error)
	FindByID(id string) (domain.Moniteur, error)
	FindAll() ([]domain.Moniteur, error)
	Delete(id string) error
}

type LessonRepository interface {
	Save(c domain.Crenau) (domain.Crenau, error)
	FindAll(moniteurID string) ([]domain.Crenau, error)
	Delete(id, moniteurID string) error
}

type ExamRepository interface {
	Save(e domain.Examen) (domain.Examen, error)
	FindAll(candidatID string) ([]domain.Examen, error)
}

type PaymentRepository interface {
	Save(p domain.Paiement) (domain.Paiement, error)
	FindAll(candidatID string) ([]domain.Paiement, error)
}

type UserRepository interface {
	Save(u domain.Utilisateur) (domain.Utilisateur, error)
	FindByID(id string) (domain.Utilisateur, error)
	FindByEmail(email string) (domain.Utilisateur, error)
}

type VehiculeRepository interface {
	Save(v domain.Vehicule) (domain.Vehicule, error)
	FindAll(moniteurID string) ([]domain.Vehicule, error)
	Delete(id, moniteurID string) error
}
