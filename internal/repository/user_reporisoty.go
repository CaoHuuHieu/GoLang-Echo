package repository

import (
	"errors"

	model "github.com/caohuuhieu/rsf-project/internal/model"
)

// Simulated database
var users = map[string]model.User{
	"1": {ID: "1", Name: "John Doe", Email: "john@example.com"},
	"2": {ID: "2", Name: "Jane Smith", Email: "jane@example.com"},
}

// Custom error for not found
var ErrNotFound = errors.New("not found")

// FindUserByID simulates fetching a user from database
func FindUserByID(id string) (model.User, error) {
	user, exists := users[id]
	if !exists {
		return model.User{}, ErrNotFound
	}
	return user, nil
}
