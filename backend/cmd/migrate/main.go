package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"geotemu/backend/internal/config"
	"geotemu/backend/internal/database"
	migrationfiles "geotemu/backend/migrations"
)

type migration struct {
	version int
	name    string
	sql     string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := validateTarget(cfg.AppEnv, cfg.DatabaseURL); err != nil {
		return err
	}
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	return migrate(db, migrations)
}

func validateTarget(appEnv, databaseURL string) error {
	if appEnv != "development" {
		return errors.New("migrations can only be applied to a development database")
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Hostname() == "" {
		return errors.New("DATABASE_URL is invalid")
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		return nil
	default:
		return errors.New("migrations can only be applied to a localhost database")
	}
}

func loadMigrations() ([]migration, error) {
	entries, err := migrationfiles.Files.ReadDir(".")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}
	out := make([]migration, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		base := strings.TrimSuffix(name, ".up.sql")
		parts := strings.SplitN(base, "_", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid migration filename %q", name)
		}
		version, err := strconv.Atoi(parts[0])
		if err != nil || version < 1 {
			return nil, fmt.Errorf("invalid migration version in %q", name)
		}
		sql, err := migrationfiles.Files.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		out = append(out, migration{version: version, name: base, sql: string(sql)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	for i, m := range out {
		if m.version != i+1 {
			return nil, fmt.Errorf("migration sequence has a gap or duplicate at version %06d", i+1)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no up migrations found")
	}
	return out, nil
}

func migrate(db *gorm.DB, migrations []migration) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS geotemu_schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			baseline BOOLEAN NOT NULL DEFAULT false
		)
	`).Error; err != nil {
		return fmt.Errorf("create migration history table: %w", err)
	}

	applied := make([]int, 0)
	if err := db.Table("geotemu_schema_migrations").Order("version").Pluck("version", &applied).Error; err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}
	if len(applied) == 0 {
		version, err := detectExistingVersion(db)
		if err != nil {
			return err
		}
		if version > 0 {
			if err := recordBaseline(db, migrations, version); err != nil {
				return err
			}
			fmt.Printf("Existing schema detected; recorded baseline through %06d.\n", version)
			for i := 1; i <= version; i++ {
				applied = append(applied, i)
			}
		}
	}

	for i, version := range applied {
		if version != i+1 {
			return fmt.Errorf("migration history is not contiguous at version %06d", i+1)
		}
	}
	if len(applied) > len(migrations) {
		return errors.New("database migration history is newer than this code")
	}

	for _, m := range migrations[len(applied):] {
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(m.sql).Error; err != nil {
				return err
			}
			return tx.Exec(
				"INSERT INTO geotemu_schema_migrations (version, name) VALUES (?, ?)",
				m.version, m.name,
			).Error
		})
		if err != nil {
			return fmt.Errorf("apply migration %06d (%s): %w", m.version, m.name, err)
		}
		fmt.Printf("Applied migration %06d (%s).\n", m.version, m.name)
	}
	if len(applied) == len(migrations) {
		fmt.Println("Database schema is up to date.")
	}
	return nil
}

func recordBaseline(db *gorm.DB, migrations []migration, version int) error {
	if version > len(migrations) {
		return errors.New("existing schema is newer than this code")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, m := range migrations[:version] {
			if err := tx.Exec(
				"INSERT INTO geotemu_schema_migrations (version, name, baseline) VALUES (?, ?, true)",
				m.version, m.name,
			).Error; err != nil {
				return fmt.Errorf("record baseline %06d: %w", m.version, err)
			}
		}
		return nil
	})
}

func detectExistingVersion(db *gorm.DB) (int, error) {
	checks := []struct {
		version int
		ready   func(*gorm.DB) (bool, error)
	}{
		{1, func(db *gorm.DB) (bool, error) { return hasTable(db, "areas") }},
		{2, func(db *gorm.DB) (bool, error) { return hasTable(db, "poskos") }},
		{3, func(db *gorm.DB) (bool, error) { return hasTable(db, "users") }},
		{4, func(db *gorm.DB) (bool, error) { return hasTable(db, "access_routes") }},
		{5, func(db *gorm.DB) (bool, error) { return hasTable(db, "incidents") }},
		{6, func(db *gorm.DB) (bool, error) { return hasTable(db, "tasks") }},
		{7, func(db *gorm.DB) (bool, error) { return hasTable(db, "task_assignments") }},
		{8, func(db *gorm.DB) (bool, error) { return hasTable(db, "task_reports") }},
		{9, func(db *gorm.DB) (bool, error) { return hasTable(db, "road_reports") }},
		{10, func(db *gorm.DB) (bool, error) {
			targets, err := hasTable(db, "target_locations")
			if err != nil {
				return false, err
			}
			kind, err := hasColumn(db, "access_routes", "kind")
			if err != nil {
				return false, err
			}
			if targets != kind {
				return false, errors.New("target_locations and access_routes.kind do not match")
			}
			return targets, nil
		}},
		{11, func(db *gorm.DB) (bool, error) {
			code, err := hasColumn(db, "areas", "volcano_code")
			if err != nil {
				return false, err
			}
			name, err := hasColumn(db, "areas", "volcano_name")
			if err != nil {
				return false, err
			}
			check, err := hasConstraint(db, "areas", "chk_areas_volcano", "")
			if err != nil {
				return false, err
			}
			present := 0
			for _, exists := range []bool{code, name, check} {
				if exists {
					present++
				}
			}
			if present != 0 && present != 3 {
				return false, errors.New("area volcano mapping is only partially applied")
			}
			return present == 3, nil
		}},
		{12, func(db *gorm.DB) (bool, error) {
			return hasConstraint(db, "task_assignments", "task_assignments_status_check", "released")
		}},
	}

	version, gap := 0, false
	for _, check := range checks {
		ready, err := check.ready(db)
		if err != nil {
			return 0, fmt.Errorf("inspect existing schema at version %06d: %w", check.version, err)
		}
		if !ready {
			gap = true
			continue
		}
		if gap {
			return 0, fmt.Errorf("database schema is partial or inconsistent near migration %06d; refusing to alter it automatically", check.version)
		}
		version = check.version
	}
	return version, nil
}

func hasTable(db *gorm.DB, table string) (bool, error) {
	var exists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = ?
		)
	`, table).Scan(&exists).Error
	return exists, err
}

func hasColumn(db *gorm.DB, table, column string) (bool, error) {
	var exists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = ? AND column_name = ?
		)
	`, table, column).Scan(&exists).Error
	return exists, err
}

func hasConstraint(db *gorm.DB, table, constraint, definitionPart string) (bool, error) {
	var definition string
	err := db.Raw(`
		SELECT pg_get_constraintdef(c.oid)
		FROM pg_constraint c
		JOIN pg_class t ON t.oid = c.conrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		WHERE n.nspname = 'public' AND t.relname = ? AND c.conname = ?
	`, table, constraint).Scan(&definition).Error
	if err != nil {
		return false, err
	}
	if definition == "" {
		return false, nil
	}
	return definitionPart == "" || strings.Contains(definition, definitionPart), nil
}
