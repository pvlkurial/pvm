package services

import (
	"errors"
	"fmt"
	"testing"

	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
)

// fakeRecordStore stands in for the repositories and Trackmania's name lookup,
// which like the real one refuses more than 50 players at a time.
type fakeRecordStore struct {
	repositories.TrackRepository
	players map[string]bool
	saved   map[string]bool
	// failFor makes any lookup including this player fail.
	failFor string
	lookups int
}

type (
	fakePlayers struct {
		repositories.PlayerRepository
		store *fakeRecordStore
	}
	fakeRecords struct {
		repositories.RecordRepository
		store *fakeRecordStore
	}
)

func (f *fakeRecordStore) GetById(id string) (models.Track, error) {
	return models.Track{ID: id, Author: "author"}, nil
}

func (f *fakeRecordStore) FetchPlayerNames(ids []string) ([]models.Player, error) {
	f.lookups++
	if len(ids) > 50 {
		return nil, errors.New("status 400")
	}
	players := []models.Player{}
	for _, id := range ids {
		if id == f.failFor {
			return nil, errors.New("status 500")
		}
		players = append(players, models.Player{ID: id, Name: id})
	}
	return players, nil
}

func (f fakePlayers) GetByIds(ids []string) ([]models.Player, error) {
	players := []models.Player{}
	for _, id := range ids {
		if f.store.players[id] {
			players = append(players, models.Player{ID: id})
		}
	}
	return players, nil
}

func (f fakePlayers) UpdatePlayersDisplayNames(players *[]models.Player) error {
	for _, player := range *players {
		f.store.players[player.ID] = true
	}
	return nil
}

// GetPlayerBestScore reports an unbeatable best, so no achievements are checked.
func (f fakeRecords) GetPlayerBestScore(string, string) (int, error) { return 0, nil }

func (f fakeRecords) Save(record *models.Record) error {
	if !f.store.players[record.PlayerID] {
		return errors.New("violates foreign key constraint")
	}
	f.store.saved[record.PlayerID] = true
	return nil
}

func TestSaveFetchedRecordsCreatesPlayers(t *testing.T) {
	cases := []struct {
		name        string
		known       []string
		failFor     string
		wantSaved   int
		wantLookups int
		wantErr     bool
	}{
		// 100 players and the track author.
		{"a full page of unknown players", nil, "", 100, 3, false},
		{"some already known", []string{"author", "p0", "p1"}, "", 100, 2, false},
		// The author is looked up first, so p60 is in the second batch of 50.
		{"one failed batch loses only its own records", nil, "p60", 50, 3, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeRecordStore{players: map[string]bool{}, saved: map[string]bool{}, failFor: tc.failFor}
			for _, id := range tc.known {
				store.players[id] = true
			}
			service := &recordService{
				recordRepository: fakeRecords{store: store},
				playerRepository: fakePlayers{store: store},
				trackRepository:  store,
				playerNames:      store,
			}

			records := make([]models.Record, 100)
			for i := range records {
				records[i] = models.Record{PlayerID: fmt.Sprintf("p%d", i), RecordTime: 1000}
			}

			err := service.SaveFetchedRecords("track", records)
			if (err != nil) != tc.wantErr {
				t.Errorf("err = %v, want error: %v", err, tc.wantErr)
			}
			if len(store.saved) != tc.wantSaved || store.lookups != tc.wantLookups {
				t.Errorf("saved %d with %d lookups, want %d with %d",
					len(store.saved), store.lookups, tc.wantSaved, tc.wantLookups)
			}
		})
	}
}
