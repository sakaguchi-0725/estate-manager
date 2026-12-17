package model_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func TestNewFavorite(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name      string
		published bool
		wantKind  *apperr.Kind
	}{
		{name: "正常系: 公開中の物件をお気に入りにできる", published: true},
		{name: "異常系: 非公開の物件のとき拒否される", published: false, wantKind: new(apperr.KindConflict)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := model.Property{ID: uuid.New(), Published: tt.published}

			got, err := model.NewFavorite(userID, &p)

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, model.Favorite{UserID: userID, PropertyID: p.ID}, got)
		})
	}
}
