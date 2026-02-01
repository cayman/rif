package models

type User struct {
	ID       int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Username string `gorm:"column:login;size:16;unique;not null" json:"username"` // Mapped to 'login' column
	Password string `gorm:"column:password;size:16;not null" json:"-"`            // Hide password in JSON
	Role     string `gorm:"column:role;size:8;not null" json:"role"`
	Name     string `gorm:"column:name;size:32;not null" json:"name"`
}

func (User) TableName() string {
	return "user"
}
