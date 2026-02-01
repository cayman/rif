package models

import "time"

type Comment struct {
	ID     int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID int64     `gorm:"not null" json:"node_id"`
	Name   string    `gorm:"size:100;not null" json:"name"`
	Text   string    `gorm:"type:text;not null" json:"text"`
	Date   time.Time `gorm:"type:datetime;not null" json:"date"`
	IP     string    `gorm:"size:45" json:"ip"`
	Level  int       `gorm:"default:0" json:"level"`
}

func (Comment) TableName() string {
	return "comment"
}
