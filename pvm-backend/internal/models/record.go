package models

import "time"

// Record is a player's best time on a track. There is one row per player and
// track, and there are a great many of them, so every lookup needs an index:
// idx_records_track_time finds and ranks a track's times, and
// idx_records_player_track finds one player's.
type Record struct {
	ID         string    `json:"mapRecordId" gorm:"primaryKey"`
	RecordTime int       `json:"score" gorm:"column:record_time;index:idx_records_track_time,priority:2"`
	UpdatedAt  time.Time `json:"updatedAt" gorm:"column:updated_at"`
	PlayerID   string    `json:"accountId" gorm:"type:uuid;column:player_id;index:idx_records_player_track,priority:1"`
	TrackID    string    `json:"mapId" gorm:"type:uuid;column:track_id;index:idx_records_track_time,priority:1;index:idx_records_player_track,priority:2"`
	Player     Player    `json:"player" gorm:"foreignKey:PlayerID"`
	Track      Track     `json:"-" gorm:"foreignKey:TrackID"`
	ZoneID     string    `json:"zoneId" gorm:"column:zone_id"`
	ZoneName   string    `json:"zoneName" gorm:"column:zone_name"`
	Position   int       `json:"position" gorm:"column:position"`
	Timestamp  int64     `json:"timestamp" gorm:"column:timestamp"`
}

// DrivenAt is when the record was set. Records saved before this was stored
// have no timestamp, and the closest known bound for those is now.
func (r Record) DrivenAt() time.Time {
	if r.Timestamp > 0 {
		return time.Unix(r.Timestamp, 0)
	}
	return time.Now()
}

type TrackRecordsResponse struct {
	GroupUID string `json:"groupUid"`
	MapUID   string `json:"mapUid"`
	Tops     []struct {
		ZoneID   string   `json:"zoneId"`
		ZoneName string   `json:"zoneName"`
		Top      []Record `json:"top"`
	} `json:"tops"`
}

type RecordScore struct {
	RespawnCount int `json:"respawnCount"`
	Score        int `json:"score"`
	Time         int `json:"time"`
}

type PlayerRecordResponse struct {
	RecordScore RecordScore `json:"recordScore"`
	// When the record was driven, as ISO 8601 (the leaderboard endpoint gives
	// unix seconds instead, which is what Record.Timestamp holds).
	Timestamp string `json:"timestamp"`
}
