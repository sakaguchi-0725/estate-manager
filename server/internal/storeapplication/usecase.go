package storeapplication

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Filter struct {
	Status           *model.StoreApplicationStatus
	LicenseAuthority *int
	LicenseNumber    *int
	Pagination       model.Pagination
}

type Store interface {
	GetStoreApplication(ctx context.Context, id uuid.UUID) (model.StoreApplication, error)
	GetStoreApplicationForUpdate(ctx context.Context, id uuid.UUID) (model.StoreApplication, error)
	ListStoreApplications(ctx context.Context, f *Filter) ([]model.StoreApplication, int, error)
	CreateStoreApplication(ctx context.Context, a *model.StoreApplication) error
	UpdateStoreApplication(ctx context.Context, a *model.StoreApplication) error
	GetStoreByStaffEmail(ctx context.Context, email string) (model.Store, error)
	CreateStore(ctx context.Context, s *model.Store) error
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type AuthProvider interface {
	CreateAccount(ctx context.Context, email string) (uuid.UUID, error)
	DeleteAccount(ctx context.Context, sub uuid.UUID) error
}

type MailProvider interface {
	SendMail(ctx context.Context, to, subject, body string) error
}

type UseCase struct {
	store Store
	auth  AuthProvider
	mail  MailProvider
	now   func() time.Time
}

func New(s Store, a AuthProvider, m MailProvider) *UseCase {
	return &UseCase{store: s, auth: a, mail: m, now: time.Now}
}

type StoreApplicationOutput struct {
	ID                  uuid.UUID
	StoreName           string
	Address             string
	LicenseAuthority    int
	LicenseRenewalCount int
	LicenseNumber       int
	ManagerLastName     string
	ManagerFirstName    string
	ManagerEmail        string
	Status              string
	ReviewerID          *uuid.UUID
	ReviewedAt          *time.Time
	RejectionReason     *string
	StoreID             *uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func newStoreApplicationOutput(a *model.StoreApplication) StoreApplicationOutput {
	return StoreApplicationOutput{
		ID:                  a.ID,
		StoreName:           a.StoreName,
		Address:             a.Address,
		LicenseAuthority:    a.License.Authority,
		LicenseRenewalCount: a.License.RenewalCount,
		LicenseNumber:       a.License.Number,
		ManagerLastName:     a.ManagerLastName,
		ManagerFirstName:    a.ManagerFirstName,
		ManagerEmail:        a.ManagerEmail,
		Status:              string(a.Status),
		ReviewerID:          a.ReviewerID,
		ReviewedAt:          a.ReviewedAt,
		RejectionReason:     a.RejectionReason,
		StoreID:             a.StoreID,
		CreatedAt:           a.CreatedAt,
		UpdatedAt:           a.UpdatedAt,
	}
}
