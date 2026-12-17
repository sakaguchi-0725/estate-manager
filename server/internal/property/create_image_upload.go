package property

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const uploadURLTTL = time.Hour

type ImageUploadOutput struct {
	ID        uuid.UUID
	URL       string
	ExpiresAt time.Time
}

func (u *UseCase) CreateImageUpload(ctx context.Context) (ImageUploadOutput, error) {
	if _, err := authStaff(ctx); err != nil {
		return ImageUploadOutput{}, err
	}

	id := uuid.New()
	expiresAt := u.now().Add(uploadURLTTL)
	url, err := u.storage.CreateUploadURL(ctx, uploadKey(id), expiresAt)
	if err != nil {
		return ImageUploadOutput{}, err
	}
	return ImageUploadOutput{ID: id, URL: url, ExpiresAt: expiresAt}, nil
}
