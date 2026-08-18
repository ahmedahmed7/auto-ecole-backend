// Primary ports (driving side).
// These interfaces define what operations the application exposes.
// HTTP handlers, CLI, or tests call through these — never directly into services.
package port

import (
	"time"

	"github.com/ahmedhachicha/workers/internal/domain"
)

type StudentService interface {
	Create(moniteurID, nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, lunette bool, observation string) (domain.Candidat, error)
	Update(moniteurID, id, nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, lunette bool, observation string) (domain.Candidat, error)
	Get(moniteurID, id string) (domain.Candidat, error)
	List(moniteurID string) ([]domain.Candidat, error)
	Delete(moniteurID, id string) error
}

type InstructorService interface {
	Create(nom, prenom, cin, email, numTelephone, specialite string, dateNaissance, dateValiditePermis, dateValiditeLiscence time.Time) (domain.Moniteur, error)
	PromoteFromUser(userID, specialite string, dateValiditePermis, dateValiditeLiscence time.Time) (domain.Moniteur, error)
	Get(id string) (domain.Moniteur, error)
	List() ([]domain.Moniteur, error)
	Delete(id string) error
}

type LessonService interface {
	Schedule(moniteurID, candidatID string, dateHDebut, dateHFin time.Time, lieuRencontre string) (domain.Crenau, error)
	List(moniteurID string) ([]domain.Crenau, error)
	Cancel(moniteurID, id string) error
}

type ExamService interface {
	Record(candidatID, nature, categorie, centre, convocation, numeroListe, etat string, dateExamen time.Time, vehiculeID string) (domain.Examen, error)
	List(candidatID string) ([]domain.Examen, error)
}

type PaymentService interface {
	Record(moniteurID, candidatID string, montant float64, datePaiement time.Time) (domain.Paiement, error)
	List(moniteurID string) ([]domain.Paiement, error)
}

type AuthService interface {
	Signup(nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, password string) (domain.Utilisateur, string, error)
	Login(email, password string) (domain.Utilisateur, string, error)
}

type VehiculeService interface {
	Add(moniteurID, immatriculation, vType, categorie string, nbKlm int, feuilleDeRoute, dateVisiteTechnique, dateAssurance, dateMiseEnCirculation time.Time) (domain.Vehicule, error)
	List(moniteurID string) ([]domain.Vehicule, error)
	Delete(moniteurID, id string) error
}
