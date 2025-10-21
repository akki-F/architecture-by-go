package application

import "go-architecture/hexagonal-architecture/domain"

// サービス層が定義し、リポジトリ層が実装することで依存関係を逆転
type UserRepository interface {
	FindByID(id int) (*domain.User, error)
}
