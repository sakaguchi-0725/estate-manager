package model

import "github.com/google/uuid"

type Admin struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
	Email      string
}
