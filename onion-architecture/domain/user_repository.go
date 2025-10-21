package domain

import (
	"go-architecture/onion-architecture/domain/entities"
)

// UserRepository はユーザーリポジトリのインターフェース（ポート）
// ドメイン層でインターフェースを定義し、インフラストラクチャ層で実装する
// これにより依存関係の逆転を実現する
type UserRepository interface {
	// FindByID はIDでユーザーを取得する
	FindByID(id int) (*entities.User, error)
}
