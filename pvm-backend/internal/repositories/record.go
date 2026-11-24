package repositories

import (
	"example/pvm-backend/internal/models"

	"gorm.io/gorm"
)

type RecordRepository interface {
	// Save inserts the record or overwrites the one with the same id.
	Save(record *models.Record) error
	GetByTrackId(trackID string) ([]models.Record, error)
	// GetPlayerBestScore returns gorm.ErrRecordNotFound when the player has no
	// record on the track.
	GetPlayerBestScore(playerID, trackID string) (int, error)
}

type recordRepository struct {
	db *gorm.DB
}

func NewRecordRepository(db *gorm.DB) RecordRepository {
	return &recordRepository{db: db}
}

func (r *recordRepository) Save(record *models.Record) error {
	return r.db.Save(record).Error
}

// GetByTrackId returns each player's latest record on the track.
func (r *recordRepository) GetByTrackId(trackID string) ([]models.Record, error) {
	records := []models.Record{}
	latest := r.db.Table("records").
		Select("player_id, MAX(updated_at) as max_time").
		Where("track_id = ?", trackID).
		Group("player_id")

	err := r.db.
		Preload("Player").
		Joins("INNER JOIN (?) as latest ON records.player_id = latest.player_id AND records.updated_at = latest.max_time", latest).
		Where("records.track_id = ?", trackID).
		Find(&records).Error
	return records, err
}

func (r *recordRepository) GetPlayerBestScore(playerID, trackID string) (int, error) {
	var bestScore *int
	err := r.db.Model(&models.Record{}).
		Where("player_id = ? AND track_id = ?", playerID, trackID).
		Select("MIN(record_time)").
		Scan(&bestScore).Error
	if err != nil {
		return 0, err
	}
	if bestScore == nil {
		return 0, gorm.ErrRecordNotFound
	}
	return *bestScore, nil
}
