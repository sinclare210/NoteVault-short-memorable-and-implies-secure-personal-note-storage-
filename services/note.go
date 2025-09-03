package services

import (
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/db"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/models"
)

func CreateNote(Title string, Content string, UserID uint) error {

	note := &models.Note{
		Title:   Title,
		Content: Content,
		UserID:  UserID,
	}

	result := db.DB.Create(note)
	if result.Error != nil {
		return result.Error
	}

	return nil

}
