package inquiry_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/inquiry"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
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
	baseTime   = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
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
		InquiryHandler: apihttp.NewInquiryHandler(inquiry.New(db, mail)),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, scenario(initializeSendInquiry), "send-inquiry.feature")
	featuretest.Run(t, scenario(initializeGetInquiries), "get-inquiries.feature")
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

type shop struct {
	id      uuid.UUID
	station int64
	staffs  []string
}

func insertShop(t require.TestingT, name string, staffs int) shop {
	s := shop{id: fixture.InsertStore(t, db, name), station: fixture.InsertStation(t, db, name+"駅")}
	for i := range staffs {
		email := uuid.NewString() + "@example.com"
		role := "general"
		if i == 0 {
			role = "manager"
		}
		fixture.InsertStaff(t, db, &fixture.Staff{
			StoreID: s.id, CognitoSub: agencyPool.AddAccount(email, password, mock.AccountOptions{}),
			LastName: "鈴木", FirstName: "一郎", Email: email, Role: role,
		})
		s.staffs = append(s.staffs, email)
	}
	return s
}

func (s shop) insertProperty(t require.TestingT, name string, published bool) uuid.UUID {
	return fixture.InsertProperty(t, db, &fixture.Property{
		StoreID: s.id, Name: name, Rent: 80000, Layout: "1LDK", Published: published,
		Stations: []fixture.NearestStation{{StationID: s.station, WalkMinutes: 5}}, CreatedAt: baseTime,
	})
}

func (s shop) loginStaff(t require.TestingT) {
	email := uuid.NewString() + "@example.com"
	sub := agencyPool.AddAccount(email, password, mock.AccountOptions{})
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: s.id, CognitoSub: sub, LastName: "鈴木", FirstName: "一郎", Email: email, Role: "general",
	})
	tokens := agencyPool.IssueTokens(sub)
	client.SetCookie("agency_session", tokens.AccessToken)
	client.SetCookie("agency_refresh", tokens.RefreshToken)
}

func loginUser(t require.TestingT) uuid.UUID {
	email := "user-" + uuid.NewString() + "@example.com"
	sub := userPool.AddAccount(email, password, mock.AccountOptions{})
	id := fixture.InsertUser(t, db, &fixture.User{
		CognitoSub: sub, LastName: "佐藤", FirstName: "花子", Email: email, Phone: "080-1111-2222",
	})
	tokens := userPool.IssueTokens(sub)
	client.SetCookie("user_session", tokens.AccessToken)
	client.SetCookie("user_refresh", tokens.RefreshToken)
	return id
}

type inquiryRow struct {
	ID        uuid.UUID  `db:"id"`
	UserID    *uuid.UUID `db:"user_id"`
	LastName  string     `db:"last_name"`
	Body      string     `db:"body"`
	CreatedAt time.Time  `db:"created_at"`
}

func selectInquiries(t require.TestingT) []inquiryRow {
	var rows []inquiryRow
	require.NoError(t, db.SelectContext(context.Background(), &rows,
		`SELECT id, user_id, last_name, body, created_at FROM inquiries ORDER BY created_at`))
	return rows
}

func assertError(res *apitest.Response, status int, code apperr.ErrCode) {
	res.AssertStatus(status).AssertConformsToSpec().AssertErrorCode(code)
}

func assertUnauthenticated(res *apitest.Response) {
	assertError(res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}
