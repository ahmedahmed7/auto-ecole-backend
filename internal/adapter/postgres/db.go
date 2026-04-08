package postgres

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/ahmedhachicha/workers/internal/domain"
)

// Connect opens a GORM DB using DATABASE_URL and runs AutoMigrate for all entities.
// Expected format: postgres://user:password@host:5432/dbname?sslmode=disable
func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// AutoMigrate creates / updates tables to match the structs.
	// It never drops columns — safe to run on every startup.
	// Order matters: referenced tables (User) must be created before tables with FKs.
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Student{},
		&domain.Instructor{},
		&domain.Lesson{},
		&domain.Exam{},
		&domain.Payment{},
		&domain.Vehicule{},
	); err != nil {
		return nil, fmt.Errorf("automigrate failed: %w", err)
	}

	return db, nil
}
