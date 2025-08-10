package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"cuset/db"
	"cuset/services"
)

// SignInHandler is a handler for the sign-in endpoint.
type SignInHandler struct {
	Service services.UserService
}

// NewSignInHandler creates a new instance of SignInHandler.
func NewSignInHandler(service services.UserService) *SignInHandler {
	return &SignInHandler{
		Service: service,
	}
}

// ServeHTTP handles the HTTP request for the sign-in endpoint.
func (h *SignInHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	var credentials db.SignInRequest
	err := json.NewDecoder(r.Body).Decode(&credentials)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		log.Printf("Error in login: %s", err)
		return
	}

	token, err := h.Service.SignIn(&credentials)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		log.Printf("Error in login: %s", err)
		return
	}

	response := map[string]string{"token": token}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}
