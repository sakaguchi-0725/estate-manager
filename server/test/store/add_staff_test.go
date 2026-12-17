package store_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type addStaff struct {
	own    shop
	other  shop
	email  string
	staffs int
	res    *apitest.Response
}

func initializeAddStaff(sc *godog.ScenarioContext) {
	s := &addStaff{email: "new@example.com"}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.own = insertShop(t, "十三駅前店", "own")
		s.other = insertShop(t, "梅田店", "other")
		s.staffs = countStaffs(t)
		loginAs(&s.own.manager)
		return ctx, nil
	})

	sc.Given(`^自店舗に管理責任者1人と一般のスタッフ1人がいる$`, func() {})
	sc.Given(`^店舗スタッフとして登録されていないメールアドレスがある$`, s.unregisteredEmail)
	sc.Given(`^他店舗の店舗スタッフとして登録されているメールアドレスがある$`, s.otherStoreEmail)
	sc.Given(`^アカウントを作成できない状態である$`, agencyPool.FailCreateAccount)
	sc.Given(`^一般のスタッフとしてログインしている$`, s.loginAsGeneral)

	sc.When(`^スタッフ一覧を取得する$`, s.list)
	sc.When(`^そのメールアドレスと姓・名を指定して追加する$`, s.add)
	sc.When(`^そのメールアドレスでスタッフを追加する$`, s.add)
	sc.When(`^スタッフを追加する$`, s.add)
	sc.When(`^スタッフを追加しようとする$`, s.add)

	sc.Then(`^2人の氏名・メールアドレス・区分が返る$`, s.listed)
	sc.Then(`^他店舗のスタッフは含まれない$`, s.otherExcluded)
	sc.Then(`^自店舗に一般のスタッフとして登録される$`, s.registered)
	sc.Then(`^アカウントが作成され、仮パスワードがメールで送られる$`, s.accountCreated)
	sc.Then(`^メールアドレスが既に使われている旨が返る$`, s.alreadyExists)
	sc.Then(`^スタッフは追加されない$`, s.notAdded)
	sc.Then(`^追加できなかった旨が返る$`, s.failed)
	sc.Then(`^スタッフは登録されない$`, s.notAdded)
	sc.Then(`^拒否される$`, s.forbidden)
}

func (s *addStaff) unregisteredEmail(ctx context.Context) {
	require.False(godog.T(ctx), agencyPool.HasAccount(s.email))
}

func (s *addStaff) otherStoreEmail() {
	s.email = s.other.general.email
}

func (s *addStaff) loginAsGeneral() {
	loginAs(&s.own.general)
}

func (s *addStaff) list(ctx context.Context) {
	s.res = client.Get(godog.T(ctx), "/agency/members")
}

func (s *addStaff) add(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/agency/members", apihttp.CreateMemberRequest{
		LastName: "佐藤", FirstName: "花子", Email: openapi_types.Email(s.email),
	})
}

func (s *addStaff) members(ctx context.Context) apihttp.AgencyListMembersResponse {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.AgencyListMembersResponse
	s.res.DecodeJSON(&body)
	return body
}

func (s *addStaff) listed(ctx context.Context) {
	t := godog.T(ctx)
	body := s.members(ctx)
	want := []apihttp.Member{
		toMember(&s.own.manager, apihttp.MANAGER),
		toMember(&s.own.general, apihttp.GENERAL),
	}
	assert.Equal(t, want, body.Members)
	assert.Equal(t, 2, body.TotalSize)
}

func (s *addStaff) otherExcluded(ctx context.Context) {
	t := godog.T(ctx)
	body := s.members(ctx)
	for _, m := range body.Members {
		assert.NotContains(t, []uuid.UUID{s.other.manager.id, s.other.general.id}, m.Id)
	}
}

func (s *addStaff) registered(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusCreated).AssertConformsToSpec()
	var body apihttp.Member
	s.res.DecodeJSON(&body)
	assert.Equal(t, "佐藤", body.LastName)
	assert.Equal(t, "花子", body.FirstName)
	assert.Equal(t, s.email, string(body.Email))
	assert.Equal(t, apihttp.GENERAL, body.Role)

	var got struct {
		StoreID uuid.UUID `db:"store_id"`
		Role    string    `db:"role"`
	}
	require.NoError(t, db.GetContext(ctx, &got, `SELECT store_id, role FROM staffs WHERE id = $1`, body.Id))
	assert.Equal(t, s.own.id, got.StoreID)
	assert.Equal(t, "general", got.Role)
}

func (s *addStaff) accountCreated(ctx context.Context) {
	t := godog.T(ctx)
	assert.True(t, agencyPool.HasAccount(s.email))
	assert.Len(t, agencyPool.TemporaryPasswords(s.email), 1)
}

func (s *addStaff) alreadyExists() {
	assertError(s.res, http.StatusConflict, apperr.ErrCodeAlreadyExists)
}

func (s *addStaff) failed() {
	assertError(s.res, http.StatusInternalServerError, apperr.ErrCodeInternal)
}

func (s *addStaff) forbidden() {
	assertForbidden(s.res)
}

func (s *addStaff) notAdded(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, s.staffs, countStaffs(t))
	assert.Empty(t, agencyPool.TemporaryPasswords(s.email))
}

func toMember(s *staff, role apihttp.StaffRole) apihttp.Member {
	return apihttp.Member{
		Id: s.id, LastName: s.lastName, FirstName: s.firstName,
		Email: openapi_types.Email(s.email), Role: role,
	}
}
