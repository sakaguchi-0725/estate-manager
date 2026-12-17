package inquiry

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetInquiry(ctx context.Context, id uuid.UUID) (model.Inquiry, error)
	ListInquiries(ctx context.Context, f *Filter) ([]model.Inquiry, int, error)
	CreateInquiry(ctx context.Context, q *model.Inquiry) error
	GetProperty(ctx context.Context, id uuid.UUID) (model.Property, error)
	ListProperties(ctx context.Context, f *model.PropertyFilter) ([]model.Property, int, error)
	GetStore(ctx context.Context, id uuid.UUID) (model.Store, error)
}

type Filter struct {
	StoreID    uuid.UUID
	Pagination model.Pagination
}

type MailProvider interface {
	SendMail(ctx context.Context, to, subject, body string) error
}

type UseCase struct {
	store Store
	mail  MailProvider
}

func New(s Store, m MailProvider) *UseCase {
	return &UseCase{store: s, mail: m}
}

type InquiryOutput struct {
	ID           uuid.UUID
	PropertyID   uuid.UUID
	PropertyName string
	LastName     string
	FirstName    string
	Email        string
	Phone        *string
	Body         string
	CreatedAt    time.Time
}

func newInquiryOutput(q *model.Inquiry, propertyName string) InquiryOutput {
	return InquiryOutput{
		ID:           q.ID,
		PropertyID:   q.PropertyID,
		PropertyName: propertyName,
		LastName:     q.LastName,
		FirstName:    q.FirstName,
		Email:        q.Email,
		Phone:        q.Phone,
		Body:         q.Body,
		CreatedAt:    q.CreatedAt,
	}
}
