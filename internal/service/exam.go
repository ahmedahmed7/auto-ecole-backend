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

func (s *examService) Record(candidatID, nature, categorie, centre, convocation, numeroListe, etat string, dateExamen time.Time, vehiculeID string) (domain.Examen, error) {
	if candidatID == "" {
		return domain.Examen{}, errors.New("candidat_id is required")
	}
	if nature == "" || categorie == "" || centre == "" || convocation == "" || numeroListe == "" || etat == "" {
		return domain.Examen{}, errors.New("nature, categorie, centre, convocation, numero_liste and etat are required")
	}
	if dateExamen.IsZero() {
		return domain.Examen{}, errors.New("date_examen is required")
	}
	if _, err := s.studentRepo.FindByID(candidatID); err != nil {
		return domain.Examen{}, errors.New("candidat not found")
	}
	examen := domain.Examen{
		ID:          newID(),
		CandidatID:  candidatID,
		Nature:      nature,
		Categorie:   categorie,
		DateExamen:  dateExamen,
		Centre:      centre,
		Convocation: convocation,
		NumeroListe: numeroListe,
		Etat:        etat,
	}
	if vehiculeID != "" {
		examen.VehiculeID = &vehiculeID
	}
	return s.repo.Save(examen)
}

func (s *examService) List(candidatID string) ([]domain.Examen, error) {
	return s.repo.FindAll(candidatID)
}
