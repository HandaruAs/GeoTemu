package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"geotemu/backend/internal/config"
	"geotemu/backend/internal/database"
	"geotemu/backend/internal/platform"
)

const (
	coordinatorEmail = "koordinator@geotemu.id"
	nencyEmail       = "nency.relawan@geotemu.id"
	rakaEmail        = "raka.logistik@geotemu.id"
	demoPoskoLat     = -8.2122666
	demoPoskoLng     = 112.9853235
	demoPoskoAddress = "SMPN 02 Pronojiwo, Lumajang (titik demo; status posko tidak terverifikasi)"
)

type existingAccount struct {
	Email   string
	PoskoID int64
	Role    string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed-demo:", err)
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

	coordinatorPassword := os.Getenv("GEOTEMU_DEMO_COORDINATOR_PASSWORD")
	volunteerPIN := os.Getenv("GEOTEMU_DEMO_VOLUNTEER_PIN")
	if strings.TrimSpace(coordinatorPassword) == "" || strings.TrimSpace(volunteerPIN) == "" {
		return errors.New("set GEOTEMU_DEMO_COORDINATOR_PASSWORD dan GEOTEMU_DEMO_VOLUNTEER_PIN hanya untuk proses ini")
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

	coordinatorHash, err := bcrypt.GenerateFromPassword([]byte(coordinatorPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash coordinator password: %w", err)
	}
	volunteerHash, err := bcrypt.GenerateFromPassword([]byte(volunteerPIN), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash volunteer PIN: %w", err)
	}

	if err := seedAccounts(db, coordinatorHash, volunteerHash); err != nil {
		return err
	}
	fmt.Println("Akun demo GeoTemu siap digunakan pada database development.")
	return nil
}

func validateTarget(appEnv, databaseURL string) error {
	if appEnv != "development" {
		return errors.New("seed demo hanya boleh dijalankan saat APP_ENV=development")
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Hostname() == "" {
		return errors.New("DATABASE_URL tidak valid")
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		return nil
	default:
		return errors.New("seed demo hanya diizinkan ke database lokal")
	}
}

func seedAccounts(db *gorm.DB, coordinatorHash, volunteerHash []byte) error {
	return db.WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
		var rows []existingAccount
		if err := tx.Raw(`
			SELECT lower(email) AS email, posko_id, role
			FROM users
			WHERE lower(email) IN (?, ?, ?)
			FOR UPDATE
		`, coordinatorEmail, nencyEmail, rakaEmail).Scan(&rows).Error; err != nil {
			return fmt.Errorf("check demo accounts: %w", err)
		}
		existing := make(map[string]existingAccount, len(rows))
		for _, row := range rows {
			existing[row.Email] = row
		}
		for email, role := range map[string]string{
			coordinatorEmail: "coordinator",
			nencyEmail:       "volunteer",
			rakaEmail:        "volunteer",
		} {
			if row, ok := existing[email]; ok && row.Role != role {
				return fmt.Errorf("demo email %s is already assigned to a different role", email)
			}
		}

		poskoID, hasCoordinator := existing[coordinatorEmail]
		if !hasCoordinator {
			var err error
			poskoID, err = createDemoPosko(tx)
			if err != nil {
				return err
			}
		} else if err := updateDemoPosko(tx, poskoID.PoskoID); err != nil {
			return err
		}

		if err := upsertCoordinator(tx, poskoID.PoskoID, coordinatorHash); err != nil {
			return err
		}
		if err := upsertVolunteer(tx, poskoID.PoskoID, nencyEmail, "Nency Relawan", "field_assessment", nil, volunteerHash); err != nil {
			return err
		}
		assignedRole := "logistics"
		if err := upsertVolunteer(tx, poskoID.PoskoID, rakaEmail, "Raka Logistik", "logistics", &assignedRole, volunteerHash); err != nil {
			return err
		}
		return nil
	})
}

func createDemoPosko(tx *gorm.DB) (existingAccount, error) {
	var area struct {
		ID int64
	}
	result := tx.Raw(`SELECT id FROM areas WHERE slug = 'semeru' LIMIT 1`).Scan(&area)
	if result.Error != nil {
		return existingAccount{}, fmt.Errorf("find Semeru area: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return existingAccount{}, errors.New("area Semeru belum ada; jalankan migrasi database terlebih dahulu")
	}

	joinToken, err := platform.RandomHex(24)
	if err != nil {
		return existingAccount{}, fmt.Errorf("generate demo posko token: %w", err)
	}
	var posko struct {
		ID int64
	}
	err = tx.Raw(`
		INSERT INTO poskos (
			area_id, name, address, phone, lat, lng, operational_status, stock_note, join_token
		)
		VALUES (?, 'Posko Uji GeoTemu', ?, '080000000000', ?, ?, 'closed', 'Data khusus pengujian', ?)
		RETURNING id
	`, area.ID, demoPoskoAddress, demoPoskoLat, demoPoskoLng, joinToken).Scan(&posko).Error
	if err != nil {
		return existingAccount{}, fmt.Errorf("create closed demo posko: %w", err)
	}
	return existingAccount{PoskoID: posko.ID}, nil
}

func updateDemoPosko(tx *gorm.DB, poskoID int64) error {
	result := tx.Exec(`
		UPDATE poskos SET address = ?, lat = ?, lng = ?, operational_status = 'closed'
		WHERE id = ?
	`, demoPoskoAddress, demoPoskoLat, demoPoskoLng, poskoID)
	if result.Error != nil {
		return fmt.Errorf("update demo posko location: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("update demo posko location: expected 1 row, updated %d", result.RowsAffected)
	}
	return nil
}

func upsertCoordinator(tx *gorm.DB, poskoID int64, passwordHash []byte) error {
	err := tx.Exec(`
		INSERT INTO users (posko_id, name, email, password_hash, role, status)
		VALUES (?, 'Koordinator Demo', ?, ?, 'coordinator', 'verified')
		ON CONFLICT (lower(email)) DO UPDATE SET
			posko_id = EXCLUDED.posko_id,
			name = EXCLUDED.name,
			password_hash = EXCLUDED.password_hash,
			role = EXCLUDED.role,
			status = EXCLUDED.status,
			updated_at = now()
	`, poskoID, coordinatorEmail, string(passwordHash)).Error
	if err != nil {
		return fmt.Errorf("seed coordinator account: %w", err)
	}
	return nil
}

func upsertVolunteer(tx *gorm.DB, poskoID int64, email, name, skill string, assignedRole *string, passwordHash []byte) error {
	err := tx.Exec(`
		INSERT INTO users (posko_id, name, email, password_hash, role, status, skill, assigned_role)
		VALUES (?, ?, ?, ?, 'volunteer', 'verified', ?, ?)
		ON CONFLICT (lower(email)) DO UPDATE SET
			posko_id = EXCLUDED.posko_id,
			name = EXCLUDED.name,
			password_hash = EXCLUDED.password_hash,
			role = EXCLUDED.role,
			status = EXCLUDED.status,
			skill = EXCLUDED.skill,
			assigned_role = EXCLUDED.assigned_role,
			updated_at = now()
	`, poskoID, name, email, string(passwordHash), skill, assignedRole).Error
	if err != nil {
		return fmt.Errorf("seed volunteer account %s: %w", email, err)
	}
	return nil
}
