// Package memory provides in-memory implementations of all repository ports.
package memory

import (
	"errors"
	"sync"

	"github.com/ahmedhachicha/workers/internal/domain"
)

var errNotFound = errors.New("not found")

// ── Student (Candidat) ────────────────────────────────────────────────────────

type StudentRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Candidat
}

func NewStudentRepository() *StudentRepository {
	return &StudentRepository{data: make(map[string]domain.Candidat)}
}

func (r *StudentRepository) Save(c domain.Candidat) (domain.Candidat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[c.ID] = c
	return c, nil
}

func (r *StudentRepository) FindByID(id string) (domain.Candidat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.data[id]
	if !ok {
		return domain.Candidat{}, errNotFound
	}
	return c, nil
}

func (r *StudentRepository) FindAll(moniteurID string) ([]domain.Candidat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Candidat, 0, len(r.data))
	for _, v := range r.data {
		if v.MoniteurID == moniteurID {
			list = append(list, v)
		}
	}
	return list, nil
}

func (r *StudentRepository) Delete(id, moniteurID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.data[id]
	if !ok || c.MoniteurID != moniteurID {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}

// ── Instructor (Moniteur) ───────────────────────────────────────────────────

type InstructorRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Moniteur
}

func NewInstructorRepository() *InstructorRepository {
	return &InstructorRepository{data: make(map[string]domain.Moniteur)}
}

func (r *InstructorRepository) Save(m domain.Moniteur) (domain.Moniteur, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m.Status == "" {
		m.Status = "active"
	}
	r.data[m.ID] = m
	return m, nil
}

func (r *InstructorRepository) FindByID(id string) (domain.Moniteur, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.data[id]
	if !ok {
		return domain.Moniteur{}, errNotFound
	}
	return m, nil
}

func (r *InstructorRepository) FindAll() ([]domain.Moniteur, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Moniteur, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list, nil
}

func (r *InstructorRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.data[id]
	if !ok {
		return errNotFound
	}
	m.Status = "inactive"
	r.data[id] = m
	return nil
}

// ── Lesson (Crenau) ───────────────────────────────────────────────────────────

type LessonRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Crenau
}

func NewLessonRepository() *LessonRepository {
	return &LessonRepository{data: make(map[string]domain.Crenau)}
}

func (r *LessonRepository) Save(c domain.Crenau) (domain.Crenau, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[c.ID] = c
	return c, nil
}

func (r *LessonRepository) FindAll(moniteurID string) ([]domain.Crenau, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Crenau, 0, len(r.data))
	for _, v := range r.data {
		if v.MoniteurID == moniteurID {
			list = append(list, v)
		}
	}
	return list, nil
}

func (r *LessonRepository) Delete(id, moniteurID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	lesson, ok := r.data[id]
	if !ok || lesson.MoniteurID != moniteurID {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}

// ── Exam (Examen) ─────────────────────────────────────────────────────────────

type ExamRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Examen
}

func NewExamRepository() *ExamRepository {
	return &ExamRepository{data: make(map[string]domain.Examen)}
}

func (r *ExamRepository) Save(e domain.Examen) (domain.Examen, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[e.ID] = e
	return e, nil
}

func (r *ExamRepository) FindAll(candidatID string) ([]domain.Examen, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Examen, 0)
	for _, v := range r.data {
		if candidatID == "" || v.CandidatID == candidatID {
			list = append(list, v)
		}
	}
	return list, nil
}

// ── Payment (Paiement) ────────────────────────────────────────────────────────

type PaymentRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Paiement
}

func NewPaymentRepository() *PaymentRepository {
	return &PaymentRepository{data: make(map[string]domain.Paiement)}
}

func (r *PaymentRepository) Save(p domain.Paiement) (domain.Paiement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[p.ID] = p
	return p, nil
}

func (r *PaymentRepository) FindAll(candidatID string) ([]domain.Paiement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Paiement, 0)
	for _, v := range r.data {
		if candidatID == "" || v.CandidatID == candidatID {
			list = append(list, v)
		}
	}
	return list, nil
}

// ── Vehicule ──────────────────────────────────────────────────────────────────

type VehiculeRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Vehicule
}

func NewVehiculeRepository() *VehiculeRepository {
	return &VehiculeRepository{data: make(map[string]domain.Vehicule)}
}

func (r *VehiculeRepository) Save(v domain.Vehicule) (domain.Vehicule, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[v.ID] = v
	return v, nil
}

func (r *VehiculeRepository) FindAll(moniteurID string) ([]domain.Vehicule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Vehicule, 0, len(r.data))
	for _, v := range r.data {
		if v.MoniteurID == moniteurID {
			list = append(list, v)
		}
	}
	return list, nil
}

func (r *VehiculeRepository) Delete(id, moniteurID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.data[id]
	if !ok || v.MoniteurID != moniteurID {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}
