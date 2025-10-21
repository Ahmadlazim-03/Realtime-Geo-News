package news

import "time"

type News struct {
	ID           uint      `gorm:"primaryKey"`
	Title        string
	Link         string
	Description  string
	PubDate      time.Time
	Source       string
	LocationName string
	Latitude     float64   `gorm:"-"`
	Longitude    float64   `gorm:"-"`
	Geom         string    `gorm:"type:geography(POINT,4326)"`
	CreatedAt    time.Time
}