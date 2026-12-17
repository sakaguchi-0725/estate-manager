package model_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func nearestStations(n int) []model.NearestStation {
	stations := make([]model.NearestStation, n)
	for i := range stations {
		stations[i] = model.NearestStation{StationID: int64(i + 1), WalkMinutes: 5}
	}
	return stations
}

func propertyImages(n int) []model.PropertyImage {
	imgs := make([]model.PropertyImage, n)
	for i := range imgs {
		imgs[i] = model.PropertyImage{StorageKey: uuid.NewString(), DisplayOrder: i + 1}
	}
	return imgs
}

func TestProperty_Validate(t *testing.T) {
	const (
		name    = "十三グリーンハイツ 201"
		address = "大阪市淀川区十三東1-1-1"
	)

	tests := []struct {
		name         string
		propertyName string
		address      string
		rent         int
		layout       model.Layout
		stations     []model.NearestStation
		images       []model.PropertyImage
		wantErr      bool
	}{
		{
			name:         "正常系: 最寄り駅1件・画像なしで通る",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(1),
		},
		{
			name:         "正常系: 最寄り駅3件・画像10枚で通る",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(model.MaxNearestStations), images: propertyImages(model.MaxPropertyImages),
		},
		{
			name:         "異常系: 物件名が空のときエラーになる",
			propertyName: "", address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(1), wantErr: true,
		},
		{
			name:         "異常系: 住所が空のときエラーになる",
			propertyName: name, address: "", rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(1), wantErr: true,
		},
		{
			name:         "異常系: 金額が負のときエラーになる",
			propertyName: name, address: address, rent: -1, layout: model.Layout1LDK,
			stations: nearestStations(1), wantErr: true,
		},
		{
			name:         "異常系: 間取りが定義外のときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: "4LDK",
			stations: nearestStations(1), wantErr: true,
		},
		{
			name:         "異常系: 最寄り駅がないときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nil, wantErr: true,
		},
		{
			name:         "異常系: 最寄り駅が4件のときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(model.MaxNearestStations + 1), wantErr: true,
		},
		{
			name:         "異常系: 同じ最寄り駅が重複するときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: []model.NearestStation{{StationID: 1, WalkMinutes: 5}, {StationID: 1, WalkMinutes: 10}},
			wantErr:  true,
		},
		{
			name:         "異常系: 徒歩分数が0のときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: []model.NearestStation{{StationID: 1, WalkMinutes: 0}}, wantErr: true,
		},
		{
			name:         "異常系: 画像が11枚のときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(1), images: propertyImages(model.MaxPropertyImages + 1), wantErr: true,
		},
		{
			name:         "異常系: 画像の表示順が重複するときエラーになる",
			propertyName: name, address: address, rent: 80000, layout: model.Layout1LDK,
			stations: nearestStations(1),
			images: []model.PropertyImage{
				{StorageKey: "properties/1/a.jpg", DisplayOrder: 1},
				{StorageKey: "properties/1/b.jpg", DisplayOrder: 1},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := model.Property{
				StoreID:         uuid.New(),
				Name:            tt.propertyName,
				Address:         tt.address,
				Rent:            tt.rent,
				ManagementFee:   5000,
				Deposit:         80000,
				KeyMoney:        80000,
				Layout:          tt.layout,
				NearestStations: tt.stations,
				Images:          tt.images,
			}

			err := p.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, apperr.KindInvalid))
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestProperty_CheckStore(t *testing.T) {
	storeID := uuid.New()
	p := model.Property{StoreID: storeID}

	tests := []struct {
		name     string
		storeID  uuid.UUID
		wantKind *apperr.Kind
	}{
		{name: "正常系: 自店舗の物件のとき通る", storeID: storeID},
		{name: "異常系: 他店舗の物件のとき見つからない", storeID: uuid.New(), wantKind: new(apperr.KindNotFound)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.CheckStore(tt.storeID)

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestProperty_Publish(t *testing.T) {
	tests := []struct {
		name      string
		published bool
		wantKind  *apperr.Kind
	}{
		{name: "正常系: 非公開の物件を公開できる", published: false},
		{name: "異常系: 公開中の物件のとき拒否される", published: true, wantKind: new(apperr.KindConflict)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := model.Property{Published: tt.published}

			err := p.Publish()

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
			} else {
				require.NoError(t, err)
			}
			assert.True(t, p.Published)
		})
	}
}

func TestProperty_Unpublish(t *testing.T) {
	tests := []struct {
		name      string
		published bool
		wantKind  *apperr.Kind
	}{
		{name: "正常系: 公開中の物件を非公開にできる", published: true},
		{name: "異常系: 非公開の物件のとき拒否される", published: false, wantKind: new(apperr.KindConflict)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := model.Property{Published: tt.published}

			err := p.Unpublish()

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
			} else {
				require.NoError(t, err)
			}
			assert.False(t, p.Published)
		})
	}
}

func TestProperty_ReplaceImages(t *testing.T) {
	a := model.PropertyImage{ID: uuid.New(), StorageKey: "a.jpg", DisplayOrder: 1}
	b := model.PropertyImage{ID: uuid.New(), StorageKey: "b.jpg", DisplayOrder: 2}
	c := model.PropertyImage{ID: uuid.New(), StorageKey: "c.jpg", DisplayOrder: 3}
	added := model.PropertyImage{ID: uuid.New(), StorageKey: "d.jpg"}
	p := model.Property{Images: []model.PropertyImage{a, b, c}}

	removed := p.ReplaceImages([]model.PropertyImage{c, added, a})

	assert.Equal(t, []model.PropertyImage{b}, removed)
	orders := make([]int, len(p.Images))
	keys := make([]string, len(p.Images))
	for i, img := range p.Images {
		orders[i] = img.DisplayOrder
		keys[i] = img.StorageKey
	}
	assert.Equal(t, []int{1, 2, 3}, orders)
	assert.Equal(t, []string{"c.jpg", "d.jpg", "a.jpg"}, keys)
}

func TestProperty_CheckPublished(t *testing.T) {
	require.NoError(t, (&model.Property{Published: true}).CheckPublished())

	err := (&model.Property{Published: false}).CheckPublished()
	require.Error(t, err)
	assert.True(t, apperr.IsKind(err, apperr.KindConflict))
}

func TestProperty_ClosestStation(t *testing.T) {
	p := model.Property{NearestStations: []model.NearestStation{
		{StationID: 1, WalkMinutes: 12},
		{StationID: 2, WalkMinutes: 5},
		{StationID: 3, WalkMinutes: 5},
	}}

	assert.Equal(t, model.NearestStation{StationID: 2, WalkMinutes: 5}, p.ClosestStation())
}

func TestProperty_CoverImage(t *testing.T) {
	tests := []struct {
		name   string
		images []model.PropertyImage
		want   string
		wantOK bool
	}{
		{
			name:   "正常系: 表示順が1の画像が返る",
			images: []model.PropertyImage{{StorageKey: "b.jpg", DisplayOrder: 2}, {StorageKey: "a.jpg", DisplayOrder: 1}},
			want:   "a.jpg", wantOK: true,
		},
		{name: "正常系: 画像がないとき false が返る"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := (&model.Property{Images: tt.images}).CoverImage()

			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got.StorageKey)
		})
	}
}
