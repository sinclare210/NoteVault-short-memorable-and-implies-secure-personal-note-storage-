package models

type Note struct {
	ID      uint   `gorm:"primaryKey"`
	Title   string `binding:"required"`
	Content string `binding:"required"`
	UserID  uint   `gorm:"column:user_id"`
}
