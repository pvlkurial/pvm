package services

import (
	"errors"
	"example/pvm-backend/internal/clients"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/models/dtos"
	"example/pvm-backend/internal/repositories"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

var (
	ErrTrackNotFound = errors.New("no such track")
	// ErrTrackNotInMappack is returned when a track exists but is not part of
	// the mappack it was requested through.
	ErrTrackNotInMappack = errors.New("track is not in this mappack")
)

// newRecordsFetchCount is how many top records are pulled for a newly added track.
const newRecordsFetchCount = 5

type RecordService interface {
	GetByTrackId(trackID string) ([]models.Record, error)
	// SaveFetchedRecords stores records for one track, creating any players not
	// yet known, and updates achievements for each improved time.
	SaveFetchedRecords(trackID string, records []models.Record) error
	// FetchTopRecords pulls the current top records of a track from Nadeo and
	// saves them. Returns how many were fetched.
	FetchTopRecords(trackID string) (int, error)
	// SubmitPluginPB saves a personal best the Openplanet plugin reports for the
	// player on the map with the given UID.
	SubmitPluginPB(playerID string, mapUID string, recordTime int) error
	GetTrackWithRecords(mappackID string, trackID string, playerID string) (dtos.TrackInMappackDto, error)
	GetTrackUIDWithRecords(mappackID string, trackUID string, playerID string) (dtos.TrackInMappackDto, error)
}

type recordService struct {
	recordRepository   repositories.RecordRepository
	playerRepository   repositories.PlayerRepository
	trackRepository    repositories.TrackRepository
	trackmaniaClient   *clients.TrackmaniaAPIClient
	nadeoClient        *clients.NadeoAPIClient
	achievementService *AchievementService
}

func NewRecordService(recordRepo repositories.RecordRepository,
	playerRepo repositories.PlayerRepository,
	trackRepo repositories.TrackRepository,
	trackmaniaClient *clients.TrackmaniaAPIClient,
	nadeoClient *clients.NadeoAPIClient,
	achievementService *AchievementService) RecordService {
	return &recordService{
		recordRepository:   recordRepo,
		playerRepository:   playerRepo,
		trackRepository:    trackRepo,
		trackmaniaClient:   trackmaniaClient,
		nadeoClient:        nadeoClient,
		achievementService: achievementService,
	}
}

func (s *recordService) GetByTrackId(trackID string) ([]models.Record, error) {
	if _, err := s.trackRepository.GetById(trackID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTrackNotFound
		}
		return nil, err
	}
	return s.recordRepository.GetByTrackId(trackID)
}

// recordID is the primary key of a player's record on a track. There is one
// row per player and track, overwritten as the record improves.
func recordID(trackID, playerID string) string {
	return fmt.Sprintf("%s_%s", trackID, playerID)
}

func (s *recordService) SaveFetchedRecords(trackID string, records []models.Record) error {
	if len(records) == 0 {
		return nil
	}

	track, err := s.trackRepository.GetById(trackID)
	if err != nil {
		return fmt.Errorf("load track %s: %w", trackID, err)
	}

	// The author is looked up alongside the drivers so the track can show their name.
	playerIDs := make([]string, 0, len(records)+1)
	playerIDs = append(playerIDs, track.Author)
	for _, record := range records {
		playerIDs = append(playerIDs, record.PlayerID)
	}
	if err := s.ensurePlayersExist(playerIDs); err != nil {
		return err
	}

	now := time.Now()
	improved := make([]models.Record, 0, len(records))
	for _, record := range records {
		record.TrackID = trackID
		record.ID = recordID(trackID, record.PlayerID)
		record.UpdatedAt = now

		isPB, err := s.isPersonalBest(record.PlayerID, trackID, record.RecordTime)
		if err != nil {
			slog.Error("failed to check personal best", "player_id", record.PlayerID, "track_id", trackID, "error", err)
			continue
		}
		if err := s.recordRepository.Save(&record); err != nil {
			slog.Error("failed to save record", "player_id", record.PlayerID, "track_id", trackID, "error", err)
			continue
		}
		if isPB {
			improved = append(improved, record)
		}
	}

	slog.Debug("records saved", "track_id", trackID, "count", len(records), "improved", len(improved))
	if len(improved) > 0 {
		s.checkAchievementsForRecords(trackID, improved)
	}
	return nil
}

// ensurePlayersExist creates any player not yet in the database, with their
// display name from Trackmania.
func (s *recordService) ensurePlayersExist(playerIDs []string) error {
	known, err := s.playerRepository.GetByIds(playerIDs)
	if err != nil {
		return fmt.Errorf("look up players: %w", err)
	}
	knownIDs := make(map[string]bool, len(known))
	for _, player := range known {
		knownIDs[player.ID] = true
	}

	missing := make([]string, 0)
	for _, id := range playerIDs {
		if id != "" && !knownIDs[id] {
			knownIDs[id] = true // once, even if listed twice
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	players, err := s.trackmaniaClient.FetchPlayerNames(missing)
	if err != nil {
		return fmt.Errorf("fetch player names: %w", err)
	}
	if len(players) == 0 {
		return nil
	}
	if err := s.playerRepository.UpdatePlayersDisplayNames(&players); err != nil {
		return fmt.Errorf("save players: %w", err)
	}
	slog.Info("players created", "count", len(players))
	return nil
}

func (s *recordService) FetchTopRecords(trackID string) (int, error) {
	track, err := s.trackRepository.GetById(trackID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrTrackNotFound
	}
	if err != nil {
		return 0, err
	}

	records, err := s.nadeoClient.FetchRecordsOfTrack(track.MapUID, newRecordsFetchCount, 0)
	if err != nil {
		return 0, fmt.Errorf("fetch records from Nadeo: %w", err)
	}
	if err := s.SaveFetchedRecords(track.ID, records); err != nil {
		return 0, err
	}
	return len(records), nil
}

func (s *recordService) SubmitPluginPB(playerID string, mapUID string, recordTime int) error {
	track, err := s.trackRepository.GetByUID(mapUID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrTrackNotFound
	}
	if err != nil {
		return err
	}

	// The plugin submits a PB as soon as it is driven, so it was set just now.
	record := models.Record{
		PlayerID:   playerID,
		RecordTime: recordTime,
		Timestamp:  time.Now().Unix(),
	}
	return s.SaveFetchedRecords(track.ID, []models.Record{record})
}

func (s *recordService) GetTrackWithRecords(mappackID string, trackID string, playerID string) (dtos.TrackInMappackDto, error) {
	track, err := s.trackRepository.GetById(trackID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dtos.TrackInMappackDto{}, ErrTrackNotFound
	}
	if err != nil {
		return dtos.TrackInMappackDto{}, err
	}
	return s.buildTrackInMappack(mappackID, track, playerID)
}

func (s *recordService) GetTrackUIDWithRecords(mappackID string, trackUID string, playerID string) (dtos.TrackInMappackDto, error) {
	track, err := s.trackRepository.GetByUID(trackUID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dtos.TrackInMappackDto{}, ErrTrackNotFound
	}
	if err != nil {
		return dtos.TrackInMappackDto{}, err
	}
	return s.buildTrackInMappack(mappackID, track, playerID)
}

// buildTrackInMappack assembles a track as it appears in one mappack: its
// records, tier, time goals and, when playerID is set, that player's progress.
func (s *recordService) buildTrackInMappack(mappackID string, track models.Track, playerID string) (dtos.TrackInMappackDto, error) {
	mappackTrack, err := s.trackRepository.GetTrackInMappackInfo(mappackID, track.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dtos.TrackInMappackDto{}, ErrTrackNotInMappack
	}
	if err != nil {
		return dtos.TrackInMappackDto{}, err
	}

	records, err := s.recordRepository.GetByTrackId(track.ID)
	if err != nil {
		return dtos.TrackInMappackDto{}, err
	}

	trackTimeGoals, err := s.trackRepository.GetTrackTimeGoals(mappackID, track.ID)
	if err != nil {
		return dtos.TrackInMappackDto{}, err
	}

	achieved := make(map[int]models.PlayerTimeGoalAchievement)
	personalBest := 0
	if playerID != "" {
		achievements, err := s.achievementService.GetPlayerAchievementsByTrack(playerID, mappackID, track.ID)
		if err != nil {
			return dtos.TrackInMappackDto{}, err
		}
		for _, achievement := range achievements {
			achieved[achievement.TimeGoalID] = achievement
		}

		best, err := s.recordRepository.GetPlayerBestScore(playerID, track.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return dtos.TrackInMappackDto{}, err
		}
		personalBest = best
	}

	timeGoals := make([]dtos.TrackTimeGoalDto, 0, len(trackTimeGoals))
	for _, goal := range trackTimeGoals {
		dto := dtos.TrackTimeGoalDto{
			TimeGoalID: goal.TimegoalID,
			Name:       goal.TimeGoal.Name,
			Time:       goal.Time,
			Multiplier: goal.TimeGoal.Multiplier,
		}
		// An achievement only counts while the player's time still beats the
		// goal, which may have been made harder since.
		if achievement, ok := achieved[goal.TimegoalID]; ok && achievement.PlayerTime <= goal.Time {
			playerTime := achievement.PlayerTime
			dto.IsAchieved = true
			dto.PlayerTime = &playerTime
		}
		timeGoals = append(timeGoals, dto)
	}

	tier := models.MappackTier{Name: "Unranked"}
	if mappackTrack.Tier != nil {
		tier = *mappackTrack.Tier
	}

	authorName := track.Author
	if author, err := s.playerRepository.GetById(track.Author); err == nil {
		authorName = author.Name
	}

	return dtos.TrackInMappackDto{
		ID:                       track.ID,
		MapID:                    track.MapID,
		MapUID:                   track.MapUID,
		Name:                     track.Name,
		Author:                   authorName,
		Submitter:                track.Submitter,
		AuthorScore:              track.AuthorScore,
		GoldScore:                track.GoldScore,
		SilverScore:              track.SilverScore,
		BronzeScore:              track.BronzeScore,
		CollectionName:           track.CollectionName,
		Filename:                 track.Filename,
		MapType:                  track.MapType,
		MapStyle:                 track.MapStyle,
		IsPlayable:               track.IsPlayable,
		CreatedWithGamepadEditor: track.CreatedWithGamepadEditor,
		CreatedWithSimpleEditor:  track.CreatedWithSimpleEditor,
		Timestamp:                track.Timestamp,
		FileURL:                  track.FileURL,
		ThumbnailURL:             track.ThumbnailURL,
		Time:                     int(time.Now().Unix()),
		UpdatedAt:                track.UpdatedAt,
		Records:                  records,
		TimeGoals:                timeGoals,
		DominantColor:            track.DominantColor,
		Tier:                     tier,
		PersonalBest:             personalBest,
		TmxID:                    track.TmxID,
	}, nil
}

func (s *recordService) checkAchievementsForRecords(trackID string, records []models.Record) {
	mappackIDs, err := s.trackRepository.GetMappacksForTrack(trackID)
	if err != nil {
		slog.Error("failed to get mappacks for track", "track_id", trackID, "error", err)
		return
	}

	for _, record := range records {
		for _, mappackID := range mappackIDs {
			err := s.achievementService.CheckAndUpdateAchievements(
				record.PlayerID,
				mappackID,
				trackID,
				record.RecordTime,
				record.DrivenAt(),
			)
			if err != nil {
				slog.Error("failed to update achievements",
					"player_id", record.PlayerID, "track_id", trackID, "mappack_id", mappackID, "error", err)
			}
		}
	}
}

func (s *recordService) isPersonalBest(playerID, trackID string, score int) (bool, error) {
	bestScore, err := s.recordRepository.GetPlayerBestScore(playerID, trackID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return score < bestScore, nil
}
