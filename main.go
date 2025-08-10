package main

import (
	"log"
	"net/http"

	"cuset/config"
	"cuset/db"
	"cuset/handlers"
	"cuset/services"
)

func main() {
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create a new database instance using the factory
	database, err := db.GetDatabase(config.AppConfig.DBClient)
	if err != nil {
		log.Fatalf("Failed to get database client: %v", err)
	}

	// Create a new hello service
	helloService := services.NewHelloService(database)

	// Create a new hello handler
	helloHandler := handlers.NewHelloHandler(helloService)

	// Create a new email service
	emailService := services.NewEmailService(config.AppConfig.SMTP)

	// Create a new user service
	userService := services.NewUserService(database, emailService)

	// Create a new user handler
	userHandler := handlers.NewUserHandler(userService)

	// Create a new sign-in handler
	signInHandler := handlers.NewSignInHandler(userService)

	// Create a new verification handler
	verificationHandler := handlers.NewVerificationHandler(userService)

	http.Handle(config.AppConfig.APIBasePath+"/hello", helloHandler)
	http.Handle(config.AppConfig.APIBasePath+"/hello-secure", handlers.Authenticated(helloHandler))

	http.Handle(config.AppConfig.APIBasePath+"/signup", userHandler)
	http.Handle(config.AppConfig.APIBasePath+"/signin", signInHandler)
	http.Handle(config.AppConfig.APIBasePath+"/verify", verificationHandler)

	log.Printf("Server starting on port %s", config.AppConfig.Port)
	if err := http.ListenAndServe(config.AppConfig.Port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
