package services

import (
	"crypto/rand"
	"cuset/config"
	"cuset/db"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// UserService is a service for user-related operations.
type UserService interface {
	CreateUser(user *db.User) error
	SignIn(credentials *db.SignInRequest) (string, error)
	VerifyUser(token string, email string) error
}

type userService struct {
	DB           db.Database
	EmailService EmailService
}

// NewUserService creates a new instance of UserService.
func NewUserService(database db.Database, emailService EmailService) UserService {
	return &userService{
		DB:           database,
		EmailService: emailService,
	}
}

// CreateUser creates a new user in the database.
func (s *userService) CreateUser(user *db.User) error {
	_, err := s.DB.GetUserByEmail(user.Email)
	if err != nil {
		return fmt.Errorf("user already exists: %s", user.Email)
	}

	// Hash the user's password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.Password = string(hashedPassword)

	// Generate verification token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("failed to generate verification token: %w", err)
	}
	user.VerificationToken = hex.EncodeToString(tokenBytes)
	user.Verified = false

	// Insert the user into the database
	if err := s.DB.CreateUser(user); err != nil {
		return err
	}

	// Send verification email
	verificationLink := fmt.Sprintf("%s/verify?token=%s&email=%s", config.AppConfig.Hostname, user.VerificationToken, user.Email)
	emailSubject := "Email Verification"
	emailBody := fmt.Sprintf("Please click the following link to verify your email: %s", verificationLink)

	return s.EmailService.SendEmail([]string{user.Email}, emailSubject, emailBody)
}

// SignIn handles user sign-in.
func (s *userService) SignIn(credentials *db.SignInRequest) (string, error) {
	// Find the user by email
	user, err := s.DB.GetUserByEmail(credentials.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !user.Verified {
		return "", errors.New("user not verified")
	}

	// Compare the provided password with the stored hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password))
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 72).Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and return it
	t, err := token.SignedString([]byte(config.AppConfig.JWTSecret))
	if err != nil {
		return "", err
	}

	return t, nil
}

func (s *userService) VerifyUser(token string, email string) error {
	user, err := s.DB.GetUserByEmail(email)
	if err != nil {
		return errors.New("invalid verification link")
	}

	if user.VerificationToken != token {
		return errors.New("invalid verification token")
	}

	user.Verified = true
	user.VerificationToken = "" // Clear the token

	return s.DB.UpdateUser(user)
}
