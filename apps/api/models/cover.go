package models

import "time"

type Cover struct {
	URL          string `gorm:"column:url;primaryKey"`
	ETag         string `gorm:"column:etag"`
	LastModified string
	CheckedAt    time.Time
	Version      int // how many times the image has changed without getting a new URL
}
