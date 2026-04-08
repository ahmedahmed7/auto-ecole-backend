package postgres

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/ahmedhachicha/workers/internal/domain"
)

var errNotFound = errors.New("not found")

// uniqueConstraintError traduit les violations de contrainte unique PG (23505)
// en erreurs métier lisibles, et laisse passer les autres erreurs telles quelles.
func uniqueConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "idx_students_cin":
			return errors.New("un candidat avec ce numéro CIN existe déjà")
		case "idx_students_user_id", "idx_users_email", "uni_users_email":
			return errors.New("un candidat avec cet e-mail existe déjà")
		}
		return errors.New("valeur déjà utilisée : " + pgErr.ConstraintName)
	}
	return err
}

// ── Student ───────────────────────────────────────────────────────────────────

type StudentRepository struct{ db *gorm.DB }

func NewStudentRepository(db *gorm.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) Save(s domain.Student) (domain.Student, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&s.User).Error; err != nil {
			return uniqueConstraintError(err)
		}
		s.UserID = s.User.ID
		if err := tx.Omit("User").Save(&s).Error; err != nil {
			return uniqueConstraintError(err)
		}
		return nil
	})
	if err != nil {
		return domain.Student{}, err
	}
	return s, nil
}

func (r *StudentRepository) FindByID(id string) (domain.Student, error) {
	var s domain.Student
	if err := r.db.Preload("User").First(&s, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Student{}, errNotFound
		}
		return domain.Student{}, err
	}
	return s, nil
}

func (r *StudentRepository) FindAll() ([]domain.Student, error) {
	var list []domain.Student
	return list, r.db.Preload("User").Order("created_at desc").Find(&list).Error
}

func (r *StudentRepository) Delete(id string) error {
	tx := r.db.Delete(&domain.Student{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// ── Instructor ────────────────────────────────────────────────────────────────

type InstructorRepository struct{ db *gorm.DB }

func NewInstructorRepository(db *gorm.DB) *InstructorRepository {
	return &InstructorRepository{db: db}
}

func (r *InstructorRepository) Save(i domain.Instructor) (domain.Instructor, error) {
	return i, r.db.Save(&i).Error
}

func (r *InstructorRepository) FindByID(id string) (domain.Instructor, error) {
	var i domain.Instructor
	if err := r.db.Preload("User").First(&i, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Instructor{}, errNotFound
		}
		return domain.Instructor{}, err
	}
	return i, nil
}

func (r *InstructorRepository) FindAll() ([]domain.Instructor, error) {
	var list []domain.Instructor
	return list, r.db.Preload("User").Order("created_at desc").Find(&list).Error
}

func (r *InstructorRepository) Delete(id string) error {
	tx := r.db.Delete(&domain.Instructor{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// ── Lesson ────────────────────────────────────────────────────────────────────

type LessonRepository struct{ db *gorm.DB }

func NewLessonRepository(db *gorm.DB) *LessonRepository {
	return &LessonRepository{db: db}
}

func (r *LessonRepository) Save(l domain.Lesson) (domain.Lesson, error) {
	return l, r.db.Save(&l).Error
}

// SaveWithLock insère un créneau de leçon de manière atomique.
// Il vérifie d'abord via SELECT FOR UPDATE qu'aucun créneau de l'instructeur
// ne chevauche la plage demandée, évitant ainsi tout double-booking concurrent.
func (r *LessonRepository) SaveWithLock(l domain.Lesson) (domain.Lesson, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Calcul de la fin de la nouvelle leçon.
		end := l.ScheduledAt.Add(time.Duration(l.DurationMins) * time.Minute)

		// SELECT FOR UPDATE : pose un lock sur toutes les lignes qui chevauchent
		// le créneau demandé pour cet instructeur. Si une autre transaction est
		// en cours sur ces lignes, on attend qu'elle finisse avant de continuer.
		var conflicts []domain.Lesson
		err := tx.Raw(`
			SELECT * FROM lessons
			WHERE instructor_id = ?
			  AND scheduled_at < ?
			  AND scheduled_at + (duration_mins * INTERVAL '1 minute') > ?
			FOR UPDATE`,
			l.InstructorID, end, l.ScheduledAt,
		).Scan(&conflicts).Error
		if err != nil {
			return err
		}
		if len(conflicts) > 0 {
			return errors.New("instructor already has a lesson at this time")
		}
		return tx.Create(&l).Error
	})
	if err != nil {
		return domain.Lesson{}, err
	}
	return l, nil
}

func (r *LessonRepository) FindAll() ([]domain.Lesson, error) {
	var list []domain.Lesson
	return list, r.db.Order("scheduled_at desc").Find(&list).Error
}

func (r *LessonRepository) Delete(id string) error {
	tx := r.db.Delete(&domain.Lesson{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// ── Exam ──────────────────────────────────────────────────────────────────────

type ExamRepository struct{ db *gorm.DB }

func NewExamRepository(db *gorm.DB) *ExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) Save(e domain.Exam) (domain.Exam, error) {
	return e, r.db.Save(&e).Error
}

func (r *ExamRepository) FindAll(studentID string) ([]domain.Exam, error) {
	var list []domain.Exam
	q := r.db.Order("taken_at desc")
	if studentID != "" {
		q = q.Where("student_id = ?", studentID)
	}
	return list, q.Find(&list).Error
}

// ── Payment ───────────────────────────────────────────────────────────────────

type PaymentRepository struct{ db *gorm.DB }

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Save(p domain.Payment) (domain.Payment, error) {
	return p, r.db.Save(&p).Error
}

func (r *PaymentRepository) FindAll(studentID string) ([]domain.Payment, error) {
	var list []domain.Payment
	q := r.db.Order("paid_at desc")
	if studentID != "" {
		q = q.Where("student_id = ?", studentID)
	}
	return list, q.Find(&list).Error
}

// ── User ──────────────────────────────────────────────────────────────────────

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Save(u domain.User) (domain.User, error) {
	return u, r.db.Save(&u).Error
}

func (r *UserRepository) FindByEmail(email string) (domain.User, error) {
	var u domain.User
	if err := r.db.First(&u, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, errNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

// ── Vehicule ──────────────────────────────────────────────────────────────────

type VehiculeRepository struct{ db *gorm.DB }

func NewVehiculeRepository(db *gorm.DB) *VehiculeRepository {
	return &VehiculeRepository{db: db}
}

func (r *VehiculeRepository) Save(v domain.Vehicule) (domain.Vehicule, error) {
	return v, r.db.Save(&v).Error
}

func (r *VehiculeRepository) FindAll() ([]domain.Vehicule, error) {
	var list []domain.Vehicule
	return list, r.db.Order("created_at desc").Find(&list).Error
}

func (r *VehiculeRepository) Delete(id string) error {
	tx := r.db.Delete(&domain.Vehicule{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}
