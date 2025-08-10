package db

import "fmt"

// Database defines the interface for database operations.
type Database interface {
	GetGreetingMessage() string
	CreateUser(user *User) error
	GetUserByEmail(email string) (*User, error)
	UpdateUser(user *User) error
}

// GetDatabase returns a database implementation based on the provided client name.
func GetDatabase(dbClient string) (Database, error) {
	switch dbClient {
	case "MongoDB":
		return NewMongoDatabase(), nil
	case "Mock":
		return NewMockDatabase(), nil
	default:
		return nil, fmt.Errorf("unknown database client: %s", dbClient)
	}
}
