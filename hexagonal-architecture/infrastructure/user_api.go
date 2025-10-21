package infrastructure

import (
	"errors"
	"go-architecture/hexagonal-architecture/domain"
)

// UserApi は application.UserRepository インターフェースを実装（依存関係の逆転）
type UserApi struct{}

func NewUserApi() *UserApi {
	return &UserApi{}
}

func (r *UserApi) FindByID(id int) (*domain.User, error) {
	if id == 1 {
		return &domain.User{
			ID:    1,
			Name:  "John Doe",
			Email: "john@example.com",
		}, nil
	}

	return nil, errors.New("user not found")
}
