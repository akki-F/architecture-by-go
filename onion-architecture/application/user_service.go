package application

import (
	"go-architecture/onion-architecture/domain"
	"go-architecture/onion-architecture/domain/entities"
)

// UserApplicationService はユーザーアプリケーションサービス
type UserApplicationService struct {
	userRepository domain.UserRepository
}

// NewUserApplicationService はUserApplicationServiceを生成する
func NewUserApplicationService(userRepository domain.UserRepository) *UserApplicationService {
	return &UserApplicationService{
		userRepository: userRepository,
	}
}

// GetUser はユーザーを取得する
func (s *UserApplicationService) GetUser(id int) (*entities.User, error) {
	if id <= 0 {
		return nil, entities.ErrInvalidUserID
	}

	user, err := s.userRepository.FindByID(id)
	if err != nil {

		return nil, err
	}

	return user, nil
}
