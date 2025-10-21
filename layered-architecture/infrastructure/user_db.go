package infrastructure

import (
	"errors"
	"go-architecture/layered-architecture/domain"
)

type UserDb struct{}

func NewUserDb() *UserDb {
	return &UserDb{}
}

func (r *UserDb) FindByID(id int) (*domain.User, error) {
	if id == 1 {
		return &domain.User{
			ID:    1,
			Name:  "John Doe",
			Email: "john@example.com",
		}, nil
	}

	return nil, errors.New("user not found")
}
