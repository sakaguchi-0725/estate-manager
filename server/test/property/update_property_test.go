package property_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type updateProperty struct {
	storeID    uuid.UUID
	juso       int64
	kanzaki    int64
	propertyID uuid.UUID
	images     []imageRow
	invalid    []uuid.UUID
	removed    imageRow
	res        *apitest.Response
	responses  []*apitest.Response
}

func initializeUpdateProperty(sc *godog.ScenarioContext) {
	s := &updateProperty{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.storeID = insertStore(t)
		s.juso = insertStation(t, "十三")
		s.kanzaki = insertStation(t, "神崎川")
		s.invalid, s.responses = nil, nil
		loginStaff(t, s.storeID)
		return ctx, nil
	})

	sc.Given(`^自店舗の公開中の物件がある$`, s.publishedProperty)
	sc.Given(`^画像が3枚ある自店舗の物件がある$`, func(ctx context.Context) { s.propertyWithImages(ctx, 3) })
	sc.Given(`^10MB を超える画像、または JPEG・PNG 以外のファイルをアップロードした$`, s.uploadInvalidImages)
	sc.Given(`^画像が上限枚数ある自店舗の物件がある$`, func(ctx context.Context) { s.propertyWithImages(ctx, 10) })
	sc.Given(`^他店舗の物件がある$`, s.otherStoreProperty)

	sc.When(`^賃料と最寄り駅を変更して保存する$`, s.changeRentAndStations)
	sc.When(`^3枚目の画像を先頭に移して保存する$`, s.moveThirdToFirst)
	sc.When(`^1枚を削除して保存する$`, s.removeOne)
	sc.When(`^その画像を指定して保存する$`, s.saveWithInvalidImages)
	sc.When(`^さらに画像を追加して保存する$`, s.addOneMore)
	sc.When(`^その物件を指定して編集しようとする$`, s.changeRent)

	sc.Then(`^変更した内容で更新される$`, s.updated)
	sc.Then(`^公開状態は公開のまま変わらない$`, s.stillPublished)
	sc.Then(`^移した画像の表示順が1になる$`, s.movedToFirst)
	sc.Then(`^物件の画像が2枚になる$`, s.twoImages)
	sc.Then(`^削除した画像は画像ストレージからも消える$`, s.removedFromStorage)
	sc.Then(`^画像の形式またはサイズが条件を満たさない旨が返る$`, s.invalidImages)
	sc.Then(`^画像の枚数が上限を超えている旨が返る$`, s.tooManyImages)
	sc.Then(`^物件は変更前のままとなる$`, s.imagesUnchanged)
	sc.Then(`^物件が見つからない旨が返る$`, s.notFound)
	sc.Then(`^物件は変わらない$`, s.rentUnchanged)
}

func (s *updateProperty) insert(ctx context.Context, storeID uuid.UUID, published bool, images int) {
	t := godog.T(ctx)
	keys := make([]string, images)
	for i := range keys {
		keys[i] = fmt.Sprintf("properties/%s/%d.jpg", uuid.NewString(), i)
		storage.Put(keys[i], encodeJPEG(t, 10, 10))
	}
	s.propertyID = insertProperty(t, &propertyFixture{
		storeID: storeID, name: "メゾン十三", rent: 80000, layout: "1LDK", published: published,
		stations: []nearestStation{{s.juso, 5}}, imageKeys: keys, createdAt: baseTime,
	})
	s.images = selectImages(t, s.propertyID)
}

func (s *updateProperty) publishedProperty(ctx context.Context) {
	s.insert(ctx, s.storeID, true, 0)
}

func (s *updateProperty) propertyWithImages(ctx context.Context, n int) {
	s.insert(ctx, s.storeID, false, n)
}

func (s *updateProperty) uploadInvalidImages(ctx context.Context) {
	t := godog.T(ctx)
	s.insert(ctx, s.storeID, false, 1)
	s.invalid = []uuid.UUID{upload(t, oversizedImage(t)), upload(t, encodeGIF(t))}
}

func (s *updateProperty) otherStoreProperty(ctx context.Context) {
	s.insert(ctx, insertStore(godog.T(ctx)), true, 0)
}

func (s *updateProperty) patch(ctx context.Context, req apihttp.UpdatePropertyRequest) {
	s.res = client.Patch(godog.T(ctx), "/agency/properties/"+s.propertyID.String(), req)
}

func (s *updateProperty) patchImages(ctx context.Context, ids []uuid.UUID) {
	s.patch(ctx, apihttp.UpdatePropertyRequest{ImageIds: &ids})
}

func (s *updateProperty) changeRentAndStations(ctx context.Context) {
	rent := 90000
	stations := apihttp.NearestStationsInput{{StationId: s.kanzaki, WalkMinutes: 7}}
	s.patch(ctx, apihttp.UpdatePropertyRequest{Rent: &rent, NearestStations: &stations})
}

func (s *updateProperty) changeRent(ctx context.Context) {
	rent := 90000
	s.patch(ctx, apihttp.UpdatePropertyRequest{Rent: &rent})
}

func (s *updateProperty) moveThirdToFirst(ctx context.Context) {
	ids := imageIDs(s.images)
	s.patchImages(ctx, []uuid.UUID{ids[2], ids[0], ids[1]})
}

func (s *updateProperty) removeOne(ctx context.Context) {
	ids := imageIDs(s.images)
	s.removed = s.images[1]
	s.patchImages(ctx, []uuid.UUID{ids[0], ids[2]})
}

func (s *updateProperty) saveWithInvalidImages(ctx context.Context) {
	for _, id := range s.invalid {
		s.patchImages(ctx, append(imageIDs(s.images), id))
		s.responses = append(s.responses, s.res)
	}
}

func (s *updateProperty) addOneMore(ctx context.Context) {
	t := godog.T(ctx)
	s.patchImages(ctx, append(imageIDs(s.images), upload(t, encodeJPEG(t, 10, 10))))
}

func (s *updateProperty) updated(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusOK)
	assert.Equal(t, 90000, body.Rent)
	assert.Equal(t, []apihttp.NearestStation{{StationId: s.kanzaki, StationName: "神崎川", WalkMinutes: 7}}, body.NearestStations)
	assert.Equal(t, 90000, selectProperty(t, s.propertyID).Rent)
	assert.Equal(t, []stationRow{{s.kanzaki, 7}}, selectStations(t, s.propertyID))
}

func (s *updateProperty) stillPublished(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusOK)
	assert.Equal(t, apihttp.PUBLISHED, body.Status)
	assert.True(t, selectProperty(t, s.propertyID).Published)
}

func (s *updateProperty) movedToFirst(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusOK)
	require.Len(t, body.Images, 3)
	assert.Equal(t, s.images[2].ID, body.Images[0].Id)
	rows := selectImages(t, s.propertyID)
	assert.Equal(t, []uuid.UUID{s.images[2].ID, s.images[0].ID, s.images[1].ID}, imageIDs(rows))
	assert.Equal(t, 1, rows[0].DisplayOrder)
}

func (s *updateProperty) twoImages(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusOK)
	assert.Len(t, body.Images, 2)
	assert.Equal(t, []uuid.UUID{s.images[0].ID, s.images[2].ID}, imageIDs(selectImages(t, s.propertyID)))
}

func (s *updateProperty) removedFromStorage(ctx context.Context) {
	t := godog.T(ctx)
	_, ok := storage.Object(s.removed.StorageKey)
	assert.False(t, ok)
	for _, r := range []imageRow{s.images[0], s.images[2]} {
		_, ok := storage.Object(r.StorageKey)
		assert.True(t, ok)
	}
}

func (s *updateProperty) invalidImages(ctx context.Context) {
	t := godog.T(ctx)
	require.Len(t, s.responses, 2)
	for _, res := range s.responses {
		assertError(res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
	}
	s.imagesUnchanged(ctx)
}

func (s *updateProperty) tooManyImages() {
	assertError(s.res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
}

func (s *updateProperty) imagesUnchanged(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, s.images, selectImages(t, s.propertyID))
	keys := make([]string, len(s.images))
	for i, r := range s.images {
		keys[i] = r.StorageKey
	}
	assert.ElementsMatch(t, keys, storage.Keys("properties/"))
}

func (s *updateProperty) notFound() {
	assertError(s.res, http.StatusNotFound, apperr.ErrCodeNotFound)
}

func (s *updateProperty) rentUnchanged(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, 80000, selectProperty(t, s.propertyID).Rent)
}
