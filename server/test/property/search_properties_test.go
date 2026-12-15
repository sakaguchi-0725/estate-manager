package property_test

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

var searchBase = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type searchProperties struct {
	stations    map[string]int64
	storeID     uuid.UUID
	target      uuid.UUID
	newestFirst []uuid.UUID
	matching    int
	query       string
	res         *apitest.Response
}

func initializeSearchProperties(sc *godog.ScenarioContext) {
	s := &searchProperties{stations: map[string]int64{}}

	sc.Given(`^十三駅徒歩(\d+)分・賃料(\d+)万円・1LDK の公開中の物件がある$`, s.publishedJusoProperty)
	sc.Given(`^条件に合う非公開の物件がある$`, s.unpublishedMatchingProperty)
	sc.Given(`^最寄り駅が十三駅徒歩(\d+)分・神崎川駅徒歩(\d+)分の物件がある$`, s.propertyWithTwoStations)
	sc.Given(`^公開中の物件がある$`, s.publishedProperties)
	sc.Given(`^条件に合う公開中の物件が(\d+)件ある$`, s.matchingProperties)
	sc.Given(`^条件に合う公開中の物件がない$`, s.noMatchingProperty)
	sc.Given(`^3LDK と 2LDK の公開中の物件がある$`, s.threeAndTwoLDKProperties)
	sc.Given(`^画像が2枚ある公開中の物件がある$`, s.propertyWithTwoImages)

	sc.When(`^駅に十三、賃料の上限に(\d+)万円、間取りに1LDK を指定して検索する$`, s.searchByStationRentLayout)
	sc.When(`^検索する$`, s.search)
	sc.When(`^駅に十三、駅徒歩に(\d+)分以内を指定して検索する$`, s.searchByStationWalk)
	sc.When(`^条件を指定せずに検索する$`, s.searchWithoutCondition)
	sc.When(`^(\d+)ページ目を検索する$`, s.searchPage)
	sc.When(`^間取りに3LDK以上を指定して検索する$`, s.searchThreeLDKOrMore)
	sc.When(`^駅徒歩に(\d+)分以内を指定して検索する$`, s.searchByWalk)

	sc.Then(`^その物件が結果に含まれる$`, s.targetIncluded)
	sc.Then(`^条件に合う物件の件数が返る$`, s.matchingCountReturned)
	sc.Then(`^その物件は結果に含まれず、件数にも数えられない$`, s.targetExcludedAndNotCounted)
	sc.Then(`^その物件は結果に含まれない$`, s.targetExcluded)
	sc.Then(`^公開中の物件がすべて、登録の新しい順に返る$`, s.allNewestFirst)
	sc.Then(`^登録の新しい順に(\d+)件が返る$`, s.firstNNewestFirst)
	sc.Then(`^残りの(\d+)件が返る$`, s.remainingN)
	sc.Then(`^(\d+)件が返る$`, s.nReturned)
	sc.Then(`^3LDK の物件だけが結果に含まれる$`, s.onlyThreeLDK)
	sc.Then(`^その物件の最寄り駅として神崎川駅徒歩(\d+)分が返る$`, s.nearestStationIsKanzakigawa)
	sc.Then(`^その物件の画像として表示順が1の画像が返る$`, s.firstImageReturned)
	sc.Then(`^条件が正しくない旨が返る$`, s.invalidArgumentReturned)
}

func (s *searchProperties) store(ctx context.Context) uuid.UUID {
	if s.storeID == uuid.Nil {
		s.storeID = insertStore(godog.T(ctx))
	}
	return s.storeID
}

func (s *searchProperties) station(ctx context.Context, name string) int64 {
	if id, ok := s.stations[name]; ok {
		return id
	}
	id := insertStation(godog.T(ctx), name)
	s.stations[name] = id
	return id
}

func (s *searchProperties) publishedJusoProperty(ctx context.Context, walk, rentMan int) {
	s.target = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "十三グリーンハイツ 201", rent: rentMan * 10000, layout: "1LDK", published: true,
		stations: []nearestStation{{s.station(ctx, "十三"), walk}}, createdAt: searchBase,
	})
	s.matching = 1
}

func (s *searchProperties) unpublishedMatchingProperty(ctx context.Context) {
	juso := s.station(ctx, "十三")
	s.target = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "非公開の物件", rent: 80000, layout: "1LDK", published: false,
		stations: []nearestStation{{juso, 5}}, createdAt: searchBase,
	})
	s.query = fmt.Sprintf("stationIds=%d", juso)
}

func (s *searchProperties) propertyWithTwoStations(ctx context.Context, jusoWalk, kanzakigawaWalk int) {
	s.target = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "十三から遠い", rent: 80000, layout: "1LDK", published: true,
		stations: []nearestStation{
			{s.station(ctx, "十三"), jusoWalk},
			{s.station(ctx, "神崎川"), kanzakigawaWalk},
		},
		createdAt: searchBase,
	})
}

func (s *searchProperties) publishedProperties(ctx context.Context) {
	s.insertNewestFirst(ctx, 3)
}

func (s *searchProperties) matchingProperties(ctx context.Context, n int) {
	s.insertNewestFirst(ctx, n)
}

func (s *searchProperties) insertNewestFirst(ctx context.Context, n int) {
	juso := s.station(ctx, "十三")
	s.newestFirst = make([]uuid.UUID, n)
	for i := range n {
		s.newestFirst[n-1-i] = insertProperty(godog.T(ctx), &propertyFixture{
			storeID: s.store(ctx), name: fmt.Sprintf("物件%d", i), rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: searchBase.Add(time.Duration(i) * time.Hour),
		})
	}
}

func (s *searchProperties) noMatchingProperty(ctx context.Context) {
	insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "十三グリーンハイツ 201", rent: 80000, layout: "1LDK", published: true,
		stations: []nearestStation{{s.station(ctx, "十三"), 5}}, createdAt: searchBase,
	})
	s.query = "maxRent=50000"
}

func (s *searchProperties) threeAndTwoLDKProperties(ctx context.Context) {
	juso := s.station(ctx, "十三")
	s.target = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "3LDKの物件", rent: 150000, layout: "3LDK+", published: true,
		stations: []nearestStation{{juso, 5}}, createdAt: searchBase,
	})
	insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "2LDKの物件", rent: 120000, layout: "2LDK", published: true,
		stations: []nearestStation{{juso, 5}}, createdAt: searchBase,
	})
}

func (s *searchProperties) propertyWithTwoImages(ctx context.Context) {
	s.target = insertProperty(godog.T(ctx), &propertyFixture{
		storeID: s.store(ctx), name: "十三グリーンハイツ 201", rent: 80000, layout: "1LDK", published: true,
		stations:  []nearestStation{{s.station(ctx, "十三"), 5}},
		imageKeys: []string{"properties/a/first.jpg", "properties/a/second.jpg"},
		createdAt: searchBase,
	})
}

func (s *searchProperties) get(ctx context.Context, query string) {
	path := "/properties"
	if query != "" {
		path += "?" + query
	}
	s.res = client.Get(godog.T(ctx), path)
}

func (s *searchProperties) searchByStationRentLayout(ctx context.Context, maxRentMan int) {
	s.get(ctx, fmt.Sprintf("stationIds=%d&maxRent=%d&layouts=1LDK", s.station(ctx, "十三"), maxRentMan*10000))
}

func (s *searchProperties) search(ctx context.Context) {
	s.get(ctx, s.query)
}

func (s *searchProperties) searchByStationWalk(ctx context.Context, maxWalk int) {
	s.get(ctx, fmt.Sprintf("stationIds=%d&maxWalkMinutes=%d", s.station(ctx, "十三"), maxWalk))
}

func (s *searchProperties) searchWithoutCondition(ctx context.Context) {
	s.get(ctx, "")
}

func (s *searchProperties) searchPage(ctx context.Context, page int) {
	s.get(ctx, fmt.Sprintf("page=%d", page))
}

func (s *searchProperties) searchThreeLDKOrMore(ctx context.Context) {
	s.get(ctx, "layouts=3LDK_OR_MORE")
}

func (s *searchProperties) searchByWalk(ctx context.Context, maxWalk int) {
	s.get(ctx, fmt.Sprintf("maxWalkMinutes=%d", maxWalk))
}

func (s *searchProperties) body() apihttp.ListPropertiesResponse {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.ListPropertiesResponse
	s.res.DecodeJSON(&body)
	return body
}

func (s *searchProperties) targetIncluded(ctx context.Context) {
	assert.Contains(godog.T(ctx), propertyIDs(s.body().Properties), s.target)
}

func (s *searchProperties) matchingCountReturned(ctx context.Context) {
	assert.Equal(godog.T(ctx), s.matching, s.body().TotalSize)
}

func (s *searchProperties) targetExcludedAndNotCounted(ctx context.Context) {
	body := s.body()
	assert.NotContains(godog.T(ctx), propertyIDs(body.Properties), s.target)
	assert.Equal(godog.T(ctx), 0, body.TotalSize)
}

func (s *searchProperties) targetExcluded(ctx context.Context) {
	assert.NotContains(godog.T(ctx), propertyIDs(s.body().Properties), s.target)
}

func (s *searchProperties) allNewestFirst(ctx context.Context) {
	assert.Equal(godog.T(ctx), s.newestFirst, propertyIDs(s.body().Properties))
}

func (s *searchProperties) firstNNewestFirst(ctx context.Context, n int) {
	assert.Equal(godog.T(ctx), s.newestFirst[:n], propertyIDs(s.body().Properties))
}

func (s *searchProperties) remainingN(ctx context.Context, n int) {
	assert.Equal(godog.T(ctx), s.newestFirst[len(s.newestFirst)-n:], propertyIDs(s.body().Properties))
}

func (s *searchProperties) nReturned(ctx context.Context, n int) {
	body := s.body()
	assert.Len(godog.T(ctx), body.Properties, n)
	assert.Equal(godog.T(ctx), n, body.TotalSize)
}

func (s *searchProperties) onlyThreeLDK(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	require.Len(t, body.Properties, 1)
	assert.Equal(t, s.target, body.Properties[0].Id)
	assert.Equal(t, apihttp.N3LDKORMORE, body.Properties[0].Layout)
}

func (s *searchProperties) nearestStationIsKanzakigawa(ctx context.Context, walk int) {
	t := godog.T(ctx)
	got := s.find(ctx)
	assert.Equal(t, apihttp.NearestStation{StationId: s.station(ctx, "神崎川"), StationName: "神崎川", WalkMinutes: walk}, got.NearestStation)
}

func (s *searchProperties) firstImageReturned(ctx context.Context) {
	t := godog.T(ctx)
	got := s.find(ctx)
	require.NotNil(t, got.ImageUrl)
	assert.Equal(t, imageBaseURL+"/properties/a/first.jpg", *got.ImageUrl)
}

func (s *searchProperties) find(ctx context.Context) apihttp.PropertySummary {
	t := godog.T(ctx)
	props := s.body().Properties
	for i := range props {
		if props[i].Id == s.target {
			return props[i]
		}
	}
	require.FailNow(t, "物件が結果に含まれていません", "id: %s", s.target)
	return apihttp.PropertySummary{}
}

func (s *searchProperties) invalidArgumentReturned() {
	s.res.AssertStatus(http.StatusBadRequest).
		AssertConformsToSpec().
		AssertErrorCode(apperr.ErrCodeInvalidArgument)
}

func propertyIDs(props []apihttp.PropertySummary) []uuid.UUID {
	ids := make([]uuid.UUID, len(props))
	for i := range props {
		ids[i] = props[i].Id
	}
	return ids
}
