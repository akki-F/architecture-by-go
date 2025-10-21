package application

import "go-architecture/hexagonal-architecture/domain"

// UserService はサービス層のインターフェース
type UserService interface {
	GetUser(id int) (*domain.User, error)
}
