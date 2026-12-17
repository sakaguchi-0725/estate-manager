package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type Inquiry struct {
	ID         uuid.UUID  `db:"id"`
	PropertyID uuid.UUID  `db:"property_id"`
	UserID     *uuid.UUID `db:"user_id"`
	LastName   string     `db:"last_name"`
	FirstName  string     `db:"first_name"`
	Email      string     `db:"email"`
	Phone      *string    `db:"phone"`
	Body       string     `db:"body"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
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
