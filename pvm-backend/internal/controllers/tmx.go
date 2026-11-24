package controllers

import (
	"example/pvm-backend/internal/clients"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TmxController struct {
	client *clients.TmxAPIClient
}

func NewTmxController(client *clients.TmxAPIClient) *TmxController {
	return &TmxController{client: client}
}

func (t *TmxController) SearchTracks(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Track name is required"})
		return
	}

	results, err := t.client.SearchTracksByName(name)
	if err != nil {
		respondError(c, http.StatusBadGateway, "Track fetching failed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}
