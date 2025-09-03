package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/models"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/services"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Inputs"})
		return
	}

	err = services.CreateUser(user.Name, user.Email, user.Password)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid Inputs"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "Sign up seuccessful!", "user": "welcome " + user.Name})
}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Inputs"})
		return
	}

	token, err := services.LoginUser(user.Email, user.Password)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid Inputs"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "login seuccessful!", "token": token})
}

func getNote(context *gin.Context) {

}
