package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/auth"
)

func RegisterRoutes(server *gin.Engine) {
	server.POST("/signup", signup)
	server.POST("/login", login)

	authenticated := server.Group("/")
	authenticated.Use(auth.Authenticated)
	authenticated.POST("/note", createNote)
	authenticated.GET("/note", getNote)
	authenticated.DELETE("/note/:id", deleteNote)
	authenticated.PUT("/note/:id", updateNote)

}
