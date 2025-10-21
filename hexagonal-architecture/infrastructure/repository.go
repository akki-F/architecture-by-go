package infrastructure

import "go-architecture/hexagonal-architecture/domain"

// アンチパターン。依存関係を逆転できていないパッケージ構成
type UserRepository interface {
	FindByID(id int) (*domain.User, error)
}
