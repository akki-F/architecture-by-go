package application

import (
	"errors"
	"go-architecture/layered-architecture/domain"
	"go-architecture/layered-architecture/infrastructure"
)

type UserService struct {
	userRepository *infrastructure.UserDb
}

func NewUserService(userRepository *infrastructure.UserDb) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) GetUser(id int) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}

	user, err := s.userRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
