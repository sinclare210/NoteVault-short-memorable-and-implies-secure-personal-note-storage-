package models

type User struct {
	ID       uint `gorm:"primaryKey;autoIncrement"`
	Name     string
	Email    string `gorm:"unique" binding:"required"`
	Password string `binding:"required"`
}
