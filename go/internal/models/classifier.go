package models

type Classifier struct {
	ID    int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Code  string `gorm:"size:50;unique;not null" json:"code"`
	Name  string `gorm:"size:100;not null" json:"name"`
	Desc  string `gorm:"size:255" json:"desc"`
	Order int    `gorm:"default:0" json:"order"`

	Terms []Term `gorm:"foreignKey:ClassID" json:"terms,omitempty"`
}

func (Classifier) TableName() string {
	return "taxonomy_classifier"
}
