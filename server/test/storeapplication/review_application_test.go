package storeapplication_test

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
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

const (
	managerEmail    = "manager@example.com"
	rejectionReason = "免許番号が確認できませんでした"
)

type reviewApplication struct {
	adminID   uuid.UUID
	targetID  uuid.UUID
	pendings  []uuid.UUID
	pastID    uuid.UUID
	opened    apihttp.StoreApplication
	listed    []apihttp.StoreApplication
	res       *apitest.Response
	storeName string
}

func initializeReviewApplication(sc *godog.ScenarioContext) {
	s := &reviewApplication{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		*s = reviewApplication{storeName: "十三駅前店"}
		s.adminID = loginAdmin(godog.T(ctx))
		return ctx, nil
	})

	sc.Given(`^審査中の申請が2件、却下の申請が1件ある$`, s.twoPendingOneRejected)
	sc.Given(`^同じ免許番号の申請が以前に却下されている$`, s.previouslyRejected)
	sc.Given(`^兵庫県知事\(1\)第20002号の申請が却下されている$`, s.hyogoRejected)
	sc.Given(`^審査中の申請がある$`, s.pending)
	sc.Given(`^別のシステム管理者が既に承認した申請がある$`, s.approvedByOther)
	sc.Given(`^管理責任者のメールアドレスが他店舗の店舗スタッフとして登録されている申請がある$`, s.emailUsedByStaff)
	sc.Given(`^アカウントを作成できない状態である$`, s.accountCreationFails)
	sc.Given(`^却下通知メールを送れない状態である$`, s.mailFails)
	sc.Given(`^店舗スタッフとしてログインしている$`, s.loggedInAsStaff)

	sc.When(`^審査状態に審査中を指定して一覧を取得する$`, s.listPending)
	sc.When(`^審査中の申請を開く$`, s.open)
	sc.When(`^兵庫県知事\(2\)第20002号の申請を開く$`, s.openHyogoRenewed)
	sc.When(`^その申請を承認する$`, s.approve)
	sc.When(`^審査中の申請を承認する$`, s.approve)
	sc.When(`^申請を承認しようとする$`, s.approve)
	sc.When(`^却下理由を指定して却下する$`, s.reject)
	sc.When(`^審査中の申請を却下する$`, s.reject)
	sc.When(`^その申請を却下しようとする$`, s.reject)

	sc.Then(`^審査中の2件が申請日の新しい順に返る$`, s.pendingsNewestFirst)
	sc.Then(`^申請の内容が返る$`, s.openedReturned)
	sc.Then(`^過去の申請が申請日・店舗名・審査状態・却下理由とともに返る$`, s.pastReturned)
	sc.Then(`^兵庫県知事\(1\)第20002号の申請が過去の申請として返る$`, s.hyogoPastReturned)
	sc.Then(`^申請の内容で店舗が作成される$`, s.storeCreated)
	sc.Then(`^管理責任者のアカウントが作成され、仮パスワードがメールで送られる$`, s.accountCreated)
	sc.Then(`^申請が承認となり、審査日時と審査者が記録される$`, s.approved)
	sc.Then(`^申請が却下となり、却下理由・審査日時・審査者が記録される$`, s.rejected)
	sc.Then(`^却下理由が管理責任者にメールで送られる$`, s.rejectionMailed)
	sc.Then(`^審査済みである旨が返る$`, s.alreadyReviewed)
	sc.Then(`^申請は承認のまま変わらない$`, s.stillApproved)
	sc.Then(`^メールアドレスが既に使われている旨が返る$`, s.emailAlreadyUsed)
	sc.Then(`^店舗もアカウントも作成されず、申請は審査中のままとなる$`, s.nothingCreated)
	sc.Then(`^承認できなかった旨が返る$`, s.approvalFailed)
	sc.Then(`^店舗は作成されず、申請は審査中のままとなる$`, s.noStoreStillPending)
	sc.Then(`^申請が却下として記録される$`, s.recordedAsRejected)
	sc.Then(`^拒否される$`, s.denied)
	sc.Then(`^申請は変わらない$`, s.stillPending)
}

func (s *reviewApplication) twoPendingOneRejected(ctx context.Context) {
	t := godog.T(ctx)
	for i := range 2 {
		s.pendings = append(s.pendings, insertApplication(t, &applicationOptions{
			storeName: fmt.Sprintf("審査中%d", i), license: license{27, 1, 100 + i}, status: "pending",
			managerEmail: fmt.Sprintf("pending%d@example.com", i), createdAt: baseTime.Add(time.Duration(i) * time.Hour),
		}))
	}
	insertApplication(t, &applicationOptions{
		license: license{27, 1, 200}, status: "rejected", createdAt: baseTime.Add(3 * time.Hour),
	})
}

func (s *reviewApplication) previouslyRejected(ctx context.Context) {
	t := godog.T(ctx)
	s.pastID = insertApplication(t, &applicationOptions{
		storeName: "旧十三店", license: defaultLicense, status: "rejected", rejectionReason: rejectionReason,
	})
	s.targetID = insertApplication(t, &applicationOptions{
		license: defaultLicense, status: "pending", createdAt: baseTime.Add(24 * time.Hour),
	})
}

func (s *reviewApplication) hyogoRejected(ctx context.Context) {
	s.pastID = insertApplication(godog.T(ctx), &applicationOptions{license: license{28, 1, 20002}, status: "rejected"})
}

func (s *reviewApplication) pending(ctx context.Context) {
	s.targetID = insertApplication(godog.T(ctx), &applicationOptions{
		storeName: s.storeName, license: defaultLicense, managerEmail: managerEmail, status: "pending",
	})
}

func (s *reviewApplication) approvedByOther(ctx context.Context) {
	s.targetID = insertApplication(godog.T(ctx), &applicationOptions{license: defaultLicense, status: "approved"})
}

func (s *reviewApplication) emailUsedByStaff(ctx context.Context) {
	t := godog.T(ctx)
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "梅田店"), CognitoSub: uuid.New(),
		LastName: "鈴木", FirstName: "一郎", Email: managerEmail, Role: "manager",
	})
	s.pending(ctx)
}

func (s *reviewApplication) accountCreationFails(ctx context.Context) {
	agencyPool.FailCreateAccount()
	s.pending(ctx)
}

func (s *reviewApplication) mailFails(ctx context.Context) {
	mail.FailSend()
	s.pending(ctx)
}

func (s *reviewApplication) loggedInAsStaff(ctx context.Context) {
	t := godog.T(ctx)
	client.ClearCookies()
	sub := agencyPool.AddAccount("staff@example.com", password, mock.AccountOptions{OneTimeCode: true})
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "梅田店"), CognitoSub: sub,
		LastName: "鈴木", FirstName: "一郎", Email: "staff@example.com", Role: "manager",
	})
	tokens := agencyPool.IssueTokens(sub)
	client.SetCookie("agency_session", tokens.AccessToken)
	client.SetCookie("agency_refresh", tokens.RefreshToken)
	s.pending(ctx)
}

func (s *reviewApplication) list(ctx context.Context, query string) []apihttp.StoreApplication {
	res := client.Get(godog.T(ctx), "/admin/store-applications"+query)
	res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.AdminListStoreApplicationsResponse
	res.DecodeJSON(&body)
	return body.StoreApplications
}

func (s *reviewApplication) listPending(ctx context.Context) {
	s.listed = s.list(ctx, "?status=PENDING")
}

func (s *reviewApplication) open(ctx context.Context) {
	s.opened = decodeApplication(client.Get(godog.T(ctx), "/admin/store-applications/"+s.targetID.String()), http.StatusOK)
	s.listed = s.list(ctx, fmt.Sprintf("?licenseAuthority=%d&licenseNumber=%d", s.opened.LicenseAuthority, s.opened.LicenseNumber))
}

func (s *reviewApplication) openHyogoRenewed(ctx context.Context) {
	s.targetID = insertApplication(godog.T(ctx), &applicationOptions{
		license: license{28, 2, 20002}, status: "pending", createdAt: baseTime.Add(24 * time.Hour),
	})
	s.open(ctx)
}

func (s *reviewApplication) approve(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/admin/store-applications/"+s.targetID.String()+"/approve", nil)
}

func (s *reviewApplication) reject(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/admin/store-applications/"+s.targetID.String()+"/reject",
		apihttp.AdminRejectStoreApplicationRequest{RejectionReason: rejectionReason})
}

func ids(apps []apihttp.StoreApplication) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(apps))
	for i := range apps {
		out = append(out, apps[i].Id)
	}
	return out
}

func (s *reviewApplication) pendingsNewestFirst(ctx context.Context) {
	assert.Equal(godog.T(ctx), []uuid.UUID{s.pendings[1], s.pendings[0]}, ids(s.listed))
}

func (s *reviewApplication) openedReturned(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, s.targetID, s.opened.Id)
	assert.Equal(t, apihttp.StoreApplicationStatus("PENDING"), s.opened.Status)
}

func (s *reviewApplication) past(ctx context.Context) apihttp.StoreApplication {
	for i := range s.listed {
		if s.listed[i].Id == s.pastID {
			return s.listed[i]
		}
	}
	require.Failf(godog.T(ctx), "past application not returned", "id=%s", s.pastID)
	return apihttp.StoreApplication{}
}

func (s *reviewApplication) pastReturned(ctx context.Context) {
	t := godog.T(ctx)
	p := s.past(ctx)
	assert.Equal(t, "旧十三店", p.StoreName)
	assert.Equal(t, apihttp.StoreApplicationStatus("REJECTED"), p.Status)
	assert.True(t, p.CreatedAt.Equal(baseTime))
	require.NotNil(t, p.RejectionReason)
	assert.Equal(t, rejectionReason, *p.RejectionReason)
}

func (s *reviewApplication) hyogoPastReturned(ctx context.Context) {
	p := s.past(ctx)
	assert.Equal(godog.T(ctx), 1, p.LicenseRenewalCount)
}

func (s *reviewApplication) storeCreated(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeApplication(s.res, http.StatusOK)
	require.NotNil(t, body.StoreId)

	var st struct {
		Name         string `db:"name"`
		Address      string `db:"address"`
		Authority    int    `db:"license_authority"`
		RenewalCount int    `db:"license_renewal_count"`
		Number       int    `db:"license_number"`
	}
	require.NoError(t, db.GetContext(ctx, &st,
		`SELECT name, address, license_authority, license_renewal_count, license_number FROM stores WHERE id = $1`, *body.StoreId))
	assert.Equal(t, s.storeName, st.Name)
	assert.Equal(t, body.Address, st.Address)
	got := license{st.Authority, st.RenewalCount, st.Number}
	assert.Equal(t, defaultLicense, got)
}

func (s *reviewApplication) accountCreated(ctx context.Context) {
	t := godog.T(ctx)
	assert.Len(t, agencyPool.TemporaryPasswords(managerEmail), 1)

	var staff struct {
		Role      string `db:"role"`
		LastName  string `db:"last_name"`
		FirstName string `db:"first_name"`
	}
	require.NoError(t, db.GetContext(ctx, &staff, `SELECT role, last_name, first_name FROM staffs WHERE email = $1`, managerEmail))
	assert.Equal(t, "manager", staff.Role)
	assert.Equal(t, "山田", staff.LastName)
	assert.Equal(t, "太郎", staff.FirstName)
}

func (s *reviewApplication) approved(ctx context.Context) {
	t := godog.T(ctx)
	row := selectApplication(t, s.targetID)
	assert.Equal(t, "approved", row.Status)
	assert.Equal(t, &s.adminID, row.ReviewerID)
	assert.NotNil(t, row.ReviewedAt)
}

func (s *reviewApplication) rejected(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeApplication(s.res, http.StatusOK)
	assert.Equal(t, apihttp.StoreApplicationStatus("REJECTED"), body.Status)

	row := selectApplication(t, s.targetID)
	assert.Equal(t, "rejected", row.Status)
	assert.Equal(t, &s.adminID, row.ReviewerID)
	assert.NotNil(t, row.ReviewedAt)
	require.NotNil(t, row.RejectionReason)
	assert.Equal(t, rejectionReason, *row.RejectionReason)
}

func (s *reviewApplication) rejectionMailed(ctx context.Context) {
	t := godog.T(ctx)
	sent := mail.Sent(managerEmail)
	require.Len(t, sent, 1)
	assert.Contains(t, sent[0].Body, rejectionReason)
}

func (s *reviewApplication) alreadyReviewed() {
	s.res.AssertStatus(http.StatusConflict).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeFailedPrecondition)
}

func (s *reviewApplication) stillApproved(ctx context.Context) {
	row := selectApplication(godog.T(ctx), s.targetID)
	assert.Equal(godog.T(ctx), "approved", row.Status)
	assert.Nil(godog.T(ctx), row.RejectionReason)
}

func (s *reviewApplication) emailAlreadyUsed() {
	s.res.AssertStatus(http.StatusConflict).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeAlreadyExists)
}

func (s *reviewApplication) nothingCreated(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, 0, count(t, `SELECT count(*) FROM stores WHERE name = $1`, s.storeName))
	assert.False(t, agencyPool.HasAccount(managerEmail))
	assert.Empty(t, agencyPool.TemporaryPasswords(managerEmail))
	assert.Equal(t, "pending", selectApplication(t, s.targetID).Status)
}

func (s *reviewApplication) approvalFailed() {
	s.res.AssertStatus(http.StatusInternalServerError).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeInternal)
}

func (s *reviewApplication) noStoreStillPending(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, 0, count(t, `SELECT count(*) FROM stores`))
	assert.Equal(t, "pending", selectApplication(t, s.targetID).Status)
}

func (s *reviewApplication) recordedAsRejected(ctx context.Context) {
	t := godog.T(ctx)
	decodeApplication(s.res, http.StatusOK)
	assert.Equal(t, "rejected", selectApplication(t, s.targetID).Status)
	assert.Empty(t, mail.Sent(managerEmail))
}

func (s *reviewApplication) denied() {
	s.res.AssertStatus(http.StatusUnauthorized).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeUnauthenticated)
}

func (s *reviewApplication) stillPending(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, "pending", selectApplication(t, s.targetID).Status)
	assert.Equal(t, 1, count(t, `SELECT count(*) FROM stores`))
}
