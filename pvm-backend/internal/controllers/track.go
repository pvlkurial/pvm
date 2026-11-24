package controllers

import (
	"errors"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TrackController struct {
	trackService services.TrackService
}

func NewTrackController(trackService services.TrackService) *TrackController {
	return &TrackController{trackService: trackService}
}

func (t *TrackController) GetById(c *gin.Context) {
	track, err := t.trackService.GetById(c.Param("track_id"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, track)
	case errors.Is(err, gorm.ErrRecordNotFound):
		respondError(c, http.StatusNotFound, "No such track", err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to load track", err)
	}
}

func (t *TrackController) GetByMappackId(c *gin.Context) {
	tracks, err := t.trackService.GetByMappackId(c.Param("mappack_id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load tracks", err)
		return
	}
	c.JSON(http.StatusOK, tracks)
}

type addTrackRequest struct {
	TmxID string `json:"tmxId"`
}

func (t *TrackController) AddTrackToMappack(c *gin.Context) {
	var request addTrackRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondInvalidBody(c, err)
		return
	}

	if err := t.trackService.AddTrackToMappack(c.Param("track_id"), c.Param("mappack_id"), request.TmxID); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to add track to mappack", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Track added to mappack"})
}

func (t *TrackController) RemoveTrackFromMappack(c *gin.Context) {
	if err := t.trackService.RemoveTrackFromMappack(c.Param("track_id"), c.Param("mappack_id")); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to remove track from mappack", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Track removed from mappack"})
}

func (t *TrackController) GetTimeGoalsForTrack(c *gin.Context) {
	timegoals, err := t.trackService.GetTimeGoalsForTrack(c.Param("track_id"), c.Param("mappack_id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load time goals", err)
		return
	}
	c.JSON(http.StatusOK, timegoals)
}

func (t *TrackController) UpdateTimeGoalsForTrack(c *gin.Context) {
	var timegoals []models.TimeGoalMappackTrack
	if err := c.ShouldBindJSON(&timegoals); err != nil {
		respondInvalidBody(c, err)
		return
	}

	if err := t.trackService.UpdateTimeGoalsForTrack(c.Param("mappack_id"), c.Param("track_id"), timegoals); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update time goals", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Time goals updated"})
}

type updateTrackRequest struct {
	TmxID *string `json:"tmxID"`
}

// UpdateTrack patches editable track fields. Only the TMX id is editable today;
// everything else on a track comes from Nadeo and would be overwritten by the
// next sync.
func (t *TrackController) UpdateTrack(c *gin.Context) {
	trackID := c.Param("track_id")

	var request updateTrackRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondInvalidBody(c, err)
		return
	}

	if request.TmxID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nothing to update"})
		return
	}

	tmxID := strings.TrimSpace(*request.TmxID)
	if err := t.trackService.UpdateTmxID(trackID, tmxID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "No such track", err)
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to update track", err, "track_id", trackID)
		return
	}

	c.JSON(http.StatusOK, gin.H{"track_id": trackID, "tmxID": tmxID})
}
