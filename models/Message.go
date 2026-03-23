package models

import "time"

type Message struct {
	ID   uint `gorm:"primary_key"`
	From string
	Text string
	Date time.Time
}
