package property

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) UnpublishProperty(ctx context.Context, id uuid.UUID) (AgencyPropertyOutput, error) {
	return u.changeVisibility(ctx, id, (*model.Property).Unpublish)
}
