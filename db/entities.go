package db

// Greeting represents the structure of a greeting in the database.
type Greeting struct {
	Message string `bson:"message"`
}

// User represents the structure of a user in the database.
type User struct {
	ID                string `bson:"_id,omitempty" json:"id,omitempty"`
	Name              string `bson:"name" json:"name"`
	Email             string `bson:"email" json:"email"`
	Password          string `bson:"password" json:"password"`
	VerificationToken string `bson:"verification_token,omitempty" json:"verification_token,omitempty"`
	Verified          bool   `bson:"verified" json:"verified"`
}

// SignInRequest represents the request body for the sign-in endpoint.
type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
