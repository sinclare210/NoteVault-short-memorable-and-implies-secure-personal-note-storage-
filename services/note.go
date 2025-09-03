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

func GetNote(UserID uint) ([]models.Note, error) {
	var notes []models.Note
	err := db.DB.Where("user_id = ?", UserID).Find(&notes).Error
	return notes, err

}

func GetNoteById(ID uint) (models.Note, error) {
	var note models.Note
	err := db.DB.Where("id = ?", ID).First(&note).Error
	return note, err
}

func DeleteNote(ID uint) error {
	var note models.Note

	err := db.DB.Delete(&note, ID).Error
	return err
}

func UpdateNote(ID uint, title, content string) error {
	note := &models.Note{
		Title:   title,
		Content: content,
	}

	return db.DB.Where("id = ?", ID).Updates(note).Error
}
