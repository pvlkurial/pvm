package controllers

import (
	"errors"
	"example/pvm-backend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PlayerController struct {
	playerService        services.PlayerService
	playerProfileService services.PlayerProfileService
}

func NewPlayerController(playerService services.PlayerService, playerProfileService services.PlayerProfileService) *PlayerController {
	return &PlayerController{playerService: playerService, playerProfileService: playerProfileService}
}

func (t *PlayerController) GetAll(c *gin.Context) {
	players, err := t.playerService.GetAll()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load players", err)
		return
	}
	c.JSON(http.StatusOK, players)
}

func (c *PlayerController) SearchPlayersInMappack(ctx *gin.Context) {
	mappackID := ctx.Param("mappack_id")
	query := ctx.Query("q")

	if query == "" {
		ctx.JSON(http.StatusOK, []interface{}{})
		return
	}

	limit := 5
	if limitStr := ctx.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 20 {
			limit = l
		}
	}

	players, err := c.playerService.SearchPlayersInMappack(mappackID, query, limit)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to search players", err)
		return
	}

	ctx.JSON(http.StatusOK, players)
}

func (c *PlayerController) GetProfile(ctx *gin.Context) {
	playerID := ctx.Param("player_id")

	profile, err := c.playerProfileService.GetProfile(playerID)
	switch {
	case err == nil:
		ctx.JSON(http.StatusOK, profile)
	case errors.Is(err, services.ErrPlayerNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		respondError(ctx, http.StatusInternalServerError, "Failed to load player profile", err, "player_id", playerID)
	}
}

func (c *PlayerController) GetRecentAchievements(ctx *gin.Context) {
	playerID := ctx.Param("player_id")

	limit := 20
	if l, err := strconv.Atoi(ctx.Query("limit")); err == nil && l > 0 && l <= 50 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(ctx.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	achievements, err := c.playerProfileService.GetRecentAchievements(playerID, limit, offset)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "Failed to load recent achievements", err, "player_id", playerID)
		return
	}
	ctx.JSON(http.StatusOK, achievements)
}
