package db

// MockDatabase is a mock implementation of the Database interface.
type MockDatabase struct {
	CreateUserFunc     func(user *User) error
	GetUserByEmailFunc func(email string) (*User, error)
	UpdateUserFunc     func(user *User) error
}

// GetGreetingMessage returns a mock greeting message.
func (m *MockDatabase) GetGreetingMessage() string {
	return "Hello from the mock database!"
}

func (m *MockDatabase) CreateUser(user *User) error {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(user)
	}
	return nil
}

func (m *MockDatabase) GetUserByEmail(email string) (*User, error) {
	if m.GetUserByEmailFunc != nil {
		return m.GetUserByEmailFunc(email)
	}
	return nil, nil
}

func (m *MockDatabase) UpdateUser(user *User) error {
	if m.UpdateUserFunc != nil {
		return m.UpdateUserFunc(user)
	}
	return nil
}

// NewMockDatabase returns a thread-safe singleton instance of the mock database.
func NewMockDatabase() Database {
	return &MockDatabase{}
}
