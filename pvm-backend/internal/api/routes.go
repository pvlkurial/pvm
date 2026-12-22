package api

import (
	"example/pvm-backend/internal/clients"
	"example/pvm-backend/internal/controllers"
	"example/pvm-backend/internal/middleware"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/repositories"
	"example/pvm-backend/internal/services"
	"example/pvm-backend/internal/workers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Routes struct {
	*gin.Engine
	DB *gorm.DB

	nadeoWorker workers.NadeoWorker
}

// StartWorkers starts the background workers. Call it after InitRoutes.
func (r *Routes) StartWorkers() {
	r.nadeoWorker.Start()
}

// InitRoutes wires the application together and registers every route. It does
// not start the workers or start serving; the caller does both.
func (r *Routes) InitRoutes() {
	nadeoClient := clients.NewNadeoAPIClient()
	trackmaniaClient := clients.NewTrackmaniaAPIClient()
	tmxClient := clients.NewTmxAPIClient()
	patreonClient := clients.NewPatreonAPIClient()
	repositories := repositories.NewRepositories(r.DB)
	services := services.NewServices(repositories, nadeoClient, trackmaniaClient, patreonClient, r.DB)
	controllers := controllers.NewControllers(services, tmxClient)

	r.nadeoWorker = workers.NewWorkers(services, nadeoClient).NadeoWorker

	// Sessions travel in the Authorization header, never in cookies, so the API
	// can be open to any origin without allowing credentials.
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	authenticate := middleware.AuthMiddleware(services.AuthService)

	auth := r.Group("/auth")
	{
		auth.GET("/login", controllers.AuthController.Login)
		auth.POST("/callback", controllers.AuthController.Callback)
		// For plugin token
		auth.POST("/plugin", controllers.AuthController.PluginLogin)
	}

	// Every handler below is registered on its group, never on r, so the group's
	// middleware actually applies to it.

	authorized := r.Group("/")
	authorized.Use(authenticate)
	{
		authorized.GET("/auth/me", controllers.AuthController.Me)
		authorized.GET("/auth/me/permissions", controllers.AdminController.GetMyPermissions)
		authorized.POST("/auth/refresh", controllers.AuthController.Refresh)
		// A user refreshing their own record: supporters and superadmins, rate-limited.
		authorized.POST("/tracks/:track_id/records/refresh", controllers.RecordController.RefreshOwnRecord)
		authorized.PATCH("/overlay", controllers.OverlayController.Update)
		// Connecting a Patreon profile, which keeps supporter status automatic.
		authorized.GET("/auth/patreon/connect", controllers.PatreonController.Connect)
		authorized.POST("/auth/patreon/callback", controllers.PatreonController.Callback)
		authorized.DELETE("/auth/patreon", controllers.PatreonController.Disconnect)
	}

	// Called by Patreon, authenticated by the signature over the body.
	r.POST("/patreon/webhook", controllers.PatreonController.Webhook)

	// Superadmin panel.
	superAdmin := r.Group("/admin")
	superAdmin.Use(authenticate, middleware.RequireRole(models.RoleSuperAdmin))
	{
		superAdmin.GET("/users", controllers.AdminController.ListUsers)
		superAdmin.PATCH("/users/:user_id/role", controllers.AdminController.UpdateUserRole)
		superAdmin.PATCH("/users/:user_id/supporter", controllers.AdminController.UpdateUserSupporter)
		superAdmin.GET("/users/:user_id/permissions", controllers.AdminController.GetUserPermissions)
		superAdmin.PUT("/users/:user_id/permissions", controllers.AdminController.SetUserPermissions)
		superAdmin.GET("/mappacks", controllers.AdminController.ListManageableMappacks)
		superAdmin.GET("/players", controllers.AdminController.SearchPlayers)
	}

	// Creating a mappack is superadmin-only: admins are scoped to the mappacks
	// granted to them, and a new mappack has no grants yet.
	mappackCreators := r.Group("/")
	mappackCreators.Use(authenticate, middleware.RequireRole(models.RoleSuperAdmin))
	{
		mappackCreators.POST("/mappacks", controllers.MappackController.Create)
	}

	// Managing one mappack: superadmins, and admins granted that mappack.
	mappackManagers := r.Group("/mappacks/:mappack_id")
	mappackManagers.Use(authenticate, middleware.RequireMappackPermission(services.PermissionService))
	{
		mappackManagers.PUT("", controllers.MappackController.Update)
		mappackManagers.POST("/timegoals", controllers.MappackController.CreateMappackTimeGoal)
		mappackManagers.DELETE("/timegoals/:id", controllers.MappackController.DeleteTimeGoal)
		mappackManagers.DELETE("/tiers/:id", controllers.MappackController.DeleteTier)
		mappackManagers.DELETE("/ranks/:id", controllers.MappackController.DeleteRank)

		mappackManagers.POST("/tracks/:track_id", controllers.TrackController.AddTrackToMappack)
		mappackManagers.DELETE("/tracks/:track_id", controllers.TrackController.RemoveTrackFromMappack)
		// The time each goal takes on a track.
		mappackManagers.PATCH("/tracks/:track_id/timegoals", controllers.TrackController.UpdateTimeGoalsForTrack)

		mappackManagers.POST("/recalculate-achievements", controllers.AchievementController.RecalculateMappackAchievements)
	}

	// Track actions not tied to one mappack: any admin.
	admins := r.Group("/")
	admins.Use(authenticate, middleware.RequireRole(models.RoleAdmin))
	{
		admins.PATCH("/tracks/:track_id", controllers.TrackController.UpdateTrack)
		// Pulls the top records for a newly added track from Nadeo.
		admins.POST("/tracks/:track_id/records", controllers.RecordController.FetchNewTrackRecords)
	}

	// Plugin Only Routes (Openplanet)
	plugin := r.Group("/plugin")
	plugin.Use(middleware.PluginAuthMiddleware(services.AuthService))
	{
		plugin.POST("/records/pb", controllers.RecordController.SubmitPluginPB)
	}

	r.GET("/tmx/search", controllers.TmxController.SearchTracks)

	r.GET("/tracks/:track_id", controllers.TrackController.GetById)
	r.GET("/tracks/:track_id/records", controllers.RecordController.GetByTrackId)

	// Credited on the homepage.
	r.GET("/supporters", controllers.PatreonController.ListSupporters)

	r.GET("/players", controllers.PlayerController.GetAll)
	r.GET("/players/:player_id/profile", controllers.PlayerController.GetProfile)
	r.GET("/players/:player_id/achievements", controllers.PlayerController.GetRecentAchievements)

	r.GET("/mappacks", controllers.MappackController.GetAll)
	r.GET("/campaigns", controllers.MappackController.GetAllCampaigns)
	r.GET("/mappacks/:mappack_id", controllers.MappackController.GetById)
	r.GET("/mappacks/:mappack_id/timegoals", controllers.MappackController.GetAllMappackTimeGoals)
	r.GET("/mappacks/:mappack_id/players/search", controllers.PlayerController.SearchPlayersInMappack)

	r.GET("/mappacks/:mappack_id/tracks", controllers.TrackController.GetByMappackId)
	r.GET("/mappacks/:mappack_id/tracks/:track_id", controllers.RecordController.GetTrackWithRecords)
	r.GET("/mappacks/:mappack_id/tracks/:track_id/timegoals", controllers.TrackController.GetTimeGoalsForTrack)
	r.GET("/mappacks/:mappack_id/tracks/uid/:track_uid", controllers.RecordController.GetUIDTrackWithRecords)

	r.GET("/mappacks/:mappack_id/leaderboard", controllers.AchievementController.GetMappackLeaderboard)
	r.GET("/mappacks/:mappack_id/players/:player_id/achievements", controllers.AchievementController.GetPlayerAchievements)
	r.GET("/mappacks/:mappack_id/players/:player_id/rank", controllers.AchievementController.GetPlayerRank)
	r.GET("/mappacks/:mappack_id/players/:player_id/leaderboard-entry", controllers.AchievementController.GetPlayerLeaderboardEntry)

	// OBS overlay: read by player id so one URL follows whatever map is selected.
	r.GET("/overlay/:player_id", controllers.OverlayController.Get)
}
