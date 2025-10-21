package entities

import "errors"

// ドメイン層で定義されるエラー
// ドメインロジックに関連するビジネスルールの違反を表現

var (
	// ErrInvalidUserID は無効なユーザーIDのエラー
	ErrInvalidUserID = errors.New("invalid user id")

	// ErrInvalidUserName は無効なユーザー名のエラー
	ErrInvalidUserName = errors.New("invalid user name")

	// ErrInvalidEmail は無効なメールアドレスのエラー
	ErrInvalidEmail = errors.New("invalid email")

	// ErrUserNotFound はユーザーが見つからないエラー
	ErrUserNotFound = errors.New("user not found")
)
