// Package domain contains the core business entities.
// This package has NO external dependencies — it is the heart of the hexagon.
package domain

import "time"

// Utilisateur is the base user entity (App\Entity\Utilisateur).
type Utilisateur struct {
	ID            string    `gorm:"primaryKey"`
	RoleType      string    `gorm:"column:role_type;not null"`
	Nom           string    `gorm:"not null"`
	Prenom        string    `gorm:"not null"`
	DateNaissance time.Time `gorm:"type:date;not null"`
	Cin           string    `gorm:"uniqueIndex;not null"`
	Email         *string   `gorm:"uniqueIndex"`
	NumTelephone  string    `gorm:"not null"`
	Roles         []string  `gorm:"serializer:json;type:jsonb"`
	Password      string    `gorm:"column:password;not null"`
}

func (Utilisateur) TableName() string { return "utilisateurs" }

// Candidat extends Utilisateur (App\Entity\Candidat).
type Candidat struct {
	ID          string      `gorm:"primaryKey"`
	MoniteurID  string      `gorm:"index"`
	Lunette     bool        `gorm:"not null"`
	Observation string      `gorm:"not null"`
	Utilisateur Utilisateur `gorm:"foreignKey:ID;references:ID;constraint:-"`
}

func (Candidat) TableName() string { return "candidats" }

// Moniteur extends Utilisateur (App\Entity\Moniteur).
type Moniteur struct {
	ID                   string      `gorm:"primaryKey"`
	DateValiditePermis   time.Time   `gorm:"type:date;not null"`
	DateValiditeLiscence time.Time   `gorm:"type:date;not null"`
	Specialite           string      `gorm:"not null"`
	Status               string      `gorm:"not null;default:active;index"`
	Utilisateur          Utilisateur `gorm:"foreignKey:ID;references:ID;constraint:-"`
}

func (Moniteur) TableName() string { return "moniteurs" }

// Crenau is a driving lesson slot (App\Entity\Crenau).
type Crenau struct {
	ID            string    `gorm:"primaryKey"`
	DateHDebut    time.Time `gorm:"not null"`
	DateHFin      time.Time `gorm:"not null"`
	LieuRencontre string    `gorm:"not null"`
	MoniteurID    string    `gorm:"index"`
	CandidatID    string    `gorm:"not null;index"`
	Candidat      Candidat  `gorm:"foreignKey:CandidatID"`
}

func (Crenau) TableName() string { return "crenaus" }

// Examen is a driving exam (App\Entity\Examen).
type Examen struct {
	ID          string    `gorm:"primaryKey"`
	Nature      string    `gorm:"not null"`
	Categorie   string    `gorm:"not null"`
	DateExamen  time.Time `gorm:"type:date;not null"`
	Centre      string    `gorm:"not null"`
	Convocation string    `gorm:"not null"`
	NumeroListe string    `gorm:"not null"`
	Etat        string    `gorm:"not null"`
	VehiculeID  *string   `gorm:"index"`
	Vehicule    *Vehicule `gorm:"foreignKey:VehiculeID"`
	CandidatID  string    `gorm:"not null;index"`
	Candidat    Candidat  `gorm:"foreignKey:CandidatID"`
}

func (Examen) TableName() string { return "examens" }

// Paiement is a payment record (App\Entity\Paiement).
type Paiement struct {
	ID           string    `gorm:"primaryKey"`
	DatePaiement time.Time `gorm:"type:date;not null"`
	Montant      float64   `gorm:"not null"`
	CandidatID   string    `gorm:"not null;index"`
	MoniteurID   string    `gorm:"index;default:''"`
	Candidat     Candidat  `gorm:"foreignKey:CandidatID"`
}

func (Paiement) TableName() string { return "paiements" }

// Vehicule is a vehicle (App\Entity\Vehicule).
type Vehicule struct {
	ID                    string    `gorm:"primaryKey"`
	MoniteurID            string    `gorm:"index"`
	Immatriculation       string    `gorm:"uniqueIndex;not null"`
	Type                  string    `gorm:"not null"`
	Categorie             string    `gorm:"not null"`
	FeuilleDeRoute        time.Time `gorm:"type:date;not null"`
	DateVisiteTechnique   time.Time `gorm:"type:date;not null"`
	DateAssurance         time.Time `gorm:"type:date;not null"`
	DateMiseEnCirculation time.Time `gorm:"type:date;not null"`
	NbKlm                 int       `gorm:"not null"`
}

func (Vehicule) TableName() string { return "vehicules" }

// Maintenance is a vehicle maintenance record (App\Entity\Maintenance).
type Maintenance struct {
	ID                string    `gorm:"primaryKey"`
	Type              string    `gorm:"not null"`
	DateDeMaintenance time.Time `gorm:"type:date;not null"`
	Commentaire       *string
	FraisEntretien    *float64
	VehiculeID        string   `gorm:"not null;index"`
	Vehicule          Vehicule `gorm:"foreignKey:VehiculeID"`
}

func (Maintenance) TableName() string { return "maintenances" }
