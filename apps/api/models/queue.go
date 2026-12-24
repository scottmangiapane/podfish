package models

type QueueItem struct {
	UserID    string `gorm:"primaryKey"`
	EpisodeID string `gorm:"primaryKey"`
	Position  int
}
