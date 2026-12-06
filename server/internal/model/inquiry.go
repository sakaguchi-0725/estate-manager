package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type Inquiry struct {
	ID         uuid.UUID
	PropertyID uuid.UUID
	UserID     *uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Phone      *string
	Body       string
	CreatedAt  time.Time
}

func (q *Inquiry) Validate() error {
	if q.LastName == "" || q.FirstName == "" {
		return apperr.Invalid("氏名を入力してください")
	}
	if q.Email == "" {
		return apperr.Invalid("メールアドレスを入力してください")
	}
	if q.Body == "" {
		return apperr.Invalid("お問い合わせ内容を入力してください")
	}
	return nil
}
