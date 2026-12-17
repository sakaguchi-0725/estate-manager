package model

import (
	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type User struct {
	ID         uuid.UUID `db:"id"`
	CognitoSub uuid.UUID `db:"cognito_sub"`
	LastName   string    `db:"last_name"`
	FirstName  string    `db:"first_name"`
	Email      string    `db:"email"`
	Phone      string    `db:"phone"`
}

func (u *User) Validate() error {
	if u.LastName == "" || u.FirstName == "" {
		return apperr.Invalid("氏名を入力してください")
	}
	if u.Email == "" {
		return apperr.Invalid("メールアドレスを入力してください")
	}
	if u.Phone == "" {
		return apperr.Invalid("電話番号を入力してください")
	}
	return nil
}
