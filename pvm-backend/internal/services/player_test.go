package services

import (
	"errors"
	"testing"
	"time"

	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
)

// fakeNames holds the stale players, and the names Trackmania has for them.
type fakeNames struct {
	repositories.PlayerRepository
	stale   []string
	current map[string]string
	saved   map[string]string
	down    bool
}

func (f *fakeNames) ClaimStaleNames(before time.Time, limit int) ([]string, error) {
	claimed := f.stale[:min(limit, len(f.stale))]
	f.stale = f.stale[len(claimed):]
	return claimed, nil
}

func (f *fakeNames) FetchPlayerNames(ids []string) ([]models.Player, error) {
	if f.down {
		return nil, errors.New("status 500")
	}
	players := []models.Player{}
	for _, id := range ids {
		if name, ok := f.current[id]; ok {
			players = append(players, models.Player{ID: id, Name: name})
		}
	}
	return players, nil
}

func (f *fakeNames) UpdatePlayersDisplayNames(players *[]models.Player) error {
	for _, player := range *players {
		f.saved[player.ID] = player.Name
	}
	return nil
}

func TestRefreshStaleNames(t *testing.T) {
	cases := []struct {
		name      string
		stale     []string
		down      bool
		wantCount int
		wantSaved int
		wantErr   bool
	}{
		{"nothing stale", nil, false, 0, 0, false},
		{"renamed player", []string{"a"}, false, 1, 1, false},
		{"player without a name keeps the old one", []string{"a", "gone"}, false, 2, 1, false},
		{"only players without a name", []string{"gone"}, false, 1, 0, false},
		{"trackmania is down", []string{"a"}, true, 0, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeNames{stale: tc.stale, current: map[string]string{"a": "new name"}, saved: map[string]string{}, down: tc.down}
			count, err := NewPlayerService(f, f).RefreshStaleNames()
			if count != tc.wantCount || len(f.saved) != tc.wantSaved || (err != nil) != tc.wantErr {
				t.Errorf("count %d, saved %v, err %v; want %d, %d saved, error: %v",
					count, f.saved, err, tc.wantCount, tc.wantSaved, tc.wantErr)
			}
		})
	}
}
