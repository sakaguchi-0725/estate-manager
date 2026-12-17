package model

import (
	"time"

	"github.com/google/uuid"
)

type Favorite struct {
	UserID     uuid.UUID `db:"user_id"`
	PropertyID uuid.UUID `db:"property_id"`
	CreatedAt  time.Time `db:"created_at"`
}

func NewFavorite(userID uuid.UUID, p *Property) (Favorite, error) {
	if err := p.CheckPublished(); err != nil {
		return Favorite{}, err
	}
	return Favorite{UserID: userID, PropertyID: p.ID}, nil
}
