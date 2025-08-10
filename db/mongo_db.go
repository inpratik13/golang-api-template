package db

import (
	"context"
	"errors"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"cuset/config"
)

// MongoDatabase holds the connection to a MongoDB database.
type mongoDatabase struct {
	client *mongo.Client
	db     *mongo.Database
}

// NewMongoDatabase creates a new instance of MongoDatabase.
func NewMongoDatabase() Database {
	mongoInstance := &mongoDatabase{}
	mongoInstance.connect()
	return mongoInstance
}

// Connect establishes a connection to MongoDB.
func (m *mongoDatabase) connect() error {
	clientOptions := options.Client().ApplyURI(config.AppConfig.DBConnectionString)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	m.client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		return err
	}

	// Ping the primary
	if err := m.client.Ping(ctx, nil); err != nil {
		return err
	}

	m.db = m.client.Database(config.AppConfig.DBName)
	log.Println("Connected to MongoDB!")
	return nil
}

func (m *mongoDatabase) CreateUser(user *User) error {
	collection := m.db.Collection("users")
	_, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		log.Printf("Error creating user: %v", err)
	}
	return err
}

func (m *mongoDatabase) GetUserByEmail(email string) (*User, error) {
	collection := m.db.Collection("users")

	var user User
	err := collection.FindOne(context.TODO(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, errors.New("User not found")
	}
	return &user, nil
}

// GetGreetingMessage retrieves the hello world message from the database.
func (m *mongoDatabase) GetGreetingMessage() string {
	collection := m.db.Collection("greeting")

	// Check if the message exists
	var result Greeting
	err := collection.FindOne(context.TODO(), bson.M{}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// If not, insert it
			_, err := collection.InsertOne(context.TODO(), Greeting{Message: "Hello, World!"})
			if err != nil {
				log.Printf("Failed to insert greeting: %v", err)
				return "Hello, World! (from fallback)"
			}
			return "Hello, World!"
		}
		log.Printf("Failed to find greeting: %v", err)
		return "Hello, World! (from fallback)"
	}

	return result.Message
}

func (m *mongoDatabase) UpdateUser(user *User) error {
	collection := m.db.Collection("users")
	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": user}
	_, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		log.Printf("Error updating user: %v", err)
	}
	return err
}
