// Package port defines the secondary ports (driven side).
// These interfaces describe what the application needs from the outside world
// (persistence, email, etc.). The service layer depends on these interfaces,
// not on any concrete implementation.
package port

import "github.com/ahmedhachicha/workers/internal/domain"

type StudentRepository interface {
	Save(s domain.Student) (domain.Student, error)
	FindByID(id string) (domain.Student, error)
	FindAll() ([]domain.Student, error)
	Delete(id string) error
}

type InstructorRepository interface {
	Save(i domain.Instructor) (domain.Instructor, error)
	FindByID(id string) (domain.Instructor, error)
	FindAll() ([]domain.Instructor, error)
	Delete(id string) error
}

type LessonRepository interface {
	Save(l domain.Lesson) (domain.Lesson, error)
	SaveWithLock(l domain.Lesson) (domain.Lesson, error)
	FindAll() ([]domain.Lesson, error)
	Delete(id string) error
}

type ExamRepository interface {
	Save(e domain.Exam) (domain.Exam, error)
	FindAll(studentID string) ([]domain.Exam, error)
}

type PaymentRepository interface {
	Save(p domain.Payment) (domain.Payment, error)
	FindAll(studentID string) ([]domain.Payment, error)
}

type UserRepository interface {
	Save(u domain.User) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
}
type VehiculeRepository interface {
	Save(v domain.Vehicule) (domain.Vehicule, error)
	FindAll() ([]domain.Vehicule, error)
	Delete(id string) error
}
