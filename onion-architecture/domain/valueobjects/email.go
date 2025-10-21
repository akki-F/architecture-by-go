package valueobjects

import (
	"errors"
	"regexp"
)

// Email はメールアドレスを表すバリューオブジェクト
// バリューオブジェクトの特徴：
// - 不変（Immutable）
// - 等価性で比較（値で比較）
// - バリデーションロジックを内包
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// NewEmail はEmailバリューオブジェクトを生成する
func NewEmail(email string) (*Email, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	if !emailRegex.MatchString(email) {
		return nil, errors.New("invalid email format")
	}

	return &Email{value: email}, nil
}

// Value はメールアドレスの値を返す
func (e *Email) Value() string {
	return e.value
}

// Equals は2つのEmailが等しいかを判定する
func (e *Email) Equals(other *Email) bool {
	if other == nil {
		return false
	}
	return e.value == other.value
}

// String はメールアドレスを文字列として返す
func (e *Email) String() string {
	return e.value
}
