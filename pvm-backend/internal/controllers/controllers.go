package controllers

import (
	"example/pvm-backend/internal/clients"
	"example/pvm-backend/internal/services"
)

type Controllers struct {
	MappackController     *MappackController
	PlayerController      *PlayerController
	RecordController      *RecordController
	TrackController       *TrackController
	AchievementController *AchievementController
	AuthController        *AuthController
	TmxController         *TmxController
	AdminController       *AdminController
	OverlayController     *OverlayController
	PatreonController     *PatreonController
}

func NewControllers(services *services.Services, tmxClient *clients.TmxAPIClient) *Controllers {
	return &Controllers{
		MappackController:     NewMappackController(services.MappackService),
		PlayerController:      NewPlayerController(services.PlayerService, services.PlayerProfile),
		RecordController:      NewRecordController(services.RecordService, services.RecordRefresh),
		TrackController:       NewTrackController(services.TracksService),
		AchievementController: NewAchievementController(services.AchievementService),
		AuthController:        NewAuthController(services.AuthService),
		TmxController:         NewTmxController(tmxClient),
		AdminController:       NewAdminController(services.PermissionService, services.MappackService),
		OverlayController:     NewOverlayController(services.OverlayService),
		PatreonController:     NewPatreonController(services.PatreonService),
	}
}
