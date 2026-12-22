package workers

import (
	"example/pvm-backend/internal/utils/constants"
	"log/slog"
	"time"
)

type staleNameRefresher interface {
	RefreshStaleNames() (int, error)
}

// playerNameWorker keeps player names current, as players can rename
// themselves on Trackmania.
type playerNameWorker struct {
	players staleNameRefresher
}

// Start refreshes one batch of names per interval for as long as the server runs.
func (w *playerNameWorker) Start() {
	slog.Info("player name worker started", "interval_seconds", constants.NameRefreshIntervalInSeconds)
	go func() {
		for {
			time.Sleep(constants.NameRefreshIntervalInSeconds * time.Second)
			count, err := w.players.RefreshStaleNames()
			if err != nil {
				slog.Error("failed to refresh player names", "error", err)
				continue
			}
			slog.Debug("player names refreshed", "count", count)
		}
	}()
}
