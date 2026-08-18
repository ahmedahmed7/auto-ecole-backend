package postgres

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/ahmedhachicha/workers/internal/domain"
)

// Connect opens a GORM DB using DATABASE_URL and runs AutoMigrate for all entities.
// Expected format: postgres://user:password@host:5432/dbname?sslmode=require
func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	cfg.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		addrs, err := net.DefaultResolver.LookupHost(ctx, host)
		if err != nil {
			return nil, err
		}
		dialer := &net.Dialer{}
		for _, a := range addrs {
			if net.ParseIP(a).To4() != nil {
				return dialer.DialContext(ctx, "tcp4", net.JoinHostPort(a, port))
			}
		}
		return dialer.DialContext(ctx, network, addr)
	}

	sqlDB := stdlib.OpenDB(*cfg)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// Ordre important : parents avant enfants.
	if err := db.AutoMigrate(
		&domain.Utilisateur{},
		&domain.Vehicule{},
		&domain.Candidat{},
		&domain.Moniteur{},
		&domain.Crenau{},
		&domain.Examen{},
		&domain.Paiement{},
		&domain.Maintenance{},
	); err != nil {
		return nil, fmt.Errorf("automigrate failed: %w", err)
	}

	if err := addManualConstraints(db); err != nil {
		return nil, fmt.Errorf("manual constraints failed: %w", err)
	}

	return db, nil
}

// addManualConstraints adds the shared-primary-key FK constraints that GORM's
// AutoMigrate can't reliably infer for joined-table-inheritance (Candidat/Moniteur
// share their PK with Utilisateur). These tags carry constraint:- to prevent
// AutoMigrate from creating them (backwards) on its own.
func addManualConstraints(db *gorm.DB) error {
	constraints := []string{
		`ALTER TABLE candidats ADD CONSTRAINT fk_candidats_utilisateur
			FOREIGN KEY (id) REFERENCES utilisateurs(id) ON DELETE CASCADE`,
		`ALTER TABLE moniteurs ADD CONSTRAINT fk_moniteurs_utilisateur
			FOREIGN KEY (id) REFERENCES utilisateurs(id) ON DELETE CASCADE`,
	}
	for _, c := range constraints {
		if err := db.Exec(c).Error; err != nil {
			if strings.Contains(err.Error(), "already exists") {
				continue
			}
			return err
		}
	}

	// Backfill moniteur_id on paiements from candidats for any rows that have
	// an empty moniteur_id (data that existed before this column was added).
	if err := db.Exec(`
		UPDATE paiements p
		SET moniteur_id = c.moniteur_id
		FROM candidats c
		WHERE p.candidat_id = c.id
		  AND (p.moniteur_id IS NULL OR p.moniteur_id = '')
	`).Error; err != nil {
		return fmt.Errorf("backfill paiements.moniteur_id: %w", err)
	}

	return nil
}
