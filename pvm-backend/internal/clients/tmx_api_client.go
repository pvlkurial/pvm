package clients

import (
	"encoding/json"
	"example/pvm-backend/internal/models/dtos/responses"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

const tmxSearchURL = "https://trackmania.exchange/api/maps"

// TmxAPIClient searches Trackmania Exchange.
type TmxAPIClient struct {
	client *http.Client
}

func NewTmxAPIClient() *TmxAPIClient {
	return &TmxAPIClient{client: &http.Client{Timeout: 10 * time.Second}}
}

// SearchTracksByName returns up to five maps whose name matches.
func (c *TmxAPIClient) SearchTracksByName(name string) ([]responses.ResponseTrack, error) {
	params := url.Values{}
	params.Set("fields", "MapId,OnlineMapId,Name,Uploader.UserId,Uploader.Name")
	params.Set("name", name)
	params.Set("count", "5")
	tmxURL := tmxSearchURL + "?" + params.Encode()

	resp, err := c.client.Get(tmxURL)
	if err != nil {
		return nil, fmt.Errorf("TMX request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMX request failed with status %d", resp.StatusCode)
	}

	var searchResponse responses.TmxSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("decode TMX response: %w", err)
	}

	results := make([]responses.ResponseTrack, len(searchResponse.Results))
	for i, track := range searchResponse.Results {
		results[i] = responses.ResponseTrack{
			TrackID:      track.MapId,
			MapUUID:      track.OnlineMapId,
			Name:         track.Name,
			AuthorName:   track.Uploader.Name,
			ThumbnailURL: fmt.Sprintf("https://trackmania.exchange/mapthumb/%d", track.MapId),
		}
	}

	slog.Debug("TMX tracks fetched", "name", name, "count", len(results))
	return results, nil
}
