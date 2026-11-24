package controllers

import (
	"errors"
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/services"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RecordController struct {
	recordService        services.RecordService
	recordRefreshService services.RecordRefreshService
}

func NewRecordController(recordService services.RecordService, recordRefreshService services.RecordRefreshService) *RecordController {
	return &RecordController{
		recordService:        recordService,
		recordRefreshService: recordRefreshService,
	}
}

func (t *RecordController) GetByTrackId(c *gin.Context) {
	records, err := t.recordService.GetByTrackId(c.Param("track_id"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, records)
	case errors.Is(err, services.ErrTrackNotFound):
		respondError(c, http.StatusNotFound, err.Error(), err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to load records", err)
	}
}

// FetchNewTrackRecords pulls the top records of a newly added track from Nadeo.
func (t *RecordController) FetchNewTrackRecords(c *gin.Context) {
	count, err := t.recordService.FetchTopRecords(c.Param("track_id"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"message": "Records saved", "count": count})
	case errors.Is(err, services.ErrTrackNotFound):
		respondError(c, http.StatusNotFound, err.Error(), err)
	default:
		respondError(c, http.StatusBadGateway, "Failed to fetch records", err)
	}
}

func (t *RecordController) GetTrackWithRecords(c *gin.Context) {
	track, err := t.recordService.GetTrackWithRecords(c.Param("mappack_id"), c.Param("track_id"), c.Query("player_id"))
	t.respondTrack(c, track, err)
}

func (t *RecordController) GetUIDTrackWithRecords(c *gin.Context) {
	track, err := t.recordService.GetTrackUIDWithRecords(c.Param("mappack_id"), c.Param("track_uid"), c.Query("player_id"))
	t.respondTrack(c, track, err)
}

func (t *RecordController) respondTrack(c *gin.Context, track any, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, track)
	case errors.Is(err, services.ErrTrackNotFound), errors.Is(err, services.ErrTrackNotInMappack):
		respondError(c, http.StatusNotFound, err.Error(), err)
	default:
		respondError(c, http.StatusInternalServerError, "Failed to load track", err)
	}
}

// RefreshOwnRecord pulls the signed-in user's own record for a track from
// Nadeo. For supporters and superadmins, and rate-limited per user.
func (t *RecordController) RefreshOwnRecord(c *gin.Context) {
	user := c.MustGet("user").(*models.User)

	err := t.recordRefreshService.RefreshOwnRecord(user, c.Param("track_id"))
	var cooldown *services.RecordRefreshCooldownError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"message": "Record refreshed"})
	case errors.As(err, &cooldown):
		seconds := int(math.Ceil(cooldown.RetryAfter.Seconds()))
		c.Header("Retry-After", strconv.Itoa(seconds))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": cooldown.Error(), "retry_after_seconds": seconds})
	case errors.Is(err, services.ErrRecordRefreshNotAllowed):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrNoRecordOnTrack), errors.Is(err, services.ErrTrackNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		respondError(c, http.StatusInternalServerError, "Failed to refresh record", err,
			"player_id", user.ID, "track_id", c.Param("track_id"))
	}
}

func (t *RecordController) SubmitPluginPB(c *gin.Context) {
	var req struct {
		MapUID string `json:"mapUid" binding:"required"`
		Time   int    `json:"time" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondInvalidBody(c, err)
		return
	}

	user := c.MustGet("user").(*models.User)

	err := t.recordService.SubmitPluginPB(user.ID, req.MapUID, req.Time)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"personal_best": req.Time})
	case errors.Is(err, services.ErrTrackNotFound):
		respondError(c, http.StatusNotFound, "track not found", err)
	default:
		respondError(c, http.StatusInternalServerError, "failed to save record", err, "player_id", user.ID)
	}
}
