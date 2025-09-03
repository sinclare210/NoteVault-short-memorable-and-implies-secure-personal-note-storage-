package main

import (
	"github.com/gin-gonic/gin"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/db"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/routes"
)

func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8080")
}
