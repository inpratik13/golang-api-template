package services

import "cuset/db"

// HelloService is a service for greeting.
type HelloService interface {
	GetHelloMessage() string
}

type helloService struct {
	DB db.Database
}

// NewHelloService creates a new instance of HelloService.
func NewHelloService(db db.Database) HelloService {
	return &helloService{DB: db}
}

// GetHelloMessage returns the hello world message.
func (s *helloService) GetHelloMessage() string {
	return s.DB.GetGreetingMessage()
}
