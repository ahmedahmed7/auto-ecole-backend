package service

import (
	"errors"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type lessonService struct {
	repo        port.LessonRepository
	studentRepo port.StudentRepository
}

func NewLessonService(
	repo port.LessonRepository,
	studentRepo port.StudentRepository,
) port.LessonService {
	return &lessonService{repo: repo, studentRepo: studentRepo}
}

func (s *lessonService) Schedule(moniteurID, candidatID string, dateHDebut, dateHFin time.Time, lieuRencontre string) (domain.Crenau, error) {
	if moniteurID == "" {
		return domain.Crenau{}, errors.New("moniteur_id is required")
	}
	if candidatID == "" {
		return domain.Crenau{}, errors.New("candidat_id is required")
	}
	if dateHDebut.IsZero() || dateHFin.IsZero() {
		return domain.Crenau{}, errors.New("date_h_debut and date_h_fin are required")
	}
	if !dateHFin.After(dateHDebut) {
		return domain.Crenau{}, errors.New("date_h_fin must be after date_h_debut")
	}
	if lieuRencontre == "" {
		return domain.Crenau{}, errors.New("lieu_rencontre is required")
	}
	candidat, err := s.studentRepo.FindByID(candidatID)
	if err != nil {
		return domain.Crenau{}, errors.New("candidat not found")
	}
	if candidat.MoniteurID != moniteurID {
		return domain.Crenau{}, errors.New("candidat not found")
	}
	return s.repo.Save(domain.Crenau{
		ID:            newID(),
		MoniteurID:    moniteurID,
		CandidatID:    candidatID,
		DateHDebut:    dateHDebut,
		DateHFin:      dateHFin,
		LieuRencontre: lieuRencontre,
	})
}

func (s *lessonService) List(moniteurID string) ([]domain.Crenau, error) {
	return s.repo.FindAll(moniteurID)
}

func (s *lessonService) Cancel(moniteurID, id string) error {
	return s.repo.Delete(id, moniteurID)
}
