package entities

import (
	"go-architecture/onion-architecture/domain/valueobjects"
)

// User はユーザーエンティティ
// エンティティの特徴：
// - 一意な識別子（ID）を持つ
// - 同一性で比較（IDで比較）
// - ライフサイクルを持つ
// - ドメインロジックを持つ
type User struct {
	id    int
	name  string
	email *valueobjects.Email
}

// NewUser はUserエンティティを生成する（ファクトリメソッド）
func NewUser(id int, name string, email *valueobjects.Email) (*User, error) {
	if id <= 0 {
		return nil, ErrInvalidUserID
	}

	if name == "" {
		return nil, ErrInvalidUserName
	}

	if email == nil {
		return nil, ErrInvalidEmail
	}

	return &User{
		id:    id,
		name:  name,
		email: email,
	}, nil
}

// ID はユーザーIDを返す
func (u *User) ID() int {
	return u.id
}

// Name はユーザー名を返す
func (u *User) Name() string {
	return u.name
}

// Email はメールアドレスを返す
func (u *User) Email() *valueobjects.Email {
	return u.email
}

// ChangeName はユーザー名を変更する（ドメインロジック）
func (u *User) ChangeName(newName string) error {
	if newName == "" {
		return ErrInvalidUserName
	}
	u.name = newName
	return nil
}

// ChangeEmail はメールアドレスを変更する（ドメインロジック）
func (u *User) ChangeEmail(newEmail *valueobjects.Email) error {
	if newEmail == nil {
		return ErrInvalidEmail
	}
	u.email = newEmail
	return nil
}

// Equals は2つのUserが同じかを判定する（IDで比較）
func (u *User) Equals(other *User) bool {
	if other == nil {
		return false
	}
	return u.id == other.id
}
