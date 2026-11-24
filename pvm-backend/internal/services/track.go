package services

import (
	"errors"
	"example/pvm-backend/internal/clients"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
	"example/pvm-backend/internal/utils"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

type TrackService interface {
	GetById(id string) (models.Track, error)
	GetAll() ([]models.Track, error)
	GetByMappackId(mappackID string) ([]models.Track, error)
	// AddTrackToMappack adds a track to a mappack, first importing it from
	// Nadeo if the site does not know it yet.
	AddTrackToMappack(trackID string, mappackID string, tmxID string) error
	RemoveTrackFromMappack(trackID string, mappackID string) error
	GetTimeGoalsForTrack(trackID string, mappackID string) ([]models.TimeGoalMappackTrack, error)
	// UpdateTimeGoalsForTrack sets the time of each goal on a track in a mappack.
	UpdateTimeGoalsForTrack(mappackID string, trackID string, timegoals []models.TimeGoalMappackTrack) error
	UpdateTmxID(trackID string, tmxID string) error
}

type trackService struct {
	trackRepository repositories.TrackRepository
	client          *clients.NadeoAPIClient
}

func NewTrackService(repo repositories.TrackRepository, client *clients.NadeoAPIClient) TrackService {
	return &trackService{trackRepository: repo, client: client}
}

func (s *trackService) GetById(id string) (models.Track, error) {
	return s.trackRepository.GetById(id)
}

func (s *trackService) GetAll() ([]models.Track, error) {
	return s.trackRepository.GetAll()
}

func (s *trackService) GetByMappackId(mappackID string) ([]models.Track, error) {
	return s.trackRepository.GetByMappackId(mappackID)
}

func (s *trackService) AddTrackToMappack(trackID string, mappackID string, tmxID string) error {
	_, err := s.trackRepository.GetById(trackID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := s.importTrack(trackID, tmxID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	return s.trackRepository.AddTrackToMappack(&models.MappackTrack{
		MappackID: mappackID,
		TrackID:   trackID,
		CreatedAt: time.Now(),
	})
}

// importTrack fetches a track from Nadeo and stores it, with the dominant
// colour of its thumbnail.
func (s *trackService) importTrack(trackID string, tmxID string) error {
	track, err := s.client.FetchTrackInfo(trackID)
	if err != nil {
		return fmt.Errorf("fetch track %s from Nadeo: %w", trackID, err)
	}

	color, err := utils.GetDistinctiveColor(track.ThumbnailURL)
	if err != nil {
		slog.Warn("could not read thumbnail colour, using black", "track_id", trackID, "error", err)
		color = "#000000"
	}
	track.DominantColor = color
	track.TmxID = tmxID

	if err := s.trackRepository.Create(track); err != nil {
		return fmt.Errorf("create track: %w", err)
	}
	return nil
}

func (s *trackService) RemoveTrackFromMappack(trackID string, mappackID string) error {
	return s.trackRepository.RemoveTrackFromMappack(trackID, mappackID)
}

func (s *trackService) GetTimeGoalsForTrack(trackID string, mappackID string) ([]models.TimeGoalMappackTrack, error) {
	return s.trackRepository.GetTimeGoalsForTrack(trackID, mappackID)
}

func (s *trackService) UpdateTimeGoalsForTrack(mappackID string, trackID string, timegoals []models.TimeGoalMappackTrack) error {
	now := time.Now()
	for i := range timegoals {
		// Taken from the URL, never the body, so a request scoped to one mappack
		// cannot write another mappack's times.
		timegoals[i].MappackID = mappackID
		timegoals[i].TrackID = trackID
		timegoals[i].UpdatedAt = now
	}
	return s.trackRepository.SaveTimeGoalsForTrack(timegoals)
}

func (s *trackService) UpdateTmxID(trackID string, tmxID string) error {
	return s.trackRepository.UpdateTmxID(trackID, tmxID)
}
