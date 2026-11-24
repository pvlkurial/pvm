package controllers

import (
	"errors"
	"example/pvm-backend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AchievementController struct {
	achievementService *services.AchievementService
}

func NewAchievementController(achievementService *services.AchievementService) *AchievementController {
	return &AchievementController{
		achievementService: achievementService,
	}
}

func (c *AchievementController) GetMappackLeaderboard(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")

	limit := 100
	if limitParam := ctx.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	offset := 0
	if offsetParam := ctx.Query("offset"); offsetParam != "" {
		if o, err := strconv.Atoi(offsetParam); err == nil && o >= 0 {
			offset = o
		}
	}

	leaderboard, err := c.achievementService.GetMappackLeaderboard(mappackID, limit, offset)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load leaderboard", err)
		return
	}

	ctx.JSON(http.StatusOK, leaderboard)
}

func (c *AchievementController) GetPlayerAchievements(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")
	playerID := ctx.Param("player_id")

	achievements, err := c.achievementService.GetPlayerAchievements(playerID, mappackID)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load achievements", err)
		return
	}

	ctx.JSON(http.StatusOK, achievements)
}

func (c *AchievementController) GetPlayerRank(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")
	playerID := ctx.Param("player_id")

	rank, err := c.achievementService.GetPlayerRank(playerID, mappackID)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load rank", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"player_id":  playerID,
		"mappack_id": mappackID,
		"rank":       rank,
	})
}

func (c *AchievementController) GetPlayerLeaderboardEntry(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")
	playerID := ctx.Param("player_id")

	entry, err := c.achievementService.GetPlayerLeaderboardEntry(playerID, mappackID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(ctx, http.StatusNotFound, "Player not on leaderboard", err)
		return
	}
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load leaderboard entry", err)
		return
	}

	rank, err := c.achievementService.GetPlayerRank(playerID, mappackID)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load rank", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"entry": entry,
		"rank":  rank,
	})
}

// RecalculateMappackAchievements discards and rebuilds the mappack's
// achievements from records. It runs to completion before responding.
func (c *AchievementController) RecalculateMappackAchievements(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")

	if err := c.achievementService.RebuildMappackAchievements(mappackID); err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to recalculate achievements", err, "mappack_id", mappackID)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Achievements recalculated successfully"})
}
