package inquiry_test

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
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
)

type getInquiries struct {
	own       shop
	other     shop
	ids       []uuid.UUID
	inquiryID uuid.UUID
	res       *apitest.Response
}

var phone = "090-1234-5678"

func initializeGetInquiries(sc *godog.ScenarioContext) {
	s := &getInquiries{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.own = insertShop(t, "十三駅前店", 0)
		s.other = insertShop(t, "梅田店", 0)
		s.ids = nil
		return ctx, nil
	})

	sc.Given(`^自店舗の物件に問い合わせが3件、他店舗の物件に問い合わせが1件ある$`, func(ctx context.Context) {
		s.own.loginStaff(godog.T(ctx))
		s.insertMany(ctx, s.own, 3, true)
		s.insert(ctx, s.other, "梅田の物件", true, 10)
	})
	sc.Given(`^自店舗の物件に問い合わせが(\d+)件ある$`, func(ctx context.Context, n int) {
		s.own.loginStaff(godog.T(ctx))
		s.insertMany(ctx, s.own, n, true)
	})
	sc.Given(`^自店舗の物件に問い合わせがある$`, func(ctx context.Context) {
		s.own.loginStaff(godog.T(ctx))
		s.inquiryID = s.insert(ctx, s.own, "メゾン十三", true, 0)
	})
	sc.Given(`^問い合わせを受けた自店舗の物件が非公開になっている$`, func(ctx context.Context) {
		s.own.loginStaff(godog.T(ctx))
		s.inquiryID = s.insert(ctx, s.own, "メゾン十三", false, 0)
	})
	sc.Given(`^他店舗の物件への問い合わせがある$`, func(ctx context.Context) {
		s.own.loginStaff(godog.T(ctx))
		s.inquiryID = s.insert(ctx, s.other, "梅田の物件", true, 0)
	})
	sc.Given(`^ユーザーとしてログインしている$`, func(ctx context.Context) { _ = loginUser(godog.T(ctx)) })

	sc.When(`^問い合わせ一覧を開く$`, func(ctx context.Context) { s.get(ctx, "/agency/inquiries") })
	sc.When(`^問い合わせ一覧を開こうとする$`, func(ctx context.Context) { s.get(ctx, "/agency/inquiries") })
	sc.When(`^(\d+)ページ目を開く$`, func(ctx context.Context, page int) {
		s.get(ctx, fmt.Sprintf("/agency/inquiries?page=%d", page))
	})
	sc.When(`^その問い合わせを開く$`, s.open)
	sc.When(`^その問い合わせを指定して開こうとする$`, s.open)

	sc.Then(`^自店舗の3件だけが送信日の新しい順に返る$`, s.ownNewestFirst)
	sc.Then(`^各問い合わせの送信日・物件名・氏名・内容が返る$`, s.summaryFields)
	sc.Then(`^(\d+)件が返る$`, s.firstPage)
	sc.Then(`^残りの(\d+)件が返る$`, s.secondPage)
	sc.Then(`^送信日・物件名・氏名・メールアドレス・電話番号・内容が返る$`, s.detail)
	sc.Then(`^その物件への問い合わせが含まれる$`, s.included)
	sc.Then(`^問い合わせが見つからない旨が返る$`, func() { assertError(s.res, http.StatusNotFound, apperr.ErrCodeNotFound) })
	sc.Then(`^氏名・連絡先・内容は返らない$`, s.noPersonalData)
	sc.Then(`^拒否される$`, func() { assertUnauthenticated(s.res) })
}

func (s *getInquiries) insert(ctx context.Context, sh shop, name string, published bool, minute int) uuid.UUID {
	t := godog.T(ctx)
	propertyID := sh.insertProperty(t, name, published)
	return fixture.InsertInquiry(t, db, &fixture.Inquiry{
		PropertyID: propertyID, LastName: "田中", FirstName: "次郎", Email: "tanaka@example.com",
		Phone: &phone, Body: fmt.Sprintf("問い合わせ%d", minute),
		CreatedAt: baseTime.Add(time.Duration(minute) * time.Minute),
	})
}

func (s *getInquiries) insertMany(ctx context.Context, sh shop, n int, published bool) {
	for i := range n {
		s.ids = append([]uuid.UUID{s.insert(ctx, sh, fmt.Sprintf("物件%d", i), published, i)}, s.ids...)
	}
}

func (s *getInquiries) get(ctx context.Context, path string) {
	s.res = client.Get(godog.T(ctx), path)
}

func (s *getInquiries) open(ctx context.Context) {
	s.get(ctx, "/agency/inquiries/"+s.inquiryID.String())
}

func (s *getInquiries) list() apihttp.AgencyListInquiriesResponse {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.AgencyListInquiriesResponse
	s.res.DecodeJSON(&body)
	return body
}

func inquiryIDs(qs []apihttp.AgencyInquiry) []uuid.UUID {
	ids := make([]uuid.UUID, len(qs))
	for i := range qs {
		ids[i] = qs[i].Id
	}
	return ids
}

func (s *getInquiries) ownNewestFirst(ctx context.Context) {
	t := godog.T(ctx)
	body := s.list()
	assert.Equal(t, s.ids, inquiryIDs(body.Inquiries))
	assert.Equal(t, 3, body.TotalSize)
}

func (s *getInquiries) summaryFields(ctx context.Context) {
	t := godog.T(ctx)
	body := s.list()
	for i := range body.Inquiries {
		q := &body.Inquiries[i]
		n := len(body.Inquiries) - 1 - i
		assert.True(t, baseTime.Add(time.Duration(n)*time.Minute).Equal(q.CreatedAt))
		assert.Equal(t, fmt.Sprintf("物件%d", n), q.PropertyName)
		assert.Equal(t, "田中", q.LastName)
		assert.Equal(t, "次郎", q.FirstName)
		assert.Equal(t, fmt.Sprintf("問い合わせ%d", n), q.Body)
	}
}

func (s *getInquiries) firstPage(ctx context.Context, n int) {
	t := godog.T(ctx)
	body := s.list()
	assert.Equal(t, s.ids[:n], inquiryIDs(body.Inquiries))
	assert.Equal(t, len(s.ids), body.TotalSize)
}

func (s *getInquiries) secondPage(ctx context.Context, n int) {
	assert.Equal(godog.T(ctx), s.ids[len(s.ids)-n:], inquiryIDs(s.list().Inquiries))
}

func (s *getInquiries) detail(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.AgencyInquiry
	s.res.DecodeJSON(&body)
	assert.Equal(t, s.inquiryID, body.Id)
	assert.True(t, baseTime.Equal(body.CreatedAt))
	assert.Equal(t, "メゾン十三", body.PropertyName)
	assert.Equal(t, "田中", body.LastName)
	assert.Equal(t, "次郎", body.FirstName)
	assert.Equal(t, "tanaka@example.com", string(body.Email))
	assert.Equal(t, &phone, body.Phone)
	assert.Equal(t, "問い合わせ0", body.Body)
}

func (s *getInquiries) included(ctx context.Context) {
	assert.Equal(godog.T(ctx), []uuid.UUID{s.inquiryID}, inquiryIDs(s.list().Inquiries))
}

func (s *getInquiries) noPersonalData(ctx context.Context) {
	t := godog.T(ctx)
	body := string(s.res.Body())
	for _, v := range []string{"田中", "tanaka@example.com", phone, "問い合わせ0"} {
		assert.NotContains(t, body, v)
	}
}
