package property_test

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type getStoreProperties struct {
	storeID   uuid.UUID
	station   int64
	published uuid.UUID
	hidden    uuid.UUID
	ids       []uuid.UUID
	res       *apitest.Response
}

func initializeGetStoreProperties(sc *godog.ScenarioContext) {
	s := &getStoreProperties{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.storeID = insertStore(t)
		s.station = insertStation(t, "十三")
		s.ids = nil
		return ctx, nil
	})

	sc.Given(`^自店舗に公開中の物件と非公開の物件が1件ずつ、他店舗に物件が1件ある$`, s.mixedProperties)
	sc.Given(`^自店舗に物件が(\d+)件ある$`, s.manyProperties)
	sc.Given(`^ユーザーとしてログインしている$`, func(ctx context.Context) { _ = loginUser(godog.T(ctx)) })

	sc.When(`^物件一覧を開く$`, func(ctx context.Context) { s.list(ctx, "/agency/properties") })
	sc.When(`^(\d+)ページ目を開く$`, func(ctx context.Context, page int) {
		s.list(ctx, fmt.Sprintf("/agency/properties?page=%d", page))
	})
	sc.When(`^物件一覧を開こうとする$`, func(ctx context.Context) { s.list(ctx, "/agency/properties") })

	sc.Then(`^自店舗の2件だけが登録の新しい順に返る$`, s.ownNewestFirst)
	sc.Then(`^各物件の公開状態が返る$`, s.statusesReturned)
	sc.Then(`^(\d+)件が返る$`, s.firstPage)
	sc.Then(`^残りの(\d+)件が返る$`, s.secondPage)
	sc.Then(`^拒否される$`, s.rejected)
}

func (s *getStoreProperties) insert(ctx context.Context, storeID uuid.UUID, published bool, createdAt time.Time) uuid.UUID {
	return insertProperty(godog.T(ctx), &propertyFixture{
		storeID: storeID, name: "メゾン十三", rent: 80000, layout: "1LDK", published: published,
		stations: []nearestStation{{s.station, 5}}, createdAt: createdAt,
	})
}

func (s *getStoreProperties) mixedProperties(ctx context.Context) {
	loginStaff(godog.T(ctx), s.storeID)
	s.published = s.insert(ctx, s.storeID, true, baseTime)
	s.hidden = s.insert(ctx, s.storeID, false, baseTime.Add(time.Hour))
	s.insert(ctx, insertStore(godog.T(ctx)), true, baseTime.Add(2*time.Hour))
}

func (s *getStoreProperties) manyProperties(ctx context.Context, n int) {
	loginStaff(godog.T(ctx), s.storeID)
	for i := range n {
		s.ids = append([]uuid.UUID{s.insert(ctx, s.storeID, true, baseTime.Add(time.Duration(i)*time.Minute))}, s.ids...)
	}
}

func (s *getStoreProperties) list(ctx context.Context, path string) {
	s.res = client.Get(godog.T(ctx), path)
}

func (s *getStoreProperties) body() apihttp.AgencyListPropertiesResponse {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.AgencyListPropertiesResponse
	s.res.DecodeJSON(&body)
	return body
}

func ids(props []apihttp.PropertySummary) []uuid.UUID {
	out := make([]uuid.UUID, len(props))
	for i := range props {
		out[i] = props[i].Id
	}
	return out
}

func (s *getStoreProperties) ownNewestFirst(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, []uuid.UUID{s.hidden, s.published}, ids(body.Properties))
	assert.Equal(t, 2, body.TotalSize)
}

func (s *getStoreProperties) statusesReturned(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	statuses := make([]apihttp.PropertyStatus, len(body.Properties))
	for i := range body.Properties {
		statuses[i] = body.Properties[i].Status
	}
	assert.Equal(t, []apihttp.PropertyStatus{apihttp.UNPUBLISHED, apihttp.PUBLISHED}, statuses)
}

func (s *getStoreProperties) firstPage(ctx context.Context, n int) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.ids[:n], ids(body.Properties))
	assert.Equal(t, len(s.ids), body.TotalSize)
}

func (s *getStoreProperties) secondPage(ctx context.Context, n int) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.ids[len(s.ids)-n:], ids(body.Properties))
}

func (s *getStoreProperties) rejected() {
	assertError(s.res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}
