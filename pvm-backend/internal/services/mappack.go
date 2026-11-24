package services

import (
	"errors"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
	"fmt"

	"gorm.io/gorm"
)

var (
	ErrMappackNotFound = errors.New("no such mappack")
	// ErrForeignMappackItem is returned when a mappack save refers to a time
	// goal, tier or rank of another mappack.
	ErrForeignMappackItem = errors.New("refers to an item of another mappack")
)

type MappackService interface {
	Create(mappack *models.Mappack) error
	GetAll() ([]models.Mappack, error)
	GetAllCampaigns() ([]models.Mappack, error)
	GetAllUnfiltered() ([]models.Mappack, error)
	CreateMappackTimeGoal(timegoal *models.TimeGoal) error
	GetAllMappackTimeGoals(mappackID string) ([]models.TimeGoal, error)
	// Update saves the mappack with its time goals, tiers, ranks and tracks,
	// then recalculates its achievements in the background.
	Update(mappack *models.Mappack) error
	DeleteTimeGoal(mappackID string, id int) error
	DeleteTier(mappackID string, id int) error
	DeleteRank(mappackID string, id int) error
	GetByIdWithAchievements(id string, playerID string) (*models.Mappack, error)
}

type mappackService struct {
	mappackRepository  repositories.MappackRepository
	playerRepository   repositories.PlayerRepository
	achievementService *AchievementService
}

func NewMappackService(repo repositories.MappackRepository, playerRepo repositories.PlayerRepository, achievementService *AchievementService) MappackService {
	return &mappackService{
		mappackRepository:  repo,
		playerRepository:   playerRepo,
		achievementService: achievementService,
	}
}

func (s *mappackService) Create(mappack *models.Mappack) error {
	return s.mappackRepository.Create(mappack)
}

func (s *mappackService) GetAll() ([]models.Mappack, error) {
	return s.mappackRepository.GetAll()
}

func (s *mappackService) GetAllCampaigns() ([]models.Mappack, error) {
	return s.mappackRepository.GetAllByType(models.MappackTypeCampaign)
}

func (s *mappackService) GetAllUnfiltered() ([]models.Mappack, error) {
	return s.mappackRepository.GetAllUnfiltered()
}

func (s *mappackService) CreateMappackTimeGoal(timegoal *models.TimeGoal) error {
	return s.mappackRepository.CreateMappackTimeGoal(timegoal)
}

func (s *mappackService) GetAllMappackTimeGoals(mappackID string) ([]models.TimeGoal, error) {
	return s.mappackRepository.GetAllMappackTimeGoals(mappackID)
}

func (s *mappackService) Update(mappack *models.Mappack) error {
	exists, err := s.mappackRepository.Exists(mappack.ID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrMappackNotFound
	}
	if err := s.checkOwnership(mappack); err != nil {
		return err
	}

	if err := s.mappackRepository.Update(mappack); err != nil {
		return err
	}

	// Goal times, tiers and points may all have changed.
	s.achievementService.RecalculateMappackAchievementsAsync(mappack.ID)
	return nil
}

// checkOwnership rejects a save that refers to another mappack's time goals,
// tiers or ranks. The save writes nested rows by id, so such an id would
// otherwise move that row into this mappack. New rows have no id yet.
func (s *mappackService) checkOwnership(mappack *models.Mappack) error {
	owned, err := s.mappackRepository.GetChildIDs(mappack.ID)
	if err != nil {
		return err
	}

	for _, goal := range mappack.TimeGoals {
		if goal != nil && goal.ID != 0 && !owned.TimeGoals[goal.ID] {
			return fmt.Errorf("time goal %d %w", goal.ID, ErrForeignMappackItem)
		}
	}
	for _, tier := range mappack.MappackTier {
		if tier.ID != 0 && !owned.Tiers[tier.ID] {
			return fmt.Errorf("tier %d %w", tier.ID, ErrForeignMappackItem)
		}
	}
	for _, rank := range mappack.MappackRank {
		if rank.ID != 0 && !owned.Ranks[rank.ID] {
			return fmt.Errorf("rank %d %w", rank.ID, ErrForeignMappackItem)
		}
	}
	for _, track := range mappack.MappackTrack {
		if track == nil {
			continue
		}
		if track.TierID != nil && *track.TierID != 0 && !owned.Tiers[*track.TierID] {
			return fmt.Errorf("tier %d %w", *track.TierID, ErrForeignMappackItem)
		}
		for _, goalTime := range track.TimeGoalMappackTrack {
			if goalTime.TimegoalID != 0 && !owned.TimeGoals[goalTime.TimegoalID] {
				return fmt.Errorf("time goal %d %w", goalTime.TimegoalID, ErrForeignMappackItem)
			}
		}
	}
	return nil
}

func (s *mappackService) DeleteTimeGoal(mappackID string, id int) error {
	return s.mappackRepository.DeleteTimeGoal(mappackID, id)
}

func (s *mappackService) DeleteTier(mappackID string, id int) error {
	return s.mappackRepository.DeleteTier(mappackID, id)
}

func (s *mappackService) DeleteRank(mappackID string, id int) error {
	return s.mappackRepository.DeleteRank(mappackID, id)
}

func (s *mappackService) GetByIdWithAchievements(id string, playerID string) (*models.Mappack, error) {
	mappack, err := s.mappackRepository.GetByIdAll(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMappackNotFound
	}
	if err != nil {
		return nil, err
	}

	var playerTotalPoints int
	if playerID != "" {
		entry, err := s.achievementService.GetPlayerLeaderboardEntry(playerID, id)
		if err == nil && entry != nil {
			playerTotalPoints = entry.TotalPoints
		}
	}
	visibleTracks := make([]*models.MappackTrack, 0, len(mappack.MappackTrack))
	for _, track := range mappack.MappackTrack {
		if track.Tier != nil && track.Tier.IsHidden {
			if playerTotalPoints >= track.Tier.Threshold {
				visibleTracks = append(visibleTracks, track)
			}
		} else {
			visibleTracks = append(visibleTracks, track)
		}
	}
	mappack.MappackTrack = visibleTracks

	visibleTiers := make([]models.MappackTier, 0, len(mappack.MappackTier))
	for _, tier := range mappack.MappackTier {
		if !tier.IsHidden || playerTotalPoints >= tier.Threshold {
			visibleTiers = append(visibleTiers, tier)
		}
	}
	mappack.MappackTier = visibleTiers

	// batch player lookups
	authorIDs := make([]string, 0, len(mappack.MappackTrack))
	for _, track := range mappack.MappackTrack {
		authorIDs = append(authorIDs, track.Track.Author)
	}
	players, err := s.playerRepository.GetByIds(authorIDs)
	if err == nil {
		playerMap := make(map[string]string)
		for _, p := range players {
			playerMap[p.ID] = p.Name
		}
		for i := range mappack.MappackTrack {
			if name, ok := playerMap[mappack.MappackTrack[i].Track.Author]; ok {
				mappack.MappackTrack[i].Track.Author = name
			}
		}
	}

	if playerID != "" {
		achievements, err := s.achievementService.GetPlayerAchievements(playerID, id)
		if err == nil && len(achievements) > 0 {
			achievementMap := make(map[string]map[int]*models.PlayerTimeGoalAchievement)
			for _, ach := range achievements {
				if achievementMap[ach.TrackID] == nil {
					achievementMap[ach.TrackID] = make(map[int]*models.PlayerTimeGoalAchievement)
				}
				achCopy := ach
				achievementMap[ach.TrackID][ach.TimeGoalID] = &achCopy
			}

			for i, track := range mappack.MappackTrack {
				trackAchievements := achievementMap[track.TrackID]
				for j := range track.TimeGoalMappackTrack {
					timeGoal := &track.TimeGoalMappackTrack[j]
					if trackAchievements != nil {
						if ach, exists := trackAchievements[timeGoal.TimegoalID]; exists {
							if ach.PlayerTime <= timeGoal.Time {
								timeGoal.IsAchieved = true
								timeGoal.PlayerTime = &ach.PlayerTime
								mappack.MappackTrack[i].PersonalBest = ach.PlayerTime
							}
						}
					}
				}
			}

			trackIDsWithPB := make([]string, 0)
			for _, track := range mappack.MappackTrack {
				if track.PersonalBest > 0 {
					trackIDsWithPB = append(trackIDsWithPB, track.TrackID)
				}
			}
			if len(trackIDsWithPB) > 0 {
				posMap, err := s.achievementService.GetPlayerTrackPositions(playerID, trackIDsWithPB)
				if err == nil {
					for i := range mappack.MappackTrack {
						if pos, ok := posMap[mappack.MappackTrack[i].TrackID]; ok {
							mappack.MappackTrack[i].TrackPosition = pos
						}
					}
				}
			}
		}
	}

	return &mappack, nil
}
