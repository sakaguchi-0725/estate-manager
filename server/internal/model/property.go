package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

const (
	MaxNearestStations = 3
	MaxPropertyImages  = 10
)

type Layout string

const (
	Layout1R         Layout = "1R"
	Layout1K         Layout = "1K"
	Layout1DK        Layout = "1DK"
	Layout1LDK       Layout = "1LDK"
	Layout2K         Layout = "2K"
	Layout2DK        Layout = "2DK"
	Layout2LDK       Layout = "2LDK"
	Layout3LDKOrMore Layout = "3LDK+"
)

func (l Layout) Valid() bool {
	switch l {
	case Layout1R, Layout1K, Layout1DK, Layout1LDK, Layout2K, Layout2DK, Layout2LDK, Layout3LDKOrMore:
		return true
	default:
		return false
	}
}

type Property struct {
	ID              uuid.UUID
	StoreID         uuid.UUID
	Name            string
	Address         string
	Rent            int
	ManagementFee   int
	Deposit         int
	KeyMoney        int
	Layout          Layout
	Published       bool
	NearestStations []NearestStation
	Images          []PropertyImage
	CreatedAt       time.Time
}

type NearestStation struct {
	StationID   int64
	WalkMinutes int
}

type PropertyImage struct {
	ID           uuid.UUID
	StorageKey   string
	DisplayOrder int
}

func (p *Property) Validate() error {
	if p.Name == "" {
		return apperr.Invalid("物件名を入力してください")
	}
	if p.Address == "" {
		return apperr.Invalid("住所を入力してください")
	}
	if p.Rent < 0 || p.ManagementFee < 0 || p.Deposit < 0 || p.KeyMoney < 0 {
		return apperr.Invalid("金額は0以上で入力してください")
	}
	if !p.Layout.Valid() {
		return apperr.Invalid("間取りが正しくありません")
	}
	if err := p.validateNearestStations(); err != nil {
		return err
	}
	return p.validateImages()
}

func (p *Property) validateNearestStations() error {
	if len(p.NearestStations) == 0 {
		return apperr.Invalid("最寄り駅を1つ以上指定してください")
	}
	if len(p.NearestStations) > MaxNearestStations {
		return apperr.Invalid("最寄り駅は%d件までです", MaxNearestStations)
	}
	seen := make(map[int64]struct{}, len(p.NearestStations))
	for _, s := range p.NearestStations {
		if s.WalkMinutes <= 0 {
			return apperr.Invalid("徒歩分数は1以上で入力してください")
		}
		if _, ok := seen[s.StationID]; ok {
			return apperr.Invalid("同じ最寄り駅が複数指定されています")
		}
		seen[s.StationID] = struct{}{}
	}
	return nil
}

func (p *Property) validateImages() error {
	if len(p.Images) > MaxPropertyImages {
		return apperr.Invalid("画像は%d枚までです", MaxPropertyImages)
	}
	seen := make(map[int]struct{}, len(p.Images))
	for _, img := range p.Images {
		if img.StorageKey == "" {
			return apperr.Invalid("画像が正しくありません")
		}
		if _, ok := seen[img.DisplayOrder]; ok {
			return apperr.Invalid("画像の表示順が重複しています")
		}
		seen[img.DisplayOrder] = struct{}{}
	}
	return nil
}
