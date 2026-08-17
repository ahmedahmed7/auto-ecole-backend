package service

import (
	"errors"
	"testing"
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type mockLessonRepo struct {
	saved   []domain.Crenau
	saveErr error
}

func (m *mockLessonRepo) Save(c domain.Crenau) (domain.Crenau, error) {
	if m.saveErr != nil {
		return domain.Crenau{}, m.saveErr
	}
	m.saved = append(m.saved, c)
	return c, nil
}

func (m *mockLessonRepo) FindAll(moniteurID string) ([]domain.Crenau, error) { return m.saved, nil }
func (m *mockLessonRepo) Delete(id, moniteurID string) error                 { return nil }

type mockStudentRepo struct {
	students map[string]domain.Candidat
}

func (m *mockStudentRepo) Save(c domain.Candidat) (domain.Candidat, error)      { return c, nil }
func (m *mockStudentRepo) FindAll(moniteurID string) ([]domain.Candidat, error) { return nil, nil }
func (m *mockStudentRepo) Delete(id, moniteurID string) error                   { return nil }
func (m *mockStudentRepo) FindByID(id string) (domain.Candidat, error) {
	c, ok := m.students[id]
	if !ok {
		return domain.Candidat{}, errors.New("not found")
	}
	return c, nil
}

func newScheduleService() (port.LessonService, *mockLessonRepo, *mockStudentRepo) {
	lr := &mockLessonRepo{}
	sr := &mockStudentRepo{students: map[string]domain.Candidat{
		"candidat-1": {ID: "candidat-1", MoniteurID: "m-1"},
	}}
	svc := NewLessonService(lr, sr)
	return svc, lr, sr
}

func TestSchedule_OK(t *testing.T) {
	svc, repo, _ := newScheduleService()
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	crenau, err := svc.Schedule("m-1", "candidat-1", start, end, "Auto-école centre-ville")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if crenau.ID == "" {
		t.Error("expected a generated ID")
	}
	if crenau.CandidatID != "candidat-1" {
		t.Errorf("got CandidatID %q, want %q", crenau.CandidatID, "candidat-1")
	}
	if crenau.LieuRencontre != "Auto-école centre-ville" {
		t.Errorf("got LieuRencontre %q, want %q", crenau.LieuRencontre, "Auto-école centre-ville")
	}
	if len(repo.saved) != 1 {
		t.Errorf("expected 1 saved crenau, got %d", len(repo.saved))
	}
}

func TestSchedule_MissingCandidatID(t *testing.T) {
	svc, _, _ := newScheduleService()
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	_, err := svc.Schedule("m-1", "", start, end, "Parking A")
	if err == nil {
		t.Fatal("expected error for empty candidatID, got nil")
	}
}

func TestSchedule_CandidatNotFound(t *testing.T) {
	svc, _, _ := newScheduleService()
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	_, err := svc.Schedule("m-1", "unknown-candidat", start, end, "Parking A")
	if err == nil {
		t.Fatal("expected error for unknown candidat, got nil")
	}
	if err.Error() != "candidat not found" {
		t.Errorf("got error %q, want %q", err.Error(), "candidat not found")
	}
}

func TestSchedule_InvalidDateRange(t *testing.T) {
	svc, _, _ := newScheduleService()
	start := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)

	_, err := svc.Schedule("m-1", "candidat-1", start, end, "Parking A")
	if err == nil {
		t.Fatal("expected error for invalid date range, got nil")
	}
}

func TestSchedule_RepoError(t *testing.T) {
	sr := &mockStudentRepo{students: map[string]domain.Candidat{"candidat-1": {ID: "candidat-1", MoniteurID: "m-1"}}}
	lr := &mockLessonRepo{saveErr: errors.New("db connection lost")}
	svc := NewLessonService(lr, sr)
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	_, err := svc.Schedule("m-1", "candidat-1", start, end, "Parking A")
	if err == nil {
		t.Fatal("expected db error, got nil")
	}
}
