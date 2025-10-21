package infrastructure

import (
	"errors"
	"go-architecture/hexagonal-architecture/domain"
)

// UserDb は application.UserRepository インターフェースを実装（依存関係の逆転）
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
