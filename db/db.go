package db

import (
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("Could not connect to database")
	}

	err = DB.AutoMigrate(&models.User{}, &models.Note{})
	if err != nil {
		panic("Could not create table")
	}
}
