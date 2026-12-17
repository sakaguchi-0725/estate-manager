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
)

type togglePropertyVisibility struct {
	storeID    uuid.UUID
	station    int64
	propertyID uuid.UUID
	published  bool
	res        *apitest.Response
}

func initializeTogglePropertyVisibility(sc *godog.ScenarioContext) {
	s := &togglePropertyVisibility{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.storeID = insertStore(t)
		s.station = insertStation(t, "十三")
		loginStaff(t, s.storeID)
		return ctx, nil
	})

	sc.Given(`^自店舗の公開中の物件がある$`, func(ctx context.Context) { s.insert(ctx, s.storeID, true) })
	sc.Given(`^自店舗の非公開の物件がある$`, func(ctx context.Context) { s.insert(ctx, s.storeID, false) })
	sc.Given(`^他店舗の物件がある$`, func(ctx context.Context) { s.insert(ctx, insertStore(godog.T(ctx)), false) })

	sc.When(`^その物件を非公開にする$`, func(ctx context.Context) { s.post(ctx, "unpublish") })
	sc.When(`^その物件を公開する$`, func(ctx context.Context) { s.post(ctx, "publish") })
	sc.When(`^その物件を指定して公開状態を切り替えようとする$`, func(ctx context.Context) { s.post(ctx, "publish") })

	sc.Then(`^物件の公開状態が非公開になる$`, func(ctx context.Context) { s.statusIs(ctx, apihttp.UNPUBLISHED, false) })
	sc.Then(`^物件の公開状態が公開になる$`, func(ctx context.Context) { s.statusIs(ctx, apihttp.PUBLISHED, true) })
	sc.Then(`^物件が見つからない旨が返る$`, s.notFound)
	sc.Then(`^公開状態は変わらない$`, s.unchanged)
}

func (s *togglePropertyVisibility) insert(ctx context.Context, storeID uuid.UUID, published bool) {
	s.published = published
	s.propertyID = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: storeID, name: "メゾン十三", rent: 80000, layout: "1LDK", published: published,
		stations: []nearestStation{{s.station, 5}}, createdAt: baseTime,
	})
}

func (s *togglePropertyVisibility) post(ctx context.Context, action string) {
	s.res = client.Post(godog.T(ctx), "/agency/properties/"+s.propertyID.String()+"/"+action, nil)
}

func (s *togglePropertyVisibility) statusIs(ctx context.Context, want apihttp.PropertyStatus, published bool) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusOK)
	assert.Equal(t, want, body.Status)
	assert.Equal(t, published, selectProperty(t, s.propertyID).Published)
}

func (s *togglePropertyVisibility) notFound() {
	assertError(s.res, http.StatusNotFound, apperr.ErrCodeNotFound)
}

func (s *togglePropertyVisibility) unchanged(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, s.published, selectProperty(t, s.propertyID).Published)
}
