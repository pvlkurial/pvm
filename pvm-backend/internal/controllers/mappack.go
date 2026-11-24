package controllers

import (
	"errors"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MappackController struct {
	mappackService services.MappackService
}

func NewMappackController(mappackService services.MappackService) *MappackController {
	return &MappackController{mappackService: mappackService}
}

func (t *MappackController) Create(c *gin.Context) {
	mappack := models.Mappack{}
	if err := c.ShouldBindJSON(&mappack); err != nil {
		respondInvalidBody(c, err)
		return
	}
	if mappack.ID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A mappack needs an id"})
		return
	}

	if err := t.mappackService.Create(&mappack); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create mappack", err)
		return
	}
	c.JSON(http.StatusCreated, mappack)
}

func (t *MappackController) GetById(c *gin.Context) {
	mappack, err := t.mappackService.GetByIdWithAchievements(c.Param("mappack_id"), c.Query("player_id"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, mappack)
	case errors.Is(err, services.ErrMappackNotFound):
		respondError(c, http.StatusNotFound, err.Error(), err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to load mappack", err)
	}
}

func (t *MappackController) GetAll(c *gin.Context) {
	mappacks, err := t.mappackService.GetAll()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load mappacks", err)
		return
	}
	c.JSON(http.StatusOK, mappacks)
}

// GetAllCampaigns serves campaigns on their own endpoint so they never mix into
// the pvm listing.
func (t *MappackController) GetAllCampaigns(c *gin.Context) {
	campaigns, err := t.mappackService.GetAllCampaigns()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load campaigns", err)
		return
	}
	c.JSON(http.StatusOK, campaigns)
}

func (t *MappackController) CreateMappackTimeGoal(c *gin.Context) {
	timegoal := models.TimeGoal{}
	if err := c.ShouldBindJSON(&timegoal); err != nil {
		respondInvalidBody(c, err)
		return
	}
	// From the URL, which the permission check covered, never from the body.
	timegoal.ID = 0
	timegoal.MappackID = c.Param("mappack_id")

	if err := t.mappackService.CreateMappackTimeGoal(&timegoal); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create time goal", err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Creation Successful", "data": timegoal})
}

func (t *MappackController) GetAllMappackTimeGoals(c *gin.Context) {
	timegoals, err := t.mappackService.GetAllMappackTimeGoals(c.Param("mappack_id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load time goals", err)
		return
	}
	c.JSON(http.StatusOK, timegoals)
}

// Update saves the whole mappack: its details, time goals, tiers, ranks and
// tracks. Achievements are recalculated in the background afterwards.
func (t *MappackController) Update(c *gin.Context) {
	mappackID := c.Param("mappack_id")

	mappack := models.Mappack{}
	if err := c.ShouldBindJSON(&mappack); err != nil {
		respondInvalidBody(c, err)
		return
	}
	if mappack.ID != "" && mappack.ID != mappackID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The mappack id in the body does not match the URL"})
		return
	}
	mappack.ID = mappackID

	err := t.mappackService.Update(&mappack)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"message": "Mappack updated"})
	case errors.Is(err, services.ErrMappackNotFound):
		respondError(c, http.StatusNotFound, err.Error(), err)
	case errors.Is(err, services.ErrForeignMappackItem):
		respondError(c, http.StatusBadRequest, err.Error(), err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to update mappack", err, "mappack_id", mappackID)
	}
}

func (t *MappackController) DeleteTimeGoal(c *gin.Context) {
	t.deleteChild(c, "Time goal", t.mappackService.DeleteTimeGoal)
}

func (t *MappackController) DeleteTier(c *gin.Context) {
	t.deleteChild(c, "Tier", t.mappackService.DeleteTier)
}

func (t *MappackController) DeleteRank(c *gin.Context) {
	t.deleteChild(c, "Rank", t.mappackService.DeleteRank)
}

// deleteChild deletes the time goal, tier or rank :id of the mappack in the URL.
func (t *MappackController) deleteChild(c *gin.Context, name string, remove func(mappackID string, id int) error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = remove(c.Param("mappack_id"), id)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"message": name + " deleted"})
	case errors.Is(err, gorm.ErrRecordNotFound):
		respondError(c, http.StatusNotFound, name+" not found in this mappack", err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to delete "+name, err)
	}
}
