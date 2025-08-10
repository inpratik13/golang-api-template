package handlers

import (
	"cuset/services"
	"net/http"
)

// VerificationHandler handles the email verification endpoint.
type VerificationHandler struct {
	UserService services.UserService
}

// NewVerificationHandler creates a new instance of VerificationHandler.
func NewVerificationHandler(userService services.UserService) *VerificationHandler {
	return &VerificationHandler{
		UserService: userService,
	}
}

// ServeHTTP handles the HTTP request for email verification.
func (h *VerificationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	email := r.URL.Query().Get("email")
	if token == "" || email == "" {
		http.Error(w, "Missing verification token or email", http.StatusBadRequest)
		return
	}

	err := h.UserService.VerifyUser(token, email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Email verified successfully"))
}
