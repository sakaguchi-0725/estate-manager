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
