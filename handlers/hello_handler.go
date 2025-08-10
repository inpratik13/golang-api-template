package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"cuset/services"
)

// HelloHandler is a handler for the hello endpoint.
type HelloHandler struct {
	Service services.HelloService
}

// NewHelloHandler creates a new instance of HelloHandler.
func NewHelloHandler(service services.HelloService) *HelloHandler {
	return &HelloHandler{
		Service: service,
	}
}

// ServeHTTP handles the HTTP request for the hello endpoint.
func (h *HelloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	message := h.Service.GetHelloMessage()
	response := map[string]string{"message": message}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}
