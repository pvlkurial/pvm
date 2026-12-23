package repositories

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/models/dtos"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PlayerRepository interface {
	GetAll() ([]models.Player, error)
	GetById(id string) (models.Player, error)
	// UpdatePlayersDisplayNames creates the players or updates their names, and
	// marks the names as just checked.
	UpdatePlayersDisplayNames(players *[]models.Player) error
	// ClaimStaleNames returns up to limit players whose name was last checked
	// before the given time, longest ago first, and marks them as checked now.
	ClaimStaleNames(before time.Time, limit int) ([]string, error)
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
	now := time.Now()
	for i := range *players {
		(*players)[i].NameCheckedAt = &now
	}
	return t.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "name_checked_at"}),
	}).Create(players).Error
}

func (r *playerRepository) ClaimStaleNames(before time.Time, limit int) ([]string, error) {
	var ids []string
	err := r.db.Raw(`
    UPDATE players SET name_checked_at = ?
    WHERE id IN (
      SELECT id FROM players
      WHERE name_checked_at IS NULL OR name_checked_at < ?
      ORDER BY name_checked_at ASC NULLS FIRST
      LIMIT ?
    )
    RETURNING id
  `, time.Now(), before, limit).Scan(&ids).Error
	return ids, err
}

// SearchPlayersInMappack casts both ids: le.player_id is uuid in some databases
// (production) and text in others, depending on when the table was created.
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
      JOIN players p ON p.id::text = le.player_id::text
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
