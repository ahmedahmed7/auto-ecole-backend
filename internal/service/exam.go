package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type examService struct {
	repo        port.ExamRepository
	studentRepo port.StudentRepository
}

func NewExamService(repo port.ExamRepository, studentRepo port.StudentRepository) port.ExamService {
	return &examService{repo: repo, studentRepo: studentRepo}
}

func (s *examService) Record(studentID, examType string, score int) (domain.Exam, error) {
	if studentID == "" {
		return domain.Exam{}, errors.New("student_id is required")
	}
	if examType != "code" && examType != "conduite" {
		return domain.Exam{}, errors.New("type must be 'code' or 'conduite'")
	}
	if _, err := s.studentRepo.FindByID(studentID); err != nil {
		return domain.Exam{}, errors.New("student not found")
	}
	return s.repo.Save(domain.Exam{
		ID:        newID(),
		StudentID: studentID,
		Type:      examType,
		Score:     score,
		State:     "completed",
		TakenAt:   time.Now(),
		CreatedAt: time.Now(),
	})
}

func (s *examService) List(studentID string) ([]domain.Exam, error) {
	return s.repo.FindAll(studentID)
}
