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
	ID              uuid.UUID        `db:"id"`
	StoreID         uuid.UUID        `db:"store_id"`
	Name            string           `db:"name"`
	Address         string           `db:"address"`
	Rent            int              `db:"rent"`
	ManagementFee   int              `db:"management_fee"`
	Deposit         int              `db:"deposit"`
	KeyMoney        int              `db:"key_money"`
	Layout          Layout           `db:"layout"`
	Published       bool             `db:"published"`
	NearestStations []NearestStation `db:"-"`
	Images          []PropertyImage  `db:"-"`
	CreatedAt       time.Time        `db:"created_at"`
	UpdatedAt       time.Time        `db:"updated_at"`
}

type PropertyFilter struct {
	IDs            []uuid.UUID
	StoreID        *uuid.UUID
	StationIDs     []int64
	MinRent        *int
	MaxRent        *int
	Layouts        []Layout
	MaxWalkMinutes *int
	PublishedOnly  bool
	Pagination     Pagination
}

type NearestStation struct {
	StationID   int64 `db:"station_id"`
	WalkMinutes int   `db:"walk_minutes"`
}

type PropertyImage struct {
	ID           uuid.UUID `db:"id"`
	StorageKey   string    `db:"storage_key"`
	DisplayOrder int       `db:"display_order"`
}

func (p *Property) CheckStore(storeID uuid.UUID) error {
	if p.StoreID != storeID {
		return apperr.NotFound("物件が見つかりません")
	}
	return nil
}

func (p *Property) CheckPublished() error {
	if !p.Published {
		return apperr.Conflict("この物件は公開されていません")
	}
	return nil
}

func (p *Property) ClosestStation() NearestStation {
	var closest NearestStation
	for i, s := range p.NearestStations {
		if i == 0 || s.WalkMinutes < closest.WalkMinutes {
			closest = s
		}
	}
	return closest
}

func (p *Property) CoverImage() (PropertyImage, bool) {
	var cover PropertyImage
	for i, img := range p.Images {
		if i == 0 || img.DisplayOrder < cover.DisplayOrder {
			cover = img
		}
	}
	return cover, len(p.Images) > 0
}

func (p *Property) Publish() error {
	if p.Published {
		return apperr.Conflict("この物件は既に公開中です")
	}
	p.Published = true
	return nil
}

func (p *Property) Unpublish() error {
	if !p.Published {
		return apperr.Conflict("この物件は既に非公開です")
	}
	p.Published = false
	return nil
}

func (p *Property) ImageByID(id uuid.UUID) (PropertyImage, bool) {
	for _, img := range p.Images {
		if img.ID == id {
			return img, true
		}
	}
	return PropertyImage{}, false
}

func (p *Property) ReplaceImages(images []PropertyImage) []PropertyImage {
	kept := make(map[uuid.UUID]struct{}, len(images))
	for i := range images {
		images[i].DisplayOrder = i + 1
		kept[images[i].ID] = struct{}{}
	}
	var removed []PropertyImage
	for _, img := range p.Images {
		if _, ok := kept[img.ID]; !ok {
			removed = append(removed, img)
		}
	}
	p.Images = images
	return removed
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
