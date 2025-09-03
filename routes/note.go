package routes

import (
	"net/http"
	"strconv"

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

func deleteNote(context *gin.Context) {

	noteID, err := strconv.ParseUint(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid note ID"})
		return
	}

	userCtx, ok := context.Get("ID")
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not a User"})
		return
	}

	userID, ok := userCtx.(uint)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid user ID type"})
		return
	}

	note, err := services.GetNoteById(uint(noteID))
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Note not found"})
		return
	}

	if note.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "Not yours to delete"})
		return
	}

	err = services.DeleteNote(uint(noteID))
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete note"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Note deleted successfully"})
}

func updateNote(context *gin.Context) {
	// Parse note ID from URL
	noteID, err := strconv.ParseUint(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid note ID"})
		return
	}

	// Get logged-in user ID from context
	userCtx, ok := context.Get("ID")
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		return
	}

	userID, ok := userCtx.(uint)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid user ID type"})
		return
	}

	// Fetch the note by ID
	note, err := services.GetNoteById(uint(noteID))
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "Note not found"})
		return
	}

	// Check ownership
	if note.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "You are not allowed to update this note"})
		return
	}

	// Bind request JSON
	var updateNote models.Note
	err = context.ShouldBindJSON(&updateNote)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input data"})
		return
	}

	// Update note
	err = services.UpdateNote(uint(noteID), updateNote.Title, updateNote.Content)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update note"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Note updated successfully"})
}
