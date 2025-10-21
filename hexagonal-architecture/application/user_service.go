package application

import (
	"errors"
	"go-architecture/hexagonal-architecture/domain"
	// アンチパターン
	//"go-architecture/hexagonal-architecture/infrastructure"
)

type UserServiceImpl struct {
	userRepository UserRepository
	// userRepository infrastructure.UserRepository
}

// func NewUserService(userRepository infrastructure.UserRepository) *UserServiceImpl {
func NewUserService(userRepository UserRepository) *UserServiceImpl {
	return &UserServiceImpl{
		userRepository: userRepository,
	}
}

func (s *UserServiceImpl) GetUser(id int) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}

	user, err := s.userRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
