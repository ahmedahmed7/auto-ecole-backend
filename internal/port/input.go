// Primary ports (driving side).
// These interfaces define what operations the application exposes.
// HTTP handlers, CLI, or tests call through these — never directly into services.
package port

import (
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
)

type StudentService interface {
	Create(name, lastName, email, phone string, cin int) (domain.Student, error)
	Get(id string) (domain.Student, error)
	List() ([]domain.Student, error)
	Delete(id string) error
}

type InstructorService interface {
	Create(name, email, phone string) (domain.Instructor, error)
	Get(id string) (domain.Instructor, error)
	List() ([]domain.Instructor, error)
	Delete(id string) error
}

type LessonService interface {
	Schedule(studentID, instructorID string, scheduledAt time.Time, durationMins int) (domain.Lesson, error)
	List() ([]domain.Lesson, error)
	Cancel(id string) error
}

type ExamService interface {
	Record(studentID, examType string, score int) (domain.Exam, error)
	List(studentID string) ([]domain.Exam, error)
}

type PaymentService interface {
	Record(studentID string, amountCents int, description string) (domain.Payment, error)
	List(studentID string) ([]domain.Payment, error)
}

type AuthService interface {
	Signup(name, lastName, email, password string) (domain.User, string, error)
	Login(email, password string) (domain.User, string, error)
}

type VehiculeService interface {
	Add(carNumber, vType, model string, klm int, insuranceValidity, roadPaper, dateOfCirculation time.Time) (domain.Vehicule, error)
	List() ([]domain.Vehicule, error)
	Delete(id string) error
}
