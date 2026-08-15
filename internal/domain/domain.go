// Package domain contains the core business entities.
// This package has NO external dependencies — it is the heart of the hexagon.
package domain

import "time"

type Student struct {
	ID        string `gorm:"primaryKey"`
	UserID    string `gorm:"not null;uniqueIndex"`
	User      User   `gorm:"foreignKey:UserID"`
	LastName  string `gorm:"not null"`
	Cin       int    `gorm:"uniqueIndex;not null"`
	Phone     string `gorm:"default:''"`
	CreatedAt time.Time
}

type Instructor struct {
	ID                     string `gorm:"primaryKey"`
	UserID                 string `gorm:"not null;uniqueIndex"`
	User                   User   `gorm:"foreignKey:UserID"`
	Phone                  string `gorm:"default:''"`
	DrivingLicenseValidity time.Time
	ProLicenseValidity     time.Time
	CreatedAt              time.Time
}

type Lesson struct {
	ID           string `gorm:"primaryKey"`
	StudentID    string `gorm:"not null;index"`
	InstructorID string `gorm:"not null;index"`
	VehiculeID   string `gorm:"index"`
	DurationMins int    `gorm:"default:60"`
	ScheduledAt  time.Time
	CreatedAt    time.Time
}

type Exam struct {
	ID           string `gorm:"primaryKey"`
	StudentID    string `gorm:"not null;index"`
	VehiculeID   string `gorm:"not null;index"`
	Type         string `gorm:"not null;check:type IN ('code','conduite')"`
	Score        int    `gorm:"not null"`
	Category     string `gorm:"not null;check:category IN ('A','B','C')"`
	Centre       string `gorm:"not null"`
	Convocation  string `gorm:"not null"`
	ListNumber   string `gorm:"not null"`
	State        string `gorm:"not null;check:state IN ('scheduled','completed','canceled')"`
	DurationMins int    `gorm:"default:60"`
	ScheduledAt  time.Time
	TakenAt      time.Time
	CreatedAt    time.Time
}

type Payment struct {
	ID          string `gorm:"primaryKey"`
	StudentID   string `gorm:"not null;index"`
	AmountCents int    `gorm:"not null;check:amount_cents > 0"`
	Description string `gorm:"default:''"`
	PaidAt      time.Time
	CreatedAt   time.Time
}

type Vehicule struct {
	ID                string `gorm:"primaryKey"`
	CarNumber         string `gorm:"uniqueIndex;not null"`
	Klm               int    `gorm:"not null"`
	Type              string `gorm:"not null;check:type IN ('voiture','moto')"`
	InsuranceValidity time.Time
	RoadPaper         time.Time
	DateOfCirculation time.Time
	Model             string `gorm:"not null"`
	Tt                string `gorm:"null"`
	CreatedAt         time.Time
}

type User struct {
	ID           string `gorm:"primaryKey"`
	Name         string `gorm:"not null"`
	LastName     string `gorm:"not null"`
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"default:''"`
	CreatedAt    time.Time
}

type Maintenance struct {
	ID              string    `gorm:"primaryKey"`
	VehiculeID      string    `gorm:"not null"`
	MaintenanceDate time.Time `gorm:"not null"`
	Comment         string    `gorm:"not null"`
	Fees            float64   `gorm:"not null"`
}
