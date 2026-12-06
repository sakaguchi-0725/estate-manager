package model_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func TestUser_ToggleFavorite(t *testing.T) {
	registered := uuid.New()
	now := time.Now()

	tests := []struct {
		name       string
		propertyID uuid.UUID
		wantAdded  bool
		wantLen    int
	}{
		{name: "正常系: 未登録の物件はお気に入りに追加される", propertyID: uuid.New(), wantAdded: true, wantLen: 2},
		{name: "正常系: 登録済みの物件はお気に入りから外れる", propertyID: registered, wantAdded: false, wantLen: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := model.User{Favorites: []model.Favorite{{PropertyID: registered, CreatedAt: now.Add(-time.Hour)}}}

			added := u.ToggleFavorite(tt.propertyID, now)

			assert.Equal(t, tt.wantAdded, added)
			require.Len(t, u.Favorites, tt.wantLen)
			if tt.wantAdded {
				assert.Equal(t, model.Favorite{PropertyID: tt.propertyID, CreatedAt: now}, u.Favorites[1])
			}
		})
	}
}
