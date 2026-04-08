package service
package service

import (
	"errors"
	"testing"

	"github.com/ahmedhachicha/workers/internal/domain"
)

// ── Mocks ─────────────────────────────────────────────────────────────────────

type mockLessonRepo struct {
	saved  []domain.Lesson
	saveErr error
}

func (m *mockLessonRepo) Save(l domain.Lesson) (domain.Lesson, error) {
	if m.saveErr != nil {
		return domain.Lesson{}, m.saveErr
	}
	m.saved = append(m.saved, l)
	return l, nil
}

func (m *mockLessonRepo) FindAll() ([]domain.Lesson, error) { return m.saved, nil }
func (m *mockLessonRepo) Delete(id string) error            { return nil }

type mockStudentRepo struct {
	students map[string]domain.Student
}

func (m *mockStudentRepo) Save(s domain.Student) (domain.Student, error) { return s, nil }
func (m *mockStudentRepo) FindAll() ([]domain.Student, error)            { return nil, nil }
func (m *mockStudentRepo) Delete(id string) error                        { return nil }
func (m *mockStudentRepo) FindByID(id string) (domain.Student, error) {
	s, ok := m.students[id]



















































































































































}	}		t.Fatal("expected db error, got nil")	if err == nil {	_, err := svc.Schedule("student-1", "instructor-1", 60)	svc := NewLessonService(lr, sr, ir)	ir := &mockInstructorRepo{instructors: map[string]domain.Instructor{"instructor-1": {ID: "instructor-1"}}}	sr := &mockStudentRepo{students: map[string]domain.Student{"student-1": {ID: "student-1"}}}	lr := &mockLessonRepo{saveErr: errors.New("db connection lost")}func TestSchedule_RepoError(t *testing.T) {}	}		t.Errorf("got error %q, want %q", err.Error(), "instructor not found")	if err.Error() != "instructor not found" {	}		t.Fatal("expected error for unknown instructor, got nil")	if err == nil {	_, err := svc.Schedule("student-1", "unknown-instructor", 60)	svc, _, _, _ := newScheduleService()func TestSchedule_InstructorNotFound(t *testing.T) {}	}		t.Errorf("got error %q, want %q", err.Error(), "student not found")	if err.Error() != "student not found" {	}		t.Fatal("expected error for unknown student, got nil")	if err == nil {	_, err := svc.Schedule("unknown-student", "instructor-1", 60)	svc, _, _, _ := newScheduleService()func TestSchedule_StudentNotFound(t *testing.T) {}	}		t.Fatal("expected error for empty instructorID, got nil")	if err == nil {	_, err := svc.Schedule("student-1", "", 60)	svc, _, _, _ := newScheduleService()func TestSchedule_MissingInstructorID(t *testing.T) {}	}		t.Fatal("expected error for empty studentID, got nil")	if err == nil {	_, err := svc.Schedule("", "instructor-1", 60)	svc, _, _, _ := newScheduleService()func TestSchedule_MissingStudentID(t *testing.T) {}	}		t.Errorf("got DurationMins %d, want default 60", lesson.DurationMins)	if lesson.DurationMins != 60 {	}		t.Fatalf("unexpected error: %v", err)	if err != nil {	lesson, err := svc.Schedule("student-1", "instructor-1", -10)	svc, _, _, _ := newScheduleService()func TestSchedule_NegativeDuration_UsesDefault(t *testing.T) {}	}		t.Errorf("got DurationMins %d, want default 60", lesson.DurationMins)	if lesson.DurationMins != 60 {	}		t.Fatalf("unexpected error: %v", err)	if err != nil {	lesson, err := svc.Schedule("student-1", "instructor-1", 0)	svc, _, _, _ := newScheduleService()func TestSchedule_DefaultDuration(t *testing.T) {}	}		t.Errorf("expected 1 saved lesson, got %d", len(repo.saved))	if len(repo.saved) != 1 {	}		t.Errorf("got DurationMins %d, want 90", lesson.DurationMins)	if lesson.DurationMins != 90 {	}		t.Errorf("got InstructorID %q, want %q", lesson.InstructorID, "instructor-1")	if lesson.InstructorID != "instructor-1" {	}		t.Errorf("got StudentID %q, want %q", lesson.StudentID, "student-1")	if lesson.StudentID != "student-1" {	}		t.Error("expected a generated ID")	if lesson.ID == "" {	}		t.Fatalf("unexpected error: %v", err)	if err != nil {	lesson, err := svc.Schedule("student-1", "instructor-1", 90)	svc, repo, _, _ := newScheduleService()func TestSchedule_OK(t *testing.T) {// ── Tests ─────────────────────────────────────────────────────────────────────}	Cancel(id string) error	List() ([]domain.Lesson, error)	Schedule(studentID, instructorID string, durationMins int) (domain.Lesson, error)type port_lessonSvc interface {// Using the concrete return type avoids importing the port package here.// port_lessonSvc is the interface returned by NewLessonService.}	return svc, lr, sr, ir	svc := NewLessonService(lr, sr, ir)	}}		"instructor-1": {ID: "instructor-1"},	ir := &mockInstructorRepo{instructors: map[string]domain.Instructor{	}}		"student-1": {ID: "student-1"},	sr := &mockStudentRepo{students: map[string]domain.Student{	lr := &mockLessonRepo{}func newScheduleService() (port_lessonSvc, *mockLessonRepo, *mockStudentRepo, *mockInstructorRepo) {// ── Helpers ───────────────────────────────────────────────────────────────────}	return i, nil	}		return domain.Instructor{}, errors.New("not found")	if !ok {	i, ok := m.instructors[id]func (m *mockInstructorRepo) FindByID(id string) (domain.Instructor, error) {func (m *mockInstructorRepo) Delete(id string) error                              { return nil }func (m *mockInstructorRepo) FindAll() ([]domain.Instructor, error)               { return nil, nil }func (m *mockInstructorRepo) Save(i domain.Instructor) (domain.Instructor, error) { return i, nil }}	instructors map[string]domain.Instructortype mockInstructorRepo struct {}	return s, nil	}		return domain.Student{}, errors.New("not found")	if !ok {