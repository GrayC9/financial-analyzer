package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	var err error
	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("error connecting to database: %w", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)

	log.Println("Successfully connected to database")
	return nil
}

// createMigrationsTable creates the schema_migrations table if it doesn't exist
func createMigrationsTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := DB.Exec(query)
	if err != nil {
		return fmt.Errorf("error creating schema_migrations table: %w", err)
	}
	log.Println("Schema migrations table is ready")
	return nil
}

// isMigrationApplied checks if a migration has already been applied
func isMigrationApplied(version string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM schema_migrations WHERE version = $1"
	err := DB.QueryRow(query, version).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("error checking migration status: %w", err)
	}
	return count > 0, nil
}

// recordMigration records a successfully applied migration
func recordMigration(version string) error {
	query := "INSERT INTO schema_migrations (version) VALUES ($1)"
	_, err := DB.Exec(query, version)
	if err != nil {
		return fmt.Errorf("error recording migration: %w", err)
	}
	return nil
}

func RunMigrations() error {
	migrationsDir := "migrations"

	// Create the schema_migrations table first
	if err := createMigrationsTable(); err != nil {
		return err
	}

	// Find all .sql files in migrations directory
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("error finding migration files: %w", err)
	}

	if len(files) == 0 {
		log.Println("No migration files found")
		return nil
	}

	// Sort files lexicographically
	sort.Strings(files)

	// Track how many migrations were executed
	executedCount := 0

	// Execute each migration in order
	for _, file := range files {
		version := filepath.Base(file)

		// Check if migration was already applied
		applied, err := isMigrationApplied(version)
		if err != nil {
			return err
		}

		if applied {
			log.Printf("Skipping already applied migration: %s", version)
			continue
		}

		log.Printf("Running migration: %s", version)

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("error reading migration file %s: %w", file, err)
		}

		_, err = DB.Exec(string(content))
		if err != nil {
			return fmt.Errorf("error executing migration %s: %w", file, err)
		}

		// Record the migration as applied
		if err := recordMigration(version); err != nil {
			return err
		}

		log.Printf("Successfully executed migration: %s", version)
		executedCount++
	}

	if executedCount == 0 {
		log.Println("All migrations are already up to date")
	} else {
		log.Printf("Successfully ran %d new database migration(s)", executedCount)
	}

	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
