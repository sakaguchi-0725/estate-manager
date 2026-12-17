package inquiry_test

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
)

type sendInquiry struct {
	shop       shop
	propertyID uuid.UUID
	userID     uuid.UUID
	res        *apitest.Response
}

func initializeSendInquiry(sc *godog.ScenarioContext) {
	s := &sendInquiry{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.shop = insertShop(t, "十三駅前店", 2)
		s.propertyID = s.shop.insertProperty(t, "メゾン十三", true)
		s.userID = uuid.Nil
		return ctx, nil
	})

	sc.Given(`^店舗スタッフが2人いる店舗の公開中の物件がある$`, func() {})
	sc.Given(`^ユーザーとしてログインしている$`, func(ctx context.Context) { s.userID = loginUser(godog.T(ctx)) })
	sc.Given(`^非公開の物件がある$`, func(ctx context.Context) {
		s.propertyID = s.shop.insertProperty(godog.T(ctx), "メゾン神崎川", false)
	})
	sc.Given(`^通知メールを送れない状態である$`, mail.FailSend)

	sc.When(`^ゲストが姓・名・メールアドレス・内容を送信する$`, s.send)
	sc.When(`^問い合わせを送信する$`, s.send)
	sc.When(`^その物件に問い合わせを送信する$`, s.send)

	sc.Then(`^問い合わせが送信日時とともに記録される$`, s.recorded)
	sc.Then(`^その店舗の店舗スタッフ2人に、物件名と送信日時を載せた通知メールが送られる$`, s.notified)
	sc.Then(`^問い合わせがそのユーザーに紐づけて記録される$`, s.linkedToUser)
	sc.Then(`^物件が公開されていない旨が返る$`, func() {
		assertError(s.res, http.StatusConflict, apperr.ErrCodeFailedPrecondition)
	})
	sc.Then(`^問い合わせは記録されず、通知メールも送られない$`, s.nothingHappened)
	sc.Then(`^問い合わせが記録される$`, func(ctx context.Context) { assert.Len(godog.T(ctx), selectInquiries(godog.T(ctx)), 1) })
	sc.Then(`^受け付けた旨が返る$`, func(ctx context.Context) { s.body(ctx) })
}

func (s *sendInquiry) send(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/properties/"+s.propertyID.String()+"/inquiries", apihttp.CreateInquiryRequest{
		LastName: "田中", FirstName: "次郎", Email: "tanaka@example.com", Body: "内見できますか",
	})
}

func (s *sendInquiry) body(ctx context.Context) apihttp.Inquiry {
	s.res.AssertStatus(http.StatusCreated).AssertConformsToSpec()
	var body apihttp.Inquiry
	s.res.DecodeJSON(&body)
	assert.Equal(godog.T(ctx), s.propertyID, body.PropertyId)
	return body
}

func (s *sendInquiry) recorded(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body(ctx)
	rows := selectInquiries(t)
	require.Len(t, rows, 1)
	assert.Equal(t, body.Id, rows[0].ID)
	assert.Equal(t, "田中", rows[0].LastName)
	assert.Equal(t, "内見できますか", rows[0].Body)
	assert.Nil(t, rows[0].UserID)
	assert.WithinDuration(t, rows[0].CreatedAt, body.CreatedAt, time.Millisecond)
}

func (s *sendInquiry) notified(ctx context.Context) {
	t := godog.T(ctx)
	sentAt := selectInquiries(t)[0].CreatedAt.In(time.FixedZone("JST", 9*60*60)).Format("2006/01/02 15:04")
	for _, to := range s.shop.staffs {
		sent := mail.Sent(to)
		require.Len(t, sent, 1, to)
		assert.Contains(t, sent[0].Body, "メゾン十三")
		assert.Contains(t, sent[0].Body, sentAt)
	}
}

func (s *sendInquiry) linkedToUser(ctx context.Context) {
	t := godog.T(ctx)
	s.body(ctx)
	rows := selectInquiries(t)
	require.Len(t, rows, 1)
	require.NotNil(t, rows[0].UserID)
	assert.Equal(t, s.userID, *rows[0].UserID)
}

func (s *sendInquiry) nothingHappened(ctx context.Context) {
	t := godog.T(ctx)
	assert.Empty(t, selectInquiries(t))
	for _, to := range s.shop.staffs {
		assert.Empty(t, mail.Sent(to))
	}
}
