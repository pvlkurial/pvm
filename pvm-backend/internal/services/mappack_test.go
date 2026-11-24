package services

import (
	"errors"
	"testing"

	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
)

// fakeMappackRepository owns time goal 1, tier 10 and rank 100.
type fakeMappackRepository struct {
	repositories.MappackRepository
}

func (fakeMappackRepository) GetChildIDs(string) (repositories.MappackChildIDs, error) {
	return repositories.MappackChildIDs{
		TimeGoals: map[int]bool{1: true},
		Tiers:     map[int]bool{10: true},
		Ranks:     map[int]bool{100: true},
	}, nil
}

func TestMappackOwnershipCheck(t *testing.T) {
	foreign := 99
	own := 10
	cases := []struct {
		name    string
		mappack models.Mappack
		wantErr bool
	}{
		{"own and new items", models.Mappack{
			TimeGoals:   []*models.TimeGoal{{ID: 1}, {ID: 0}},
			MappackTier: []models.MappackTier{{ID: 10}, {ID: 0}},
			MappackRank: []models.MappackRank{{ID: 100}},
			MappackTrack: []*models.MappackTrack{{TierID: &own,
				TimeGoalMappackTrack: []models.TimeGoalMappackTrack{{TimegoalID: 1}}}},
		}, false},
		{"another mappack's goal", models.Mappack{TimeGoals: []*models.TimeGoal{{ID: 2}}}, true},
		{"another mappack's tier", models.Mappack{MappackTier: []models.MappackTier{{ID: 11}}}, true},
		{"another mappack's rank", models.Mappack{MappackRank: []models.MappackRank{{ID: 101}}}, true},
		{"track in another mappack's tier", models.Mappack{MappackTrack: []*models.MappackTrack{{TierID: &foreign}}}, true},
		{"track time for another mappack's goal", models.Mappack{MappackTrack: []*models.MappackTrack{{
			TimeGoalMappackTrack: []models.TimeGoalMappackTrack{{TimegoalID: 2}}}}}, true},
	}

	service := &mappackService{mappackRepository: fakeMappackRepository{}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := service.checkOwnership(&tc.mappack)
			if tc.wantErr != errors.Is(err, ErrForeignMappackItem) {
				t.Fatalf("err = %v, want foreign item error: %v", err, tc.wantErr)
			}
		})
	}
}
