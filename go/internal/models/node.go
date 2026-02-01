package models

import (
	"time"
)

type Node struct {
	ID     int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Date   time.Time `gorm:"type:datetime;not null" json:"date"`
	Title  string    `gorm:"size:255;not null" json:"title"`
	Text   string    `gorm:"type:text;not null" json:"text"`
	Pic    string    `gorm:"size:255" json:"pic"`
	Key    string    `gorm:"size:255" json:"key"`
	Desc   string    `gorm:"size:255" json:"desc"`
	Hide   bool      `gorm:"default:false" json:"hide"`
	TypeID int64     `gorm:"not null" json:"type_id"`
	Type   NodeType  `gorm:"foreignKey:TypeID" json:"type,omitempty"`

	Terms    []Term    `gorm:"many2many:node_term;joinForeignKey:NodeID;joinReferences:TermID" json:"terms,omitempty"`
	Comments []Comment `gorm:"foreignKey:NodeID" json:"comments,omitempty"`

	// Helper map for templates: TermsMap["head"] -> []Term
	TermsMap map[string][]Term `gorm:"-" json:"terms_map,omitempty"`
}

func (Node) TableName() string {
	return "node"
}

type NodeType struct {
	ID       int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Code     string `gorm:"size:50;unique;not null" json:"code"`
	Name     string `gorm:"size:100;not null" json:"name"`
	Desc     string `gorm:"size:255" json:"desc"`
	TextRows int    `gorm:"default:10" json:"text_rows"`
	Comment  string `gorm:"size:255" json:"comment"`
}

func (NodeType) TableName() string {
	return "node_type"
}
