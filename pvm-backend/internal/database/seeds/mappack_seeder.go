package seeds

import (
	"example/pvm-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MappackSeeder struct {
	DB *gorm.DB
}

// seedMappacks makes sure every map style exists. Existing rows are left alone,
// so anything edited since (such as an image) survives a restart.
func (m *MappackSeeder) seedMappacks() error {
	mapStyles := []models.MapStyle{
		{Name: "Tech"},
		{Name: "Fullspeed"},
		{Name: "Dirt"},
		{Name: "RPG"},
		{Name: "Mixed"},
		{Name: "Ice"},
		{Name: "Pathfinding"},
		{Name: "LOL"},
	}

	return m.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&mapStyles).Error
}
