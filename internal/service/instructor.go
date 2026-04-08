package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type instructorService struct{ repo port.InstructorRepository }

func NewInstructorService(repo port.InstructorRepository) port.InstructorService {
	return &instructorService{repo: repo}
}

func (s *instructorService) Create(name, email, phone string) (domain.Instructor, error) {
	if name == "" || email == "" {
		return domain.Instructor{}, errors.New("name and email are required")
	}
	userID := newID()
	return s.repo.Save(domain.Instructor{
		ID:     newID(),
		UserID: userID,
		User:   domain.User{ID: userID, Name: name, Email: email, CreatedAt: time.Now()},
		Phone:  phone,
		CreatedAt: time.Now(),
	})
}

func (s *instructorService) Get(id string) (domain.Instructor, error) {
	return s.repo.FindByID(id)
}

func (s *instructorService) List() ([]domain.Instructor, error) {
	return s.repo.FindAll()
}

func (s *instructorService) Delete(id string) error {
	return s.repo.Delete(id)
}
