package models

import (
	"time"
)

type Term struct {
	ID         int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID    int64      `gorm:"not null" json:"class_id"`
	Classifier Classifier `gorm:"foreignKey:ClassID" json:"classifier,omitempty"`
	Name       string     `gorm:"size:100;not null" json:"name"`
	Desc       string     `gorm:"size:255" json:"desc"`
	Title      string     `gorm:"size:255" json:"title"`
	Pic        string     `gorm:"size:255" json:"pic"`
	Order      int        `gorm:"default:0" json:"order"`
	Date       time.Time  `gorm:"type:datetime" json:"date"`

	Nodes []Node `gorm:"many2many:node_term;joinForeignKey:TermID;joinReferences:NodeID" json:"nodes,omitempty"`

	// Calculated fields
	Count    int `gorm:"->;<-:false" json:"count"` // Read-only
	FontSize int `gorm:"-" json:"font_size"`       // Purely calculated in Go
}

func (Term) TableName() string {
	return "taxonomy_term"
}

type NodeTerm struct {
	NodeID    int64  `gorm:"primaryKey" json:"node_id"`
	TermID    int64  `gorm:"primaryKey" json:"term_id"`
	TermValue string `gorm:"size:255" json:"term_value"`
}

func (NodeTerm) TableName() string {
	return "node_term"
}
