package workers

import (
	"example/pvm-backend/internal/clients"
	"example/pvm-backend/internal/services"
)

type Workers struct {
	nadeo       NadeoWorker
	playerNames *playerNameWorker
}

func NewWorkers(services *services.Services, nadeoClient *clients.NadeoAPIClient) *Workers {
	return &Workers{
		nadeo:       NewNadeoWorker(services.RecordService, services.TracksService, nadeoClient),
		playerNames: &playerNameWorker{players: services.PlayerService},
	}
}

// Start starts every background worker.
func (w *Workers) Start() {
	w.nadeo.Start()
	w.playerNames.Start()
}
