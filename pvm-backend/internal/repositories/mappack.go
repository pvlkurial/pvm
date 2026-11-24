package repositories

import (
	"example/pvm-backend/internal/models"

	"gorm.io/gorm"
)

type MappackRepository interface {
	Create(mappack *models.Mappack) error
	Exists(id string) (bool, error)
	GetByIdAll(id string) (models.Mappack, error)
	GetAll() ([]models.Mappack, error)
	GetAllByType(mappackType string) ([]models.Mappack, error)
	GetAllUnfiltered() ([]models.Mappack, error)
	// GetChildIDs returns the ids of the mappack's time goals, tiers and ranks.
	GetChildIDs(mappackID string) (MappackChildIDs, error)
	CreateMappackTimeGoal(timegoal *models.TimeGoal) error
	GetAllMappackTimeGoals(mappackID string) ([]models.TimeGoal, error)
	Update(mappack *models.Mappack) error
	GetRanksByMappackIDs(mappackIDs []string) ([]models.MappackRank, error)

	// The deletes are scoped to the mappack: an id from another mappack deletes
	// nothing and returns gorm.ErrRecordNotFound.
	DeleteTimeGoal(mappackID string, id int) error
	DeleteTier(mappackID string, id int) error
	DeleteRank(mappackID string, id int) error
}

// MappackChildIDs lists the rows a mappack owns, as sets keyed by id.
type MappackChildIDs struct {
	TimeGoals map[int]bool
	Tiers     map[int]bool
	Ranks     map[int]bool
}

// The database collates in C, so a plain "name ASC" is byte order and puts every
// uppercase-initial name ahead of every lowercase one. Fold the case to get an
// ordering that reads as alphabetical.
const alphabeticalByName = "LOWER(name) ASC"

type mappackRepository struct {
	db *gorm.DB
}

func NewMappackRepository(db *gorm.DB) MappackRepository {
	return &mappackRepository{db: db}
}

func (t *mappackRepository) Create(mappack *models.Mappack) error {
	return t.db.Create(mappack).Error
}

func (t *mappackRepository) Exists(id string) (bool, error) {
	var count int64
	err := t.db.Model(&models.Mappack{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (t *mappackRepository) GetChildIDs(mappackID string) (MappackChildIDs, error) {
	ids := MappackChildIDs{}
	var err error
	if ids.TimeGoals, err = t.pluckIDs(&models.TimeGoal{}, mappackID); err != nil {
		return ids, err
	}
	if ids.Tiers, err = t.pluckIDs(&models.MappackTier{}, mappackID); err != nil {
		return ids, err
	}
	ids.Ranks, err = t.pluckIDs(&models.MappackRank{}, mappackID)
	return ids, err
}

func (t *mappackRepository) pluckIDs(model any, mappackID string) (map[int]bool, error) {
	var ids []int
	if err := t.db.Model(model).Where("mappack_id = ?", mappackID).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	set := make(map[int]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}
func (t *mappackRepository) GetByIdAll(id string) (models.Mappack, error) {
	mappack := models.Mappack{}
	err := t.db.
		Preload("TimeGoals", func(db *gorm.DB) *gorm.DB {
			return db.Order("multiplier ASC")
		}).
		Preload("MappackTier", func(db *gorm.DB) *gorm.DB {
			return db.Order("order_position ASC").Order("points ASC")
		}).
		Preload("MappackRank").
		Preload("MappackTrack", func(db *gorm.DB) *gorm.DB {
			return db.Joins("LEFT JOIN mappack_tiers ON mappack_tiers.id = mappack_tracks.tier_id").
				Order("mappack_tiers.order_position ASC").
				Order("mappack_tiers.points ASC").
				Order("mappack_tiers.name ASC").
				Order("mappack_tracks.order_position ASC")
		}).
		Preload("MappackTrack.Track").
		Preload("MappackTrack.Tier").
		Preload("MappackTrack.TimeGoalMappackTrack", func(db *gorm.DB) *gorm.DB {
			return db.Joins("JOIN time_goals ON time_goals.id = time_goal_mappack_tracks.timegoal_id").
				Order("time_goals.multiplier ASC")
		}).
		Preload("MappackTrack.TimeGoalMappackTrack.TimeGoal").
		Preload("MapStyle").
		Where("ID = ?", id).
		First(&mappack).Error
	return mappack, err
}

func (t *mappackRepository) GetAll() ([]models.Mappack, error) {
	return t.GetAllByType(models.MappackTypePVM)
}

// GetAllByType returns the active mappacks of a single type, so each type can be
// fetched independently rather than filtered client-side. Featured entries lead,
// and the rest are alphabetical.
func (t *mappackRepository) GetAllByType(mappackType string) ([]models.Mappack, error) {
	mappacks := []models.Mappack{}
	err := t.db.Where("is_active = ?", true).
		Where(`"type" = ?`, mappackType).
		Order("featured DESC").
		Order(alphabeticalByName).
		Find(&mappacks).Error
	return mappacks, err
}

// GetAllUnfiltered returns every mappack regardless of type or active flag, for
// admin surfaces such as permission management.
func (t *mappackRepository) GetAllUnfiltered() ([]models.Mappack, error) {
	mappacks := []models.Mappack{}
	err := t.db.Order("featured DESC").Order(alphabeticalByName).Find(&mappacks).Error
	return mappacks, err
}

func (t *mappackRepository) CreateMappackTimeGoal(timegoal *models.TimeGoal) error {
	return t.db.Create(timegoal).Error
}
func (t *mappackRepository) GetAllMappackTimeGoals(mappackId string) ([]models.TimeGoal, error) {
	timegoals := []models.TimeGoal{}
	err := t.db.Where("mappack_id = ?", mappackId).Find(&timegoals).Error
	return timegoals, err
}

func (t *mappackRepository) Update(mappack *models.Mappack) error {
	// Save writes every column, so CreatedAt would be clobbered with the zero time
	// and MapStyle would be upserted from an empty struct.
	omit := []string{"CreatedAt", "MapStyle"}

	// A mappack with no map style would be written as '' rather than NULL, which
	// violates fk_mappacks_map_style. Leave the column untouched instead.
	if mappack.MapStyleName == "" {
		omit = append(omit, "MapStyleName")
	}

	return t.db.Session(&gorm.Session{FullSaveAssociations: true}).Omit(omit...).Save(mappack).Error
}

// GetRanksByMappackIDs returns the ranks of several mappacks in one query,
// lowest threshold first.
func (r *mappackRepository) GetRanksByMappackIDs(mappackIDs []string) ([]models.MappackRank, error) {
	var ranks []models.MappackRank
	if len(mappackIDs) == 0 {
		return ranks, nil
	}
	err := r.db.Where("mappack_id IN ?", mappackIDs).Order("points_needed ASC").Find(&ranks).Error
	return ranks, err
}

// DeleteTimeGoal removes the goal along with its track times and the
// achievements earned on it. The rows that reference the goal go first, for
// the foreign keys; a goal of another mappack rolls the whole thing back.
func (r *mappackRepository) DeleteTimeGoal(mappackID string, id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("timegoal_id = ? AND mappack_id = ?", id, mappackID).
			Delete(&models.TimeGoalMappackTrack{}).Error; err != nil {
			return err
		}
		if err := tx.Where("time_goal_id = ? AND mappack_id = ?", id, mappackID).
			Delete(&models.PlayerTimeGoalAchievement{}).Error; err != nil {
			return err
		}
		return deleteOwned(tx, &models.TimeGoal{}, mappackID, id)
	})
}

// DeleteTier removes the tier and leaves its tracks unassigned.
func (r *mappackRepository) DeleteTier(mappackID string, id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.MappackTrack{}).Where("tier_id = ? AND mappack_id = ?", id, mappackID).
			Update("tier_id", nil).Error; err != nil {
			return err
		}
		return deleteOwned(tx, &models.MappackTier{}, mappackID, id)
	})
}

func (r *mappackRepository) DeleteRank(mappackID string, id int) error {
	return deleteOwned(r.db, &models.MappackRank{}, mappackID, id)
}

// deleteOwned deletes the row with the id only if it belongs to the mappack.
func deleteOwned(db *gorm.DB, model any, mappackID string, id int) error {
	result := db.Where("id = ? AND mappack_id = ?", id, mappackID).Delete(model)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
