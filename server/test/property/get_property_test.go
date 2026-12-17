package property_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
)

type getProperty struct {
	storeID    uuid.UUID
	juso       int64
	kanzaki    int64
	propertyID uuid.UUID
	userID     uuid.UUID
	imageKeys  []string
	res        *apitest.Response
}

func initializeGetProperty(sc *godog.ScenarioContext) {
	s := &getProperty{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.storeID = insertStore(t)
		s.juso = insertStation(t, "十三")
		s.kanzaki = insertStation(t, "神崎川")
		s.imageKeys = nil
		return ctx, nil
	})

	sc.Given(`^画像が3枚ある公開中の物件がある$`, s.publishedWithImages)
	sc.Given(`^非公開の物件がある$`, func(ctx context.Context) { s.insert(ctx, false) })
	sc.Given(`^ユーザーとしてログインしている$`, func(ctx context.Context) { s.userID = loginUser(godog.T(ctx)) })
	sc.Given(`^その物件をお気に入りに登録している$`, s.favorite)
	sc.Given(`^指定した物件が存在しない$`, func() { s.propertyID = uuid.New() })

	sc.When(`^その物件を開く$`, s.open)

	sc.Then(`^物件名・賃料・管理費・敷金・礼金・間取り・住所と、公開状態が公開であることが返る$`, s.detailPublished)
	sc.Then(`^画像が表示順に返る$`, s.imagesInOrder)
	sc.Then(`^最寄り駅が徒歩分数の短い順に返る$`, s.stationsByWalk)
	sc.Then(`^取り扱い店舗の店舗名・住所が返る$`, s.storeReturned)
	sc.Then(`^物件の詳細とともに、公開状態が非公開であることが返る$`, s.detailUnpublished)
	sc.Then(`^お気に入り済みであることが返る$`, s.favorited)
	sc.Then(`^物件が見つからない旨が返る$`, s.notFound)
}

func (s *getProperty) insert(ctx context.Context, published bool) {
	s.propertyID = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.storeID, name: "メゾン十三", rent: 80000, layout: "1LDK", published: published,
		stations:  []nearestStation{{s.kanzaki, 12}, {s.juso, 5}},
		imageKeys: s.imageKeys, createdAt: baseTime,
	})
}

func (s *getProperty) publishedWithImages(ctx context.Context) {
	s.imageKeys = []string{"properties/a/1.jpg", "properties/a/2.jpg", "properties/a/3.jpg"}
	s.insert(ctx, true)
}

func (s *getProperty) favorite(ctx context.Context) {
	s.insert(ctx, true)
	fixture.InsertFavorite(godog.T(ctx), db, s.userID, s.propertyID, baseTime)
}

func (s *getProperty) open(ctx context.Context) {
	s.res = client.Get(godog.T(ctx), "/properties/"+s.propertyID.String())
}

func (s *getProperty) body() apihttp.Property {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.Property
	s.res.DecodeJSON(&body)
	return body
}

func (s *getProperty) assertDetail(ctx context.Context, body *apihttp.Property) {
	t := godog.T(ctx)
	assert.Equal(t, s.propertyID, body.Id)
	assert.Equal(t, "メゾン十三", body.Name)
	assert.Equal(t, 80000, body.Rent)
	assert.Equal(t, 5000, body.ManagementFee)
	assert.Equal(t, 80000, body.Deposit)
	assert.Equal(t, 80000, body.KeyMoney)
	assert.Equal(t, apihttp.N1LDK, body.Layout)
	assert.Equal(t, "大阪市淀川区十三東1-1-1", body.Address)
}

func (s *getProperty) detailPublished(ctx context.Context) {
	body := s.body()
	s.assertDetail(ctx, &body)
	assert.Equal(godog.T(ctx), apihttp.PUBLISHED, body.Status)
	assert.False(godog.T(ctx), body.Favorited)
}

func (s *getProperty) imagesInOrder(ctx context.Context) {
	want := make([]string, len(s.imageKeys))
	for i, k := range s.imageKeys {
		want[i] = imageBaseURL + "/" + k
	}
	assert.Equal(godog.T(ctx), want, s.body().ImageUrls)
}

func (s *getProperty) stationsByWalk(ctx context.Context) {
	assert.Equal(godog.T(ctx), []apihttp.NearestStation{
		{StationId: s.juso, StationName: "十三", WalkMinutes: 5},
		{StationId: s.kanzaki, StationName: "神崎川", WalkMinutes: 12},
	}, s.body().NearestStations)
}

func (s *getProperty) storeReturned(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.storeID, body.StoreId)
	assert.Equal(t, "十三駅前店", body.StoreName)
	assert.Equal(t, "大阪市淀川区十三本町1-1-1", body.StoreAddress)
}

func (s *getProperty) detailUnpublished(ctx context.Context) {
	body := s.body()
	s.assertDetail(ctx, &body)
	assert.Equal(godog.T(ctx), apihttp.UNPUBLISHED, body.Status)
}

func (s *getProperty) favorited(ctx context.Context) {
	assert.True(godog.T(ctx), s.body().Favorited)
}

func (s *getProperty) notFound() {
	assertError(s.res, http.StatusNotFound, apperr.ErrCodeNotFound)
}
