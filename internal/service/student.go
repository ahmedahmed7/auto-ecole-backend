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

func (s *studentService) Create(name, lastName, email, phone string, cin int) (domain.Student, error) {
	if name == "" || lastName == "" || email == "" {
		return domain.Student{}, errors.New("name, last_name and email are required")
	}
	if cin <= 0 {
		return domain.Student{}, errors.New("cin is required")
	}
	userID := newID()
	return s.repo.Save(domain.Student{
		ID:        newID(),
		UserID:    userID,
		User:      domain.User{ID: userID, Name: name, Email: email, CreatedAt: time.Now()},
		LastName:  lastName,
		Cin:       cin,
		Phone:     phone,
		CreatedAt: time.Now(),
	})
}

func (s *studentService) Get(id string) (domain.Student, error) {
	return s.repo.FindByID(id)
}

func (s *studentService) List() ([]domain.Student, error) {
	return s.repo.FindAll()
}

func (s *studentService) Delete(id string) error {
	return s.repo.Delete(id)
}
