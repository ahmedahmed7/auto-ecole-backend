// Package memory provides in-memory implementations of all repository ports.
// To swap to a real database, create a new package (e.g. postgres/) that
// implements the same port interfaces — nothing else changes.
package memory

import (
	"errors"
	"sync"

	"github.com/ahmedhachicha/workers/internal/domain"
)

var errNotFound = errors.New("not found")

// ── Student ───────────────────────────────────────────────────────────────────

type StudentRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Student
}
func 

func NewStudentRepository() *StudentRepository {
	return &StudentRepository{data: make(map[string]domain.Student)}
}

func (r *StudentRepository) Save(s domain.Student) (domain.Student, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[s.ID] = s
	return s, nil
}

func (r *StudentRepository) FindByID(id string) (domain.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.data[id]
	if !ok {
		return domain.Student{}, errNotFound
	}
	return s, nil
}

func (r *StudentRepository) FindAll() ([]domain.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Student, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list, nil
}

func (r *StudentRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}

// ── Instructor ────────────────────────────────────────────────────────────────

type InstructorRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Instructor
}

func NewInstructorRepository() *InstructorRepository {
	return &InstructorRepository{data: make(map[string]domain.Instructor)}
}

func (r *InstructorRepository) Save(i domain.Instructor) (domain.Instructor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[i.ID] = i
	return i, nil
}

func (r *InstructorRepository) FindByID(id string) (domain.Instructor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.data[id]
	if !ok {
		return domain.Instructor{}, errNotFound
	}
	return i, nil
}

func (r *InstructorRepository) FindAll() ([]domain.Instructor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Instructor, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list, nil
}

func (r *InstructorRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}

// ── Lesson ────────────────────────────────────────────────────────────────────

type LessonRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Lesson
}

func NewLessonRepository() *LessonRepository {
	return &LessonRepository{data: make(map[string]domain.Lesson)}
}

func (r *LessonRepository) Save(l domain.Lesson) (domain.Lesson, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[l.ID] = l
	return l, nil
}

func (r *LessonRepository) FindAll() ([]domain.Lesson, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Lesson, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list, nil
}

func (r *LessonRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}

// ── Exam ──────────────────────────────────────────────────────────────────────

type ExamRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Exam
}

func NewExamRepository() *ExamRepository {
	return &ExamRepository{data: make(map[string]domain.Exam)}
}

func (r *ExamRepository) Save(e domain.Exam) (domain.Exam, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[e.ID] = e
	return e, nil
}

func (r *ExamRepository) FindAll(studentID string) ([]domain.Exam, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Exam, 0)
	for _, v := range r.data {
		if studentID == "" || v.StudentID == studentID {
			list = append(list, v)
		}
	}
	return list, nil
}

// ── Payment ───────────────────────────────────────────────────────────────────

type PaymentRepository struct {
	mu   sync.RWMutex
	data map[string]domain.Payment
}

func NewPaymentRepository() *PaymentRepository {
	return &PaymentRepository{data: make(map[string]domain.Payment)}
}

func (r *PaymentRepository) Save(p domain.Payment) (domain.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[p.ID] = p
	return p, nil
}

func (r *PaymentRepository) FindAll(studentID string) ([]domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Payment, 0)
	for _, v := range r.data {
		if studentID == "" || v.StudentID == studentID {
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

func (r *VehiculeRepository) FindAll() ([]domain.Vehicule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Vehicule, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list, nil
}

func (r *VehiculeRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return errNotFound
	}
	delete(r.data, id)
	return nil
}
