package repositories

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/models/dtos"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PlayerRepository interface {
	GetAll() ([]models.Player, error)
	GetById(id string) (models.Player, error)
	UpdatePlayersDisplayNames(players *[]models.Player) error
	SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error)
	GetByIds(ids []string) ([]models.Player, error)
}

type playerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) PlayerRepository {
	return &playerRepository{db: db}
}

func (t *playerRepository) GetAll() ([]models.Player, error) {
	players := []models.Player{}
	err := t.db.Find(&players).Error
	return players, err
}

func (t *playerRepository) GetById(id string) (models.Player, error) {
	player := models.Player{}
	err := t.db.Where("ID = ?", id).First(&player).Error
	return player, err
}

func (t *playerRepository) UpdatePlayersDisplayNames(players *[]models.Player) error {
	return t.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}).Create(players).Error
}

func (r *playerRepository) SearchPlayersInMappack(mappackID, query string, limit int) ([]dtos.PlayerSearchResult, error) {
	var results []dtos.PlayerSearchResult
	err := r.db.Raw(`
    WITH ranked AS (
      SELECT
        p.id,
        p.name,
        le.total_points,
        RANK() OVER (ORDER BY le.total_points DESC, le.best_achievements_count DESC) as rank
      FROM mappack_leaderboard_entries le
      JOIN players p ON p.id::text = le.player_id
      WHERE le.mappack_id = ?
    )
    SELECT * FROM ranked
    WHERE name ILIKE ?
    ORDER BY
      CASE WHEN name ILIKE ? THEN 0 ELSE 1 END,
      name ASC
    LIMIT ?
  `, mappackID, "%"+EscapeLike(query)+"%", EscapeLike(query)+"%", limit).Scan(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *playerRepository) GetByIds(ids []string) ([]models.Player, error) {
	var players []models.Player
	if len(ids) == 0 {
		return players, nil
	}
	err := r.db.Where("id IN ?", ids).Find(&players).Error
	return players, err
}
