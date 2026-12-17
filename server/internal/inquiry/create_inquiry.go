package inquiry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const notificationSubject = "物件へのお問い合わせがありました"

var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

type CreateInquiryInput struct {
	PropertyID uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Phone      *string
	Body       string
}

func (u *UseCase) CreateInquiry(ctx context.Context, in *CreateInquiryInput) (InquiryOutput, error) {
	p, err := u.store.GetProperty(ctx, in.PropertyID)
	if err != nil {
		return InquiryOutput{}, err
	}
	if err := p.CheckPublished(); err != nil {
		return InquiryOutput{}, err
	}

	q := model.Inquiry{
		PropertyID: p.ID,
		LastName:   in.LastName,
		FirstName:  in.FirstName,
		Email:      in.Email,
		Phone:      in.Phone,
		Body:       in.Body,
	}
	if a, ok := model.AuthUserFromContext(ctx); ok && a.Registered() {
		q.UserID = &a.ID
	}
	if err := q.Validate(); err != nil {
		return InquiryOutput{}, err
	}
	if err := u.store.CreateInquiry(ctx, &q); err != nil {
		return InquiryOutput{}, err
	}

	u.notify(ctx, &p, &q)
	return newInquiryOutput(&q, p.Name), nil
}

func (u *UseCase) notify(ctx context.Context, p *model.Property, q *model.Inquiry) {
	st, err := u.store.GetStore(ctx, p.StoreID)
	if err != nil {
		slog.WarnContext(ctx, "get store for inquiry notification", "inquiry_id", q.ID, "error", err)
		return
	}
	body := notificationBody(p, q)
	for _, staff := range st.Staffs {
		if err := u.mail.SendMail(ctx, staff.Email, notificationSubject, body); err != nil {
			slog.WarnContext(ctx, "send inquiry notification", "inquiry_id", q.ID, "staff_id", staff.ID, "error", err)
		}
	}
}

func notificationBody(p *model.Property, q *model.Inquiry) string {
	return fmt.Sprintf("物件へのお問い合わせがありました。\n\n物件名: %s\n送信日時: %s\n\n管理画面の問い合わせ一覧から内容を確認してください。\n",
		p.Name, q.CreatedAt.In(jst).Format("2006/01/02 15:04"))
}
