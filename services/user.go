package services

import (
	"errors"
	"fmt"

	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/db"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/models"
	"github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/utils"
)

func CreateUser(name, email, password string) error {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return errors.New("failed to hass password")
	}
	user := &models.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}
	err = db.DB.Create(user).Error
	if err != nil {
		return errors.New("could not create user")
	}
	return nil
}

func LoginUser(email, password string) (string, error) {
	var user models.User

	result := db.DB.Where("Email = ?", email).First(&user)
	if result.Error != nil {
		return "", result.Error
	}

	err := utils.UnHashPasswor(user.Password, password)
	if err != nil {
		return "", errors.New("invalid details")
	}

	fmt.Printf("User ID: %v (Type: %T)\n", user.ID, user.ID)

	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		return "", errors.New("could not generate token")
	}

	return token, nil
}
