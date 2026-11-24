package services

import (
	"errors"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

type AchievementService struct {
	achievementRepo repositories.AchievementRepository
	trackRepo       repositories.TrackRepository

	// recalculating holds a *sync.Mutex per mappack, so two recalculations of
	// the same mappack never interleave.
	recalculating sync.Map
}

func NewAchievementService(achievementRepo repositories.AchievementRepository, trackRepo repositories.TrackRepository) *AchievementService {
	return &AchievementService{
		achievementRepo: achievementRepo,
		trackRepo:       trackRepo,
	}
}

// CheckAndUpdateAchievements records every time goal the player's time beats on
// the track, then updates their place on the mappack leaderboard.
//
// achievedAt is when the time was driven, which becomes the achievement's
// date, rather than when it reached the site.
func (s *AchievementService) CheckAndUpdateAchievements(playerID, mappackID, trackID string, playerTime int, achievedAt time.Time) error {
	if err := s.recordAchievements(playerID, mappackID, trackID, playerTime, achievedAt); err != nil {
		return err
	}
	return s.UpdateMappackLeaderboard(playerID, mappackID)
}

// recordAchievements creates or improves the player's achievements on one
// track, without touching the leaderboard.
func (s *AchievementService) recordAchievements(playerID, mappackID, trackID string, playerTime int, achievedAt time.Time) error {
	timeGoals, err := s.trackRepo.GetTrackTimeGoals(mappackID, trackID)
	if err != nil {
		return err
	}

	for _, goal := range timeGoals {
		if playerTime > goal.Time {
			continue
		}

		existing, err := s.achievementRepo.GetAchievement(playerID, mappackID, trackID, goal.TimegoalID)
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			achievement := &models.PlayerTimeGoalAchievement{
				PlayerID:   playerID,
				MappackID:  mappackID,
				TrackID:    trackID,
				TimeGoalID: goal.TimegoalID,
				PlayerTime: playerTime,
				AchievedAt: achievedAt,
			}
			if err := s.achievementRepo.CreateAchievement(achievement); err != nil {
				return err
			}
		case err != nil:
			return err
		case playerTime < existing.PlayerTime:
			if err := s.achievementRepo.UpdateAchievementTime(playerID, mappackID, trackID, goal.TimegoalID, playerTime, achievedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *AchievementService) UpdateMappackLeaderboard(playerID, mappackID string) error {
	totalPoints, achievementsCount, bestAchievementsCount, err := s.achievementRepo.CalculatePlayerPoints(playerID, mappackID)
	if err != nil {
		return err
	}

	return s.achievementRepo.UpsertLeaderboardEntry(&models.MappackLeaderboardEntry{
		PlayerID:              playerID,
		MappackID:             mappackID,
		TotalPoints:           totalPoints,
		AchievementsCount:     achievementsCount,
		BestAchievementsCount: bestAchievementsCount,
	})
}

func (s *AchievementService) GetPlayerAchievements(playerID, mappackID string) ([]models.PlayerTimeGoalAchievement, error) {
	return s.achievementRepo.GetPlayerAchievements(playerID, mappackID)
}

func (s *AchievementService) GetPlayerAchievementsByTrack(playerID, mappackID, trackID string) ([]models.PlayerTimeGoalAchievement, error) {
	return s.achievementRepo.GetPlayerAchievementsByTrack(playerID, mappackID, trackID)
}

func (s *AchievementService) GetMappackLeaderboard(mappackID string, limit, offset int) ([]models.MappackLeaderboardEntry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.achievementRepo.GetLeaderboard(mappackID, limit, offset)
}

func (s *AchievementService) GetPlayerLeaderboardEntry(playerID, mappackID string) (*models.MappackLeaderboardEntry, error) {
	return s.achievementRepo.GetLeaderboardEntry(playerID, mappackID)
}

func (s *AchievementService) GetPlayerRank(playerID, mappackID string) (int, error) {
	return s.achievementRepo.GetPlayerRank(playerID, mappackID)
}

func (s *AchievementService) GetPlayerTrackPositions(playerID string, trackIDs []string) (map[string]int, error) {
	return s.achievementRepo.GetPlayerTrackPositions(playerID, trackIDs)
}

// RecalculateMappackAchievements brings achievements and the leaderboard up to
// date with the mappack's current goals, tiers and records. Achievements
// already earned keep their dates.
func (s *AchievementService) RecalculateMappackAchievements(mappackID string) error {
	unlock := s.lockMappack(mappackID)
	defer unlock()
	return s.recalculate(mappackID)
}

// RecalculateMappackAchievementsAsync runs RecalculateMappackAchievements in the
// background, logging the outcome.
func (s *AchievementService) RecalculateMappackAchievementsAsync(mappackID string) {
	go func() {
		if err := s.RecalculateMappackAchievements(mappackID); err != nil {
			slog.Error("background achievement recalculation failed", "mappack_id", mappackID, "error", err)
		}
	}()
}

// RebuildMappackAchievements discards the mappack's achievements and rebuilds
// them from records alone. Unlike a recalculation this also drops
// achievements whose record no longer exists, but every achievement takes its
// date from its record.
func (s *AchievementService) RebuildMappackAchievements(mappackID string) error {
	unlock := s.lockMappack(mappackID)
	defer unlock()

	if err := s.achievementRepo.DeleteMappackAchievements(mappackID); err != nil {
		return fmt.Errorf("delete achievements: %w", err)
	}
	return s.recalculate(mappackID)
}

func (s *AchievementService) lockMappack(mappackID string) (unlock func()) {
	value, _ := s.recalculating.LoadOrStore(mappackID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// recalculate replays each player's best record on every track of the
// mappack, then updates the leaderboard once per player. The caller holds the
// mappack's lock.
func (s *AchievementService) recalculate(mappackID string) error {
	start := time.Now()

	tracks, err := s.trackRepo.GetTracksInMappack(mappackID)
	if err != nil {
		return fmt.Errorf("get tracks: %w", err)
	}

	// Everyone already ranked is updated too, so a player who lost their
	// achievements also loses their points.
	players, err := s.achievementRepo.GetLeaderboardPlayerIDs(mappackID)
	if err != nil {
		return fmt.Errorf("get leaderboard players: %w", err)
	}
	affected := make(map[string]bool, len(players))
	for _, playerID := range players {
		affected[playerID] = true
	}

	failures := 0
	for _, track := range tracks {
		bestRecords, err := s.achievementRepo.GetPlayerBestRecordsForTrack(track.TrackID)
		if err != nil {
			return fmt.Errorf("get best records for track %s: %w", track.TrackID, err)
		}

		for _, record := range bestRecords {
			affected[record.PlayerID] = true
			if err := s.recordAchievements(record.PlayerID, mappackID, track.TrackID, record.RecordTime, record.DrivenAt()); err != nil {
				failures++
				slog.Error("failed to recalculate achievements",
					"mappack_id", mappackID, "track_id", track.TrackID, "player_id", record.PlayerID, "error", err)
			}
		}
	}

	for playerID := range affected {
		if err := s.UpdateMappackLeaderboard(playerID, mappackID); err != nil {
			failures++
			slog.Error("failed to update leaderboard", "mappack_id", mappackID, "player_id", playerID, "error", err)
		}
	}

	slog.Info("achievements recalculated",
		"mappack_id", mappackID, "tracks", len(tracks), "players", len(affected),
		"failures", failures, "duration", time.Since(start))
	if failures > 0 {
		return fmt.Errorf("%d updates failed while recalculating mappack %s", failures, mappackID)
	}
	return nil
}
