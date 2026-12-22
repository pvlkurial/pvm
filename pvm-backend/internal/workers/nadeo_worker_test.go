package workers

import (
	"errors"
	"testing"

	"example/pvm-backend/internal/models"
)

// fakeNadeo serves leaderboards of the given sizes, keyed by map UID, and
// stands in for the track list and the record service too.
type fakeNadeo struct {
	sizes    map[string]int
	tracks   []models.Track
	listErr  error
	failAt   int // offset at which requests fail; 0 for never
	requests int
	waits    int
	lastEnd  int
	saved    map[string]int
}

func (f *fakeNadeo) GetAll() ([]models.Track, error) { return f.tracks, f.listErr }

func (f *fakeNadeo) FetchRecordsOfTrack(uid string, length int, offset int) ([]models.Record, error) {
	f.requests++
	f.lastEnd = offset + length
	if f.failAt > 0 && offset == f.failAt {
		return nil, errors.New("nadeo is down")
	}
	return make([]models.Record, max(0, min(length, f.sizes[uid]-offset))), nil
}

func (f *fakeNadeo) SaveFetchedRecords(trackID string, records []models.Record) error {
	f.saved[trackID] += len(records)
	return nil
}

func runCycle(f *fakeNadeo) {
	f.saved = map[string]int{}
	worker := &nadeoWorker{tracks: f, records: f, nadeo: f, wait: func() { f.waits++ }}
	worker.fetchAllTracks()
}

func TestFetchTrackPaging(t *testing.T) {
	cases := []struct {
		name         string
		size         int
		failAt       int
		wantSaved    int
		wantRequests int
	}{
		{"no records", 0, 0, 0, 1},
		{"one partial page", 42, 0, 42, 1},
		{"past the old limit of 1000", 1234, 0, 1234, 13},
		{"stops at 10000", 25000, 0, 10000, 100},
		{"keeps what it got before a failure", 1000, 300, 300, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeNadeo{
				sizes:  map[string]int{"uid": tc.size},
				tracks: []models.Track{{ID: "track", MapUID: "uid"}},
				failAt: tc.failAt,
			}
			runCycle(f)

			if f.saved["track"] != tc.wantSaved || f.requests != tc.wantRequests {
				t.Errorf("saved %d in %d requests, want %d in %d",
					f.saved["track"], f.requests, tc.wantSaved, tc.wantRequests)
			}
			if f.waits != f.requests {
				t.Errorf("waited %d times for %d requests", f.waits, f.requests)
			}
			if f.lastEnd > 10000 {
				t.Errorf("requested records up to %d, past 10000", f.lastEnd)
			}
		})
	}
}

func TestFailedTrackDoesNotStopTheCycle(t *testing.T) {
	f := &fakeNadeo{
		sizes:  map[string]int{"big": 500, "small": 50},
		tracks: []models.Track{{ID: "a", MapUID: "big"}, {ID: "b", MapUID: "small"}},
		failAt: 100,
	}
	runCycle(f)
	if f.saved["a"] != 100 || f.saved["b"] != 50 {
		t.Errorf("saved %v, want a:100 b:50", f.saved)
	}
}

// The cycle repeats forever, so one with nothing to do must still wait.
func TestIdleCycleWaits(t *testing.T) {
	for name, f := range map[string]*fakeNadeo{
		"no tracks":      {},
		"database error": {listErr: errors.New("database is down")},
	} {
		runCycle(f)
		if f.waits != 1 {
			t.Errorf("%s: waited %d times, want 1", name, f.waits)
		}
	}
}
