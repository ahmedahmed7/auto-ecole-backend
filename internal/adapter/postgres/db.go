package postgres

import (
	"context"
	"fmt"
	"net"
	"os"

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
		dsn = "postgresql://postgres:0TXWgPYYcwz7ARFx@db.kdujhjafcbisaxdssskk.supabase.co:5432/postgres"
	}

	// Parse the DSN so we can inject a custom dialer.
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	// Force IPv4 — Docker containers often lack IPv6 routing even when the
	// remote host (e.g. Supabase) resolves to an IPv6 address first.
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
		// Fallback to default if no IPv4 address found.
		return dialer.DialContext(ctx, network, addr)
	}

	sqlDB := stdlib.OpenDB(*cfg)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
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
		&domain.Maintenance{},
	); err != nil {
		return nil, fmt.Errorf("automigrate failed: %w", err)
	}
	db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS last_name text`)

	/*	db.Exec(`
		    UPDATE users
		    SET last_name = ''
		    WHERE last_name IS NULL
		`)

			db.Exec(`
		    ALTER TABLE users
		    ALTER COLUMN last_name SET NOT NULL
		`)*/
	return db, nil
}
