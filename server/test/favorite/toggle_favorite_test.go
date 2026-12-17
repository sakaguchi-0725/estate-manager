package favorite_test

import (
	"context"
	"net/http"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
)

type toggleFavorite struct {
	world      world
	userID     uuid.UUID
	propertyID uuid.UUID
	res        *apitest.Response
}

func initializeToggleFavorite(sc *godog.ScenarioContext) {
	s := &toggleFavorite{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.world = newWorld(godog.T(ctx))
		s.userID, s.propertyID = uuid.Nil, uuid.Nil
		return ctx, nil
	})

	sc.Given(`^ユーザーとしてログインしている$`, s.login)
	sc.Given(`^お気に入りに登録していない公開中の物件がある$`, func(ctx context.Context) { s.insert(ctx, true) })
	sc.Given(`^お気に入りに登録している物件がある$`, func(ctx context.Context) { s.favorited(ctx, true) })
	sc.Given(`^お気に入りに登録している物件が非公開になっている$`, func(ctx context.Context) { s.favorited(ctx, false) })
	sc.Given(`^ログインしていない$`, func() {})
	sc.Given(`^非公開の物件がある$`, func(ctx context.Context) { s.insert(ctx, false) })

	sc.When(`^その物件をお気に入りに追加する$`, s.add)
	sc.When(`^物件をお気に入りに追加しようとする$`, func(ctx context.Context) {
		s.insert(ctx, true)
		s.add(ctx)
	})
	sc.When(`^その物件のお気に入りを解除する$`, s.remove)

	sc.Then(`^物件が登録日時とともにお気に入りに登録される$`, s.registered)
	sc.Then(`^お気に入りから外れる$`, s.removed)
	sc.Then(`^お気に入りは1件のままで、登録日時も変わらない$`, s.unchanged)
	sc.Then(`^ログインが必要な旨が返る$`, func() { assertUnauthenticated(s.res) })
	sc.Then(`^お気に入りには登録されない$`, func(ctx context.Context) {
		assert.Equal(godog.T(ctx), 0, countAllFavorites(godog.T(ctx)))
	})
	sc.Then(`^物件が公開されていない旨が返る$`, func() {
		assertError(s.res, http.StatusConflict, apperr.ErrCodeFailedPrecondition)
	})
}

func (s *toggleFavorite) login(ctx context.Context) {
	if s.userID == uuid.Nil {
		s.userID = loginUser(godog.T(ctx))
	}
}

func (s *toggleFavorite) insert(ctx context.Context, published bool) {
	s.propertyID = s.world.insertProperty(godog.T(ctx), "メゾン十三", published)
}

func (s *toggleFavorite) favorited(ctx context.Context, published bool) {
	s.login(ctx)
	s.insert(ctx, published)
	fixture.InsertFavorite(godog.T(ctx), db, s.userID, s.propertyID, baseTime)
}

func (s *toggleFavorite) add(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/me/favorites", apihttp.CreateFavoriteRequest{PropertyId: s.propertyID})
}

func (s *toggleFavorite) remove(ctx context.Context) {
	s.res = client.Delete(godog.T(ctx), "/me/favorites/"+s.propertyID.String())
}

func (s *toggleFavorite) body(status int) apihttp.Favorite {
	s.res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.Favorite
	s.res.DecodeJSON(&body)
	return body
}

func (s *toggleFavorite) createdAt(ctx context.Context) time.Time {
	var at time.Time
	require.NoError(godog.T(ctx), db.GetContext(ctx, &at,
		`SELECT created_at FROM favorites WHERE user_id = $1 AND property_id = $2`, s.userID, s.propertyID))
	return at
}

func (s *toggleFavorite) registered(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body(http.StatusCreated)
	assert.Equal(t, s.propertyID, body.Id)
	assert.Equal(t, "メゾン十三", body.Name)
	assert.WithinDuration(t, s.createdAt(ctx), body.CreatedAt, time.Millisecond)
	assert.Equal(t, 1, countFavorites(t, s.userID))
}

func (s *toggleFavorite) removed(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
	assert.Equal(t, 0, countFavorites(t, s.userID))
}

func (s *toggleFavorite) unchanged(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body(http.StatusOK)
	assert.True(t, baseTime.Equal(body.CreatedAt))
	assert.Equal(t, 1, countFavorites(t, s.userID))
	assert.True(t, baseTime.Equal(s.createdAt(ctx)))
}
