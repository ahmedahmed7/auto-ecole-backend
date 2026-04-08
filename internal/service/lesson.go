package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type lessonService struct {
	repo           port.LessonRepository
	studentRepo    port.StudentRepository
	instructorRepo port.InstructorRepository
}

func NewLessonService(
	repo port.LessonRepository,
	studentRepo port.StudentRepository,
	instructorRepo port.InstructorRepository,
) port.LessonService {
	return &lessonService{repo: repo, studentRepo: studentRepo, instructorRepo: instructorRepo}
}

func (s *lessonService) Schedule(studentID, instructorID string, scheduledAt time.Time, durationMins int) (domain.Lesson, error) {
	if studentID == "" || instructorID == "" {
		return domain.Lesson{}, errors.New("student_id and instructor_id are required")
	}
	if scheduledAt.IsZero() {
		return domain.Lesson{}, errors.New("scheduled_at is required")
	}
	if _, err := s.studentRepo.FindByID(studentID); err != nil {
		return domain.Lesson{}, errors.New("student not found")
	}
	if _, err := s.instructorRepo.FindByID(instructorID); err != nil {
		return domain.Lesson{}, errors.New("instructor not found")
	}
	if durationMins <= 0 {
		durationMins = 60
	}
	return s.repo.SaveWithLock(domain.Lesson{
		ID:           newID(),
		StudentID:    studentID,
		InstructorID: instructorID,
		ScheduledAt:  scheduledAt,
		DurationMins: durationMins,
		CreatedAt:    time.Now(),
	})
}

func (s *lessonService) List() ([]domain.Lesson, error) {
	return s.repo.FindAll()
}

func (s *lessonService) Cancel(id string) error {
	return s.repo.Delete(id)
}
