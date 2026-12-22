package services

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/models/dtos"
	"example/pvm-backend/internal/repositories"
	"example/pvm-backend/internal/utils/constants"
	"fmt"
	"time"
)

type PlayerService interface {
	GetAll() ([]models.Player, error)
	SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error)
	// RefreshStaleNames looks up the names checked longest ago, one request's
	// worth, and saves them. Returns how many players were looked up.
	RefreshStaleNames() (int, error)
}

type playerService struct {
	playerRepository repositories.PlayerRepository
	playerNames      playerNameFetcher
}

func NewPlayerService(repo repositories.PlayerRepository, playerNames playerNameFetcher) PlayerService {
	return &playerService{playerRepository: repo, playerNames: playerNames}
}

func (s *playerService) GetAll() ([]models.Player, error) {
	return s.playerRepository.GetAll()
}

func (s *playerService) SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error) {
	return s.playerRepository.SearchPlayersInMappack(mappackID, query, limit)
}

func (s *playerService) RefreshStaleNames() (int, error) {
	// Marked as checked before the lookup, so players whose lookup fails go to
	// the back of the queue instead of blocking everyone behind them.
	before := time.Now().Add(-constants.NameRefreshMinAgeInHours * time.Hour)
	ids, err := s.playerRepository.ClaimStaleNames(before, constants.MaxPlayerNamesPerRequest)
	if err != nil {
		return 0, fmt.Errorf("find stale names: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	players, err := s.playerNames.FetchPlayerNames(ids)
	if err != nil {
		return 0, fmt.Errorf("fetch player names: %w", err)
	}
	if len(players) == 0 {
		return len(ids), nil
	}
	if err := s.playerRepository.UpdatePlayersDisplayNames(&players); err != nil {
		return 0, fmt.Errorf("save player names: %w", err)
	}
	return len(ids), nil
}
