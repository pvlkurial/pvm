package services

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/models/dtos"
	"example/pvm-backend/internal/repositories"
)

type PlayerService interface {
	GetAll() ([]models.Player, error)
	SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error)
}

type playerService struct {
	playerRepository repositories.PlayerRepository
}

func NewPlayerService(repo repositories.PlayerRepository) PlayerService {
	return &playerService{playerRepository: repo}
}

func (s *playerService) GetAll() ([]models.Player, error) {
	return s.playerRepository.GetAll()
}

func (s *playerService) SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error) {
	return s.playerRepository.SearchPlayersInMappack(mappackID, query, limit)
}
