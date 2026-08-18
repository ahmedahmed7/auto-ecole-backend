package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/ahmedhachicha/workers/internal/domain"
)

var errNotFound = errors.New("not found")

func preserveExistingPassword(tx *gorm.DB, u *domain.Utilisateur) error {
	if u.Password != "" || u.ID == "" {
		return nil
	}

	var existing domain.Utilisateur
	if err := tx.Select("password").First(&existing, "id = ?", u.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	u.Password = existing.Password
	return nil
}

func uniqueConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "idx_utilisateurs_cin", "uni_utilisateurs_cin":
			return errors.New("un utilisateur avec ce numéro CIN existe déjà")
		case "idx_utilisateurs_email", "uni_utilisateurs_email":
			return errors.New("un utilisateur avec cet e-mail existe déjà")
		case "idx_vehicules_immatriculation", "uni_vehicules_immatriculation":
			return errors.New("un véhicule avec cette immatriculation existe déjà")
		}
		return errors.New("valeur déjà utilisée : " + pgErr.ConstraintName)
	}
	return err
}

// ── Student (Candidat) ────────────────────────────────────────────────────────

type StudentRepository struct{ db *gorm.DB }

func NewStudentRepository(db *gorm.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) Save(c domain.Candidat) (domain.Candidat, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		c.Utilisateur.RoleType = "candidat"
		if err := preserveExistingPassword(tx, &c.Utilisateur); err != nil {
			return err
		}
		if err := tx.Save(&c.Utilisateur).Error; err != nil {
			return uniqueConstraintError(err)
		}
		if err := tx.Omit("Utilisateur").Save(&c).Error; err != nil {
			return uniqueConstraintError(err)
		}
		return nil
	})
	if err != nil {
		return domain.Candidat{}, err
	}
	return c, nil
}

func (r *StudentRepository) FindByID(id string) (domain.Candidat, error) {
	var c domain.Candidat
	if err := r.db.Preload("Utilisateur").First(&c, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Candidat{}, errNotFound
		}
		return domain.Candidat{}, err
	}
	return c, nil
}

func (r *StudentRepository) FindAll(moniteurID string) ([]domain.Candidat, error) {
	var list []domain.Candidat
	return list, r.db.Preload("Utilisateur").Where("moniteur_id = ?", moniteurID).Find(&list).Error
}

func (r *StudentRepository) Delete(id, moniteurID string) error {
	tx := r.db.Delete(&domain.Candidat{}, "id = ? AND moniteur_id = ?", id, moniteurID)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return r.db.Delete(&domain.Utilisateur{}, "id = ?", id).Error
}

// ── Instructor (Moniteur) ───────────────────────────────────────────────────

type InstructorRepository struct{ db *gorm.DB }

func NewInstructorRepository(db *gorm.DB) *InstructorRepository {
	return &InstructorRepository{db: db}
}

func (r *InstructorRepository) Save(m domain.Moniteur) (domain.Moniteur, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		m.Utilisateur.RoleType = "moniteur"
		if err := preserveExistingPassword(tx, &m.Utilisateur); err != nil {
			return err
		}
		if err := tx.Save(&m.Utilisateur).Error; err != nil {
			return uniqueConstraintError(err)
		}
		if err := tx.Omit("Utilisateur").Save(&m).Error; err != nil {
			return uniqueConstraintError(err)
		}
		return nil
	})
	if err != nil {
		return domain.Moniteur{}, err
	}
	return m, nil
}

func (r *InstructorRepository) FindByID(id string) (domain.Moniteur, error) {
	var m domain.Moniteur
	if err := r.db.Preload("Utilisateur").First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Moniteur{}, errNotFound
		}
		return domain.Moniteur{}, err
	}
	return m, nil
}

func (r *InstructorRepository) FindAll() ([]domain.Moniteur, error) {
	var list []domain.Moniteur
	return list, r.db.Preload("Utilisateur").Order("status asc, date_validite_permis desc").Find(&list).Error
}

func (r *InstructorRepository) Delete(id string) error {
	tx := r.db.Model(&domain.Moniteur{}).Where("id = ?", id).Update("status", "inactive")
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// ── Lesson (Crenau) ─────────────────────────────────────────────────────────

type LessonRepository struct{ db *gorm.DB }

func NewLessonRepository(db *gorm.DB) *LessonRepository {
	return &LessonRepository{db: db}
}

func (r *LessonRepository) Save(c domain.Crenau) (domain.Crenau, error) {
	return c, r.db.Save(&c).Error
}

func (r *LessonRepository) FindAll(moniteurID string) ([]domain.Crenau, error) {
	var list []domain.Crenau
	return list, r.db.Where("moniteur_id = ?", moniteurID).Order("date_h_debut desc").Find(&list).Error
}

func (r *LessonRepository) Delete(id, moniteurID string) error {
	tx := r.db.Delete(&domain.Crenau{}, "id = ? AND moniteur_id = ?", id, moniteurID)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// ── Exam (Examen) ───────────────────────────────────────────────────────────

type ExamRepository struct{ db *gorm.DB }

func NewExamRepository(db *gorm.DB) *ExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) Save(e domain.Examen) (domain.Examen, error) {
	return e, r.db.Save(&e).Error
}

func (r *ExamRepository) FindAll(candidatID string) ([]domain.Examen, error) {
	var list []domain.Examen
	q := r.db.Order("date_examen desc")
	if candidatID != "" {
		q = q.Where("candidat_id = ?", candidatID)
	}
	return list, q.Find(&list).Error
}

// ── Payment (Paiement) ──────────────────────────────────────────────────────

type PaymentRepository struct{ db *gorm.DB }

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Save(p domain.Paiement) (domain.Paiement, error) {
	return p, r.db.Save(&p).Error
}

func (r *PaymentRepository) FindAll(candidatID string) ([]domain.Paiement, error) {
	var list []domain.Paiement
	q := r.db.Order("date_paiement desc")
	if candidatID != "" {
		q = q.Where("candidat_id = ?", candidatID)
	}
	return list, q.Find(&list).Error
}

// ── User (Utilisateur) ──────────────────────────────────────────────────────

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Save(u domain.Utilisateur) (domain.Utilisateur, error) {
	if err := preserveExistingPassword(r.db, &u); err != nil {
		return domain.Utilisateur{}, err
	}
	return u, r.db.Save(&u).Error
}

func (r *UserRepository) FindByEmail(email string) (domain.Utilisateur, error) {
	var u domain.Utilisateur
	if err := r.db.First(&u, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Utilisateur{}, errNotFound
		}
		return domain.Utilisateur{}, err
	}
	return u, nil
}

func (r *UserRepository) FindByID(id string) (domain.Utilisateur, error) {
	var u domain.Utilisateur
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Utilisateur{}, errNotFound
		}
		return domain.Utilisateur{}, err
	}
	return u, nil
}

// ── Vehicule ────────────────────────────────────────────────────────────────

type VehiculeRepository struct{ db *gorm.DB }

func NewVehiculeRepository(db *gorm.DB) *VehiculeRepository {
	return &VehiculeRepository{db: db}
}

func (r *VehiculeRepository) Save(v domain.Vehicule) (domain.Vehicule, error) {
	return v, r.db.Save(&v).Error
}

func (r *VehiculeRepository) FindAll(moniteurID string) ([]domain.Vehicule, error) {
	var list []domain.Vehicule
	return list, r.db.Where("moniteur_id = ?", moniteurID).Order("immatriculation asc").Find(&list).Error
}

func (r *VehiculeRepository) Delete(id, moniteurID string) error {
	tx := r.db.Delete(&domain.Vehicule{}, "id = ? AND moniteur_id = ?", id, moniteurID)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}
