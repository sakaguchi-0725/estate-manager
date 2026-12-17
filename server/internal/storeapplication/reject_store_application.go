package storeapplication

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type RejectStoreApplicationInput struct {
	ID              uuid.UUID
	RejectionReason string
}

func (u *UseCase) RejectStoreApplication(ctx context.Context, in RejectStoreApplicationInput) (StoreApplicationOutput, error) {
	authAdmin, ok := model.AuthAdminFromContext(ctx)
	if !ok {
		return StoreApplicationOutput{}, apperr.Unauthorized("ログインしてください")
	}

	var a model.StoreApplication
	err := u.store.WithTx(ctx, func(ctx context.Context) error {
		var err error
		a, err = u.store.GetStoreApplicationForUpdate(ctx, in.ID)
		if err != nil {
			return err
		}
		if err := a.Reject(authAdmin.ID, in.RejectionReason, u.now()); err != nil {
			return err
		}
		if err := a.Validate(); err != nil {
			return err
		}
		return u.store.UpdateStoreApplication(ctx, &a)
	})
	if err != nil {
		return StoreApplicationOutput{}, err
	}

	if err := u.mail.SendMail(ctx, a.ManagerEmail, rejectionSubject, rejectionBody(&a)); err != nil {
		slog.WarnContext(ctx, "rejection mail not sent", "error", err, "store_application_id", a.ID)
	}
	return newStoreApplicationOutput(&a), nil
}

const rejectionSubject = "【estate-manager】利用申請の審査結果のお知らせ"

func rejectionBody(a *model.StoreApplication) string {
	return fmt.Sprintf(`%s %s 様

%s の利用申請につきまして、審査の結果、今回は承認を見送らせていただきました。

■ 理由
%s

内容を見直したうえで、あらためて申請いただけます。
`, a.ManagerLastName, a.ManagerFirstName, a.StoreName, *a.RejectionReason)
}
