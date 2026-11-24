package repositories

import (
	"example/pvm-backend/internal/models"

	"gorm.io/gorm"
)

type TrackRepository interface {
	Create(track *models.Track) error
	GetById(id string) (models.Track, error)
	GetByUID(uid string) (models.Track, error)
	GetAll() ([]models.Track, error)
	GetByMappackId(mappackID string) ([]models.Track, error)
	AddTrackToMappack(mappackTrack *models.MappackTrack) error
	RemoveTrackFromMappack(trackID string, mappackID string) error
	GetTimeGoalsForTrack(trackID string, mappackID string) ([]models.TimeGoalMappackTrack, error)
	SaveTimeGoalsForTrack(timegoals []models.TimeGoalMappackTrack) error
	GetTrackInMappackInfo(mappackID string, trackID string) (models.MappackTrack, error)
	GetMappacksForTrack(trackID string) ([]string, error)
	// GetTrackTimeGoals returns a track's goal times with each goal preloaded.
	GetTrackTimeGoals(mappackID, trackID string) ([]models.TimeGoalMappackTrack, error)
	GetTracksInMappack(mappackID string) ([]models.MappackTrack, error)
	UpdateTmxID(trackID string, tmxID string) error
}

type trackRepository struct {
	db *gorm.DB
}

func NewTrackRepository(db *gorm.DB) TrackRepository {
	return &trackRepository{db: db}
}

func (r *trackRepository) Create(track *models.Track) error {
	return r.db.Save(track).Error
}

func (r *trackRepository) GetById(id string) (models.Track, error) {
	track := models.Track{}
	err := r.db.Where("id = ?", id).First(&track).Error
	return track, err
}

func (r *trackRepository) GetByUID(uid string) (models.Track, error) {
	track := models.Track{}
	err := r.db.Where("map_uid = ?", uid).First(&track).Error
	return track, err
}

func (r *trackRepository) GetAll() ([]models.Track, error) {
	var tracks []models.Track
	err := r.db.Find(&tracks).Error
	return tracks, err
}

func (r *trackRepository) GetByMappackId(mappackID string) ([]models.Track, error) {
	tracks := []models.Track{}
	err := r.db.Joins("JOIN mappack_tracks ON mappack_tracks.track_id = tracks.id AND mappack_tracks.mappack_id = ?", mappackID).
		Find(&tracks).Error
	return tracks, err
}

func (r *trackRepository) AddTrackToMappack(mappackTrack *models.MappackTrack) error {
	return r.db.Create(mappackTrack).Error
}

// RemoveTrackFromMappack drops the track and its goal times from the mappack,
// together or not at all.
func (r *trackRepository) RemoveTrackFromMappack(trackID string, mappackID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("track_id = ? AND mappack_id = ?", trackID, mappackID).
			Delete(&models.TimeGoalMappackTrack{}).Error; err != nil {
			return err
		}
		return tx.Where("track_id = ? AND mappack_id = ?", trackID, mappackID).
			Delete(&models.MappackTrack{}).Error
	})
}

func (r *trackRepository) GetTimeGoalsForTrack(trackID string, mappackID string) ([]models.TimeGoalMappackTrack, error) {
	var timegoals []models.TimeGoalMappackTrack
	err := r.db.Where("track_id = ? AND mappack_id = ?", trackID, mappackID).Find(&timegoals).Error
	return timegoals, err
}

func (r *trackRepository) SaveTimeGoalsForTrack(timegoals []models.TimeGoalMappackTrack) error {
	if len(timegoals) == 0 {
		return nil
	}
	return r.db.Save(&timegoals).Error
}

func (r *trackRepository) GetTrackInMappackInfo(mappackID string, trackID string) (models.MappackTrack, error) {
	mappackTrack := models.MappackTrack{}
	err := r.db.Preload("Tier").Where("mappack_id = ? AND track_id = ?", mappackID, trackID).First(&mappackTrack).Error
	return mappackTrack, err
}

func (r *trackRepository) GetMappacksForTrack(trackID string) ([]string, error) {
	var mappackIDs []string
	err := r.db.Model(&models.MappackTrack{}).
		Where("track_id = ?", trackID).
		Pluck("mappack_id", &mappackIDs).Error
	return mappackIDs, err
}

func (r *trackRepository) GetTrackTimeGoals(mappackID, trackID string) ([]models.TimeGoalMappackTrack, error) {
	var timeGoals []models.TimeGoalMappackTrack
	err := r.db.
		Preload("TimeGoal").
		Where("mappack_id = ? AND track_id = ?", mappackID, trackID).
		Find(&timeGoals).Error
	return timeGoals, err
}

func (r *trackRepository) GetTracksInMappack(mappackID string) ([]models.MappackTrack, error) {
	var tracks []models.MappackTrack
	err := r.db.Where("mappack_id = ?", mappackID).Find(&tracks).Error
	return tracks, err
}

// UpdateTmxID updates only the Trackmania Exchange id, leaving the rest of the
// track record — which is synced from Nadeo — untouched.
func (r *trackRepository) UpdateTmxID(trackID string, tmxID string) error {
	result := r.db.Model(&models.Track{}).
		Where("id = ?", trackID).
		Update("tmx_id", tmxID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
