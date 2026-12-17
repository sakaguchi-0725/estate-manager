package model

import "github.com/google/uuid"

type Admin struct {
	ID         uuid.UUID `db:"id"`
	CognitoSub uuid.UUID `db:"cognito_sub"`
	Email      string    `db:"email"`
}
