package infrastructure

import (
	"go-architecture/onion-architecture/domain"
	"go-architecture/onion-architecture/domain/entities"
	"go-architecture/onion-architecture/domain/valueobjects"
)

type UserApi struct{}

var _ domain.UserRepository = (*UserApi)(nil)

func NewUserApi() *UserApi {
	return &UserApi{}
}

func (r *UserApi) FindByID(id int) (*entities.User, error) {
	if id == 1 {
		email, _ := valueobjects.NewEmail("john@example.com")
		user, _ := entities.NewUser(1, "John Doe", email)
		return user, nil
	}

	return nil, entities.ErrUserNotFound
}
