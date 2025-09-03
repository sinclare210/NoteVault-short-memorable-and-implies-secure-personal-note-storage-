package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/utils"
)

func Authenticated(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")

	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "No token parsed"})
		return
	}

	Email, ID, err := utils.VerifyToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not Authorized"})
		return
	}

	context.Set("ID", ID)
	context.Set("Email", Email)
	context.Next()
}
