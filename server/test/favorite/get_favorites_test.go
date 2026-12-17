package favorite_test

import (
	"context"
	"net/http"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
)

type getFavorites struct {
	world  world
	userID uuid.UUID
	ids    []uuid.UUID
	hidden uuid.UUID
	res    *apitest.Response
}

func initializeGetFavorites(sc *godog.ScenarioContext) {
	s := &getFavorites{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.world = newWorld(godog.T(ctx))
		s.ids, s.hidden = nil, uuid.Nil
		return ctx, nil
	})

	sc.Given(`^3件の物件をお気に入りに登録している$`, func(ctx context.Context) {
		s.login(ctx)
		for i := range 3 {
			s.favorite(ctx, s.userID, true, i)
		}
	})
	sc.Given(`^お気に入りの物件の1件が非公開になっている$`, func(ctx context.Context) {
		s.login(ctx)
		s.favorite(ctx, s.userID, true, 0)
		s.hidden = s.favorite(ctx, s.userID, false, 1)
	})
	sc.Given(`^お気に入りに登録した物件がない$`, s.login)
	sc.Given(`^他のユーザーが物件をお気に入りに登録している$`, func(ctx context.Context) {
		s.login(ctx)
		s.favorite(ctx, s.userID, true, 0)
		other, _ := insertUser(godog.T(ctx))
		id := s.world.insertProperty(godog.T(ctx), "他のユーザーの物件", true)
		fixture.InsertFavorite(godog.T(ctx), db, other, id, baseTime.Add(time.Hour))
	})
	sc.Given(`^ログインしていない$`, func() {})

	sc.When(`^お気に入り一覧を開く$`, s.list)
	sc.When(`^お気に入り一覧を開こうとする$`, s.list)

	sc.Then(`^3件の物件が登録の新しい順に返る$`, s.newestFirst)
	sc.Then(`^その物件は結果に残り、掲載終了であることが返る$`, s.hiddenReturned)
	sc.Then(`^0件が返る$`, s.empty)
	sc.Then(`^自分が登録した物件だけが返る$`, s.onlyMine)
	sc.Then(`^ログインが必要な旨が返る$`, func() { assertUnauthenticated(s.res) })
}

func (s *getFavorites) login(ctx context.Context) {
	s.userID = loginUser(godog.T(ctx))
}

func (s *getFavorites) favorite(ctx context.Context, userID uuid.UUID, published bool, i int) uuid.UUID {
	t := godog.T(ctx)
	id := s.world.insertProperty(t, "メゾン十三", published)
	fixture.InsertFavorite(t, db, userID, id, baseTime.Add(time.Duration(i)*time.Minute))
	s.ids = append([]uuid.UUID{id}, s.ids...)
	return id
}

func (s *getFavorites) list(ctx context.Context) {
	s.res = client.Get(godog.T(ctx), "/me/favorites")
}

func (s *getFavorites) body() apihttp.ListFavoritesResponse {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.ListFavoritesResponse
	s.res.DecodeJSON(&body)
	return body
}

func favoriteIDs(favs []apihttp.Favorite) []uuid.UUID {
	ids := make([]uuid.UUID, len(favs))
	for i := range favs {
		ids[i] = favs[i].Id
	}
	return ids
}

func (s *getFavorites) newestFirst(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.ids, favoriteIDs(body.Favorites))
	assert.Equal(t, 3, body.TotalSize)
	for i := range body.Favorites {
		assert.True(t, baseTime.Add(time.Duration(2-i)*time.Minute).Equal(body.Favorites[i].CreatedAt))
	}
}

func (s *getFavorites) hiddenReturned(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.ids, favoriteIDs(body.Favorites))
	for i := range body.Favorites {
		want := apihttp.PUBLISHED
		if body.Favorites[i].Id == s.hidden {
			want = apihttp.UNPUBLISHED
		}
		assert.Equal(t, want, body.Favorites[i].Status)
	}
}

func (s *getFavorites) empty(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Empty(t, body.Favorites)
	assert.Equal(t, 0, body.TotalSize)
}

func (s *getFavorites) onlyMine(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.ids, favoriteIDs(body.Favorites))
	assert.Equal(t, 1, body.TotalSize)
}
