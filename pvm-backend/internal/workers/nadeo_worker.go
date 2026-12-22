package workers

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/utils/constants"
	"log/slog"
	"time"
)

type NadeoWorker interface {
	Start()
}

// The worker only needs these few methods of the services and the client.
type (
	trackLister interface {
		GetAll() ([]models.Track, error)
	}
	recordSaver interface {
		SaveFetchedRecords(trackID string, records []models.Record) error
	}
	recordFetcher interface {
		FetchRecordsOfTrack(trackUID string, length int, offset int) ([]models.Record, error)
	}
)

type nadeoWorker struct {
	tracks  trackLister
	records recordSaver
	nadeo   recordFetcher
	// wait spaces out the requests to Nadeo; replaced in tests.
	wait func()
}

func NewNadeoWorker(records recordSaver, tracks trackLister, nadeo recordFetcher) NadeoWorker {
	return &nadeoWorker{
		tracks:  tracks,
		records: records,
		nadeo:   nadeo,
		wait:    func() { time.Sleep(constants.FetchIntervalDelayInSeconds * time.Second) },
	}
}

// Start fetches records in the background for as long as the server runs,
// going back to the first track as soon as the last one is done.
func (n *nadeoWorker) Start() {
	slog.Info("nadeo worker started")
	go func() {
		for {
			n.fetchAllTracks()
		}
	}()
}

// fetchAllTracks goes through every track once. It always waits at least once,
// so that repeating it never spins.
func (n *nadeoWorker) fetchAllTracks() {
	start := time.Now()

	tracks, err := n.tracks.GetAll()
	if err != nil {
		slog.Error("failed to get tracks", "error", err)
		n.wait()
		return
	}
	if len(tracks) == 0 {
		n.wait()
		return
	}

	slog.Info("record fetch cycle started", "tracks", len(tracks))
	fetched := 0
	for _, track := range tracks {
		fetched += n.fetchTrack(track)
	}
	slog.Info("record fetch cycle complete",
		"tracks", len(tracks), "records", fetched, "duration", time.Since(start))
}

// fetchTrack saves the track's leaderboard page by page, until its last record
// or MaxRecordsPerTrack, and returns how many records it fetched. It waits
// after every request, including failed ones.
func (n *nadeoWorker) fetchTrack(track models.Track) int {
	fetched := 0
	for offset := 0; offset < constants.MaxRecordsPerTrack; offset += constants.RecordsPerRequest {
		records, err := n.nadeo.FetchRecordsOfTrack(track.MapUID, constants.RecordsPerRequest, offset)
		if err != nil {
			slog.Error("failed to fetch records, skipping the rest of the track until the next cycle",
				"track_id", track.ID, "map_uid", track.MapUID, "offset", offset, "error", err)
			n.wait()
			break
		}
		fetched += len(records)

		if err := n.records.SaveFetchedRecords(track.ID, records); err != nil {
			slog.Error("failed to save fetched records", "track_id", track.ID, "offset", offset, "error", err)
		}
		n.wait()

		if len(records) < constants.RecordsPerRequest {
			break
		}
	}
	slog.Debug("track fetched", "track_id", track.ID, "records", fetched)
	return fetched
}
