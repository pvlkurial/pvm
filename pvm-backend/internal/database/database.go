package database

import (
	"example/pvm-backend/internal/database/seeds"
	"example/pvm-backend/internal/models"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func ConnectDatabase() *gorm.DB {
	godotenv.Load(".env")
	dsn := os.Getenv("CONNECTION_STRING")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	return db
}

// MigrateDatabase brings the schema up to date. A failed migration stops the
// server: running against a half-migrated schema fails later in confusing ways.
func MigrateDatabase(db *gorm.DB) {
	// Tables that others reference come first, or their foreign keys cannot be
	// created on an empty database.
	err := db.AutoMigrate(
		&models.User{},
		&models.MapStyle{},
		&models.Player{},
		&models.Track{},
		&models.Mappack{},
		&models.MappackTier{},
		&models.MappackRank{},
		&models.TimeGoal{},
		&models.MappackTrack{},
		&models.TimeGoalMappackTrack{},
		&models.Record{},
		&models.PlayerTimeGoalAchievement{},
		&models.MappackLeaderboardEntry{},
		&models.MappackPermission{},
		&models.OverlaySelection{},
	)
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	promoteInitialSuperAdmin(db)
}

// promoteInitialSuperAdmin bootstraps the superadmin role by promoting the
// pre-existing admins the first time the role is introduced. Guarded on there
// being no superadmin yet, so later admins are not promoted automatically.
func promoteInitialSuperAdmin(db *gorm.DB) {
	var superAdmins int64
	if err := db.Model(&models.User{}).Where("role = ?", models.RoleSuperAdmin).Count(&superAdmins).Error; err != nil {
		slog.Error("failed to count superadmins", "error", err)
		return
	}
	if superAdmins > 0 {
		return
	}

	result := db.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Update("role", models.RoleSuperAdmin)
	if result.Error != nil {
		slog.Error("failed to promote initial superadmin", "error", result.Error)
		return
	}
	if result.RowsAffected > 0 {
		slog.Info("promoted existing admins to superadmin", "count", result.RowsAffected)
	}
}

func SeedDatabase(db *gorm.DB) {
	seeders := seeds.NewSeeders(db)
	if err := seeders.SeedAll(); err != nil {
		slog.Error("failed to seed database", "error", err)
	}
}
