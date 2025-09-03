package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/models"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/services"
)

func createNote(context *gin.Context) {
	var note models.Note

	err := context.ShouldBindJSON(&note)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Inputs"})
		return
	}

	User_ID, ok := context.Get("ID")
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not a User"})
		return
	}

	user_Id, ok := User_ID.(uint)
	note.UserID = user_Id
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not a User"})
		return
	}

	err = services.CreateNote(note.Title, note.Content, note.UserID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid Inputs"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "Note Created Successfully!", "note": note})

}

func getNote(context *gin.Context) {

	User_ID, ok := context.Get("ID")
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not a User"})
		return
	}

	user_Id, ok := User_ID.(uint)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not a User"})
		return
	}

	notes, err := services.GetNote(user_Id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid user"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Notes", "note": notes})
}
