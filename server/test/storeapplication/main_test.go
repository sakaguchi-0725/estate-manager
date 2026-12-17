package storeapplication_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/storeapplication"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/featuretest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

const password = "Passw0rd!"

var (
	db         *postgres.DB
	client     *apitest.Client
	userPool   = mock.NewCognito()
	agencyPool = mock.NewCognito()
	adminPool  = mock.NewCognito()
	mail       = mock.NewSES()
)

func TestMain(m *testing.M) {
	var teardown func()
	db, teardown = pgtest.Setup()

	srv, err := apihttp.NewServer(apihttp.Config{})
	if err != nil {
		teardown()
		panic(err)
	}
	srv.Routes(&apihttp.Handlers{
		AuthHandler: apihttp.NewAuthHandler(auth.New(db, auth.Providers{
			User:  userPool,
			Staff: agencyPool,
			Admin: adminPool,
		})),
		StoreApplicationHandler: apihttp.NewStoreApplicationHandler(storeapplication.New(db, agencyPool, mail)),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, scenario(initializeSubmitApplication), "submit-application.feature")
	featuretest.Run(t, scenario(initializeReviewApplication), "review-application.feature")
}

func scenario(initialize func(sc *godog.ScenarioContext)) func(sc *godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
			client.ClearCookies()
			userPool.Reset()
			agencyPool.Reset()
			adminPool.Reset()
			mail.Reset()
			return ctx, pgtest.Truncate(ctx, db)
		})
		initialize(sc)
	}
}

type license struct {
	authority    int
	renewalCount int
	number       int
}

var defaultLicense = license{authority: 27, renewalCount: 1, number: 12345}

var baseTime = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func insertAdmin(t require.TestingT, email string) uuid.UUID {
	sub := adminPool.AddAccount(email, password, mock.AccountOptions{OneTimeCode: true})
	return fixture.InsertAdmin(t, db, sub, email)
}

func loginAdmin(t require.TestingT) uuid.UUID {
	id := insertAdmin(t, "admin@example.com")
	var sub uuid.UUID
	require.NoError(t, db.GetContext(context.Background(), &sub, `SELECT cognito_sub FROM admins WHERE id = $1`, id))
	tokens := adminPool.IssueTokens(sub)
	client.SetCookie("admin_session", tokens.AccessToken)
	client.SetCookie("admin_refresh", tokens.RefreshToken)
	return id
}

type applicationOptions struct {
	storeName       string
	license         license
	managerEmail    string
	status          string
	reviewerID      uuid.UUID
	rejectionReason string
	createdAt       time.Time
}

func insertApplication(t require.TestingT, o *applicationOptions) uuid.UUID {
	a := fixture.StoreApplication{
		StoreName:           o.storeName,
		LicenseAuthority:    o.license.authority,
		LicenseRenewalCount: o.license.renewalCount,
		LicenseNumber:       o.license.number,
		ManagerEmail:        o.managerEmail,
		Status:              o.status,
		CreatedAt:           o.createdAt,
	}
	if a.StoreName == "" {
		a.StoreName = "十三駅前店"
	}
	if a.ManagerEmail == "" {
		a.ManagerEmail = "manager@example.com"
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = baseTime
	}
	if o.status != "pending" {
		reviewer := o.reviewerID
		if reviewer == uuid.Nil {
			reviewer = insertAdmin(t, "reviewer-"+uuid.NewString()+"@example.com")
		}
		a.ReviewerID = &reviewer
	}
	switch o.status {
	case "approved":
		storeID := fixture.InsertStore(t, db, a.StoreName)
		a.StoreID = &storeID
	case "rejected":
		reason := o.rejectionReason
		if reason == "" {
			reason = "免許番号を確認できませんでした"
		}
		a.RejectionReason = &reason
	}
	return fixture.InsertStoreApplication(t, db, &a)
}

type applicationRow struct {
	Status          string     `db:"status"`
	ReviewerID      *uuid.UUID `db:"reviewer_id"`
	ReviewedAt      *time.Time `db:"reviewed_at"`
	RejectionReason *string    `db:"rejection_reason"`
	StoreID         *uuid.UUID `db:"store_id"`
}

func selectApplication(t require.TestingT, id uuid.UUID) applicationRow {
	var r applicationRow
	require.NoError(t, db.GetContext(context.Background(), &r,
		`SELECT status, reviewer_id, reviewed_at, rejection_reason, store_id FROM applications WHERE id = $1`, id))
	return r
}

func count(t require.TestingT, query string, args ...any) int {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, query, args...))
	return n
}

func decodeApplication(res *apitest.Response, status int) apihttp.StoreApplication {
	res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.StoreApplication
	res.DecodeJSON(&body)
	return body
}
