package model

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type User struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Phone      string
	Favorites  []Favorite
}

type Favorite struct {
	PropertyID uuid.UUID
	CreatedAt  time.Time
}

func (u *User) ToggleFavorite(propertyID uuid.UUID, now time.Time) bool {
	i := slices.IndexFunc(u.Favorites, func(f Favorite) bool { return f.PropertyID == propertyID })
	if i >= 0 {
		u.Favorites = slices.Delete(u.Favorites, i, i+1)
		return false
	}
	u.Favorites = append(u.Favorites, Favorite{PropertyID: propertyID, CreatedAt: now})
	return true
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
