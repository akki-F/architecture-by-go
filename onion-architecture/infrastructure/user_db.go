package infrastructure

import (
	"go-architecture/onion-architecture/domain/entities"
	"go-architecture/onion-architecture/domain/valueobjects"
)

type UserDb struct{}

func NewUserDb() *UserDb {
	return &UserDb{}
}

func (r *UserDb) FindByID(id int) (*entities.User, error) {
	if id == 1 {
		email, _ := valueobjects.NewEmail("john@example.com")
		user, _ := entities.NewUser(1, "John Doe", email)
		return user, nil
	}

	return nil, entities.ErrUserNotFound
}
