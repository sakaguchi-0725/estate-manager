package storeapplication_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type submitApplication struct {
	existingID uuid.UUID
	res        *apitest.Response
}

func initializeSubmitApplication(sc *godog.ScenarioContext) {
	s := &submitApplication{}

	sc.Given(`^ログインしていない$`, client.ClearCookies)
	sc.Given(`^同じ免許番号の申請が却下されている$`, s.rejected)
	sc.Given(`^同じ免許番号で別の店舗の申請が承認されている$`, s.approved)

	sc.When(`^店舗名・住所・免許番号・管理責任者の姓・名・メールアドレスを送って申請する$`, s.submit)
	sc.When(`^同じ免許番号で申請する$`, s.submit)

	sc.Then(`^申請が審査中として申請日時とともに記録される$`, s.recordedAsPending)
	sc.Then(`^新しい申請が審査中として記録される$`, s.newPending)
	sc.Then(`^却下された申請はそのまま残る$`, s.rejectedRemains)
}

func (s *submitApplication) rejected(ctx context.Context) {
	s.existingID = insertApplication(godog.T(ctx), &applicationOptions{license: defaultLicense, status: "rejected"})
}

func (s *submitApplication) approved(ctx context.Context) {
	s.existingID = insertApplication(godog.T(ctx), &applicationOptions{
		storeName: "梅田店", license: defaultLicense, managerEmail: "umeda@example.com", status: "approved",
	})
}

func (s *submitApplication) submit(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/agency/store-applications", apihttp.AgencyCreateStoreApplicationRequest{
		StoreName:           "十三駅前店",
		Address:             "大阪市淀川区十三本町1-1-1",
		LicenseAuthority:    defaultLicense.authority,
		LicenseRenewalCount: defaultLicense.renewalCount,
		LicenseNumber:       defaultLicense.number,
		ManagerLastName:     "山田",
		ManagerFirstName:    "太郎",
		ManagerEmail:        openapi_types.Email("manager@example.com"),
	})
}

func (s *submitApplication) recordedAsPending(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeApplication(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.StoreApplicationStatus("PENDING"), body.Status)
	assert.Equal(t, "十三駅前店", body.StoreName)
	assert.Equal(t, "manager@example.com", string(body.ManagerEmail))
	assert.False(t, body.CreatedAt.IsZero())

	row := selectApplication(t, body.Id)
	assert.Equal(t, "pending", row.Status)
	assert.Nil(t, row.ReviewerID)
	assert.Nil(t, row.StoreID)
}

func (s *submitApplication) newPending(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeApplication(s.res, http.StatusCreated)
	require.NotEqual(t, s.existingID, body.Id)
	assert.Equal(t, apihttp.StoreApplicationStatus("PENDING"), body.Status)
	assert.Equal(t, "pending", selectApplication(t, body.Id).Status)
	assert.Equal(t, 2, count(t, `SELECT count(*) FROM applications WHERE license_authority = $1 AND license_number = $2`,
		defaultLicense.authority, defaultLicense.number))
}

func (s *submitApplication) rejectedRemains(ctx context.Context) {
	row := selectApplication(godog.T(ctx), s.existingID)
	assert.Equal(godog.T(ctx), "rejected", row.Status)
	assert.NotNil(godog.T(ctx), row.RejectionReason)
}
