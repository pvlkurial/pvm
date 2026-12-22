package main

import (
	"log/slog"
	"os"

	"example/pvm-backend/internal/api"
	"example/pvm-backend/internal/database"
	"example/pvm-backend/internal/utils/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	logger.Init()

	router := gin.Default()
	db := database.ConnectDatabase()
	database.MigrateDatabase(db)
	database.SeedDatabase(db)

	routes := api.Routes{Engine: router, DB: db}
	routes.InitRoutes()
	routes.StartWorkers()

	if err := router.Run(":8080"); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
