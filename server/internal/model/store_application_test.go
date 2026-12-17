package model_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func newApplication(status model.StoreApplicationStatus) model.StoreApplication {
	return model.StoreApplication{
		StoreName:        "みどり不動産 十三店",
		Address:          "大阪市淀川区十三本町1-2-3",
		License:          model.License{Authority: 27, RenewalCount: 2, Number: 10001},
		ManagerLastName:  "山田",
		ManagerFirstName: "太郎",
		ManagerEmail:     "yamada@example.com",
		Status:           status,
	}
}

func TestStoreApplication_Approve(t *testing.T) {
	reviewerID, storeID, now := uuid.New(), uuid.New(), time.Now()

	tests := []struct {
		name    string
		status  model.StoreApplicationStatus
		wantErr bool
	}{
		{name: "正常系: 審査中の申請を承認できる", status: model.Pending},
		{name: "異常系: 承認済みの申請は承認できない", status: model.Approved, wantErr: true},
		{name: "異常系: 却下済みの申請は承認できない", status: model.Rejected, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newApplication(tt.status)

			err := a.Approve(reviewerID, storeID, now)

			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, apperr.KindConflict))
				assert.Equal(t, tt.status, a.Status)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, model.Approved, a.Status)
			assert.Equal(t, &reviewerID, a.ReviewerID)
			assert.Equal(t, &now, a.ReviewedAt)
			assert.Equal(t, &storeID, a.StoreID)
			assert.NoError(t, a.Validate())
		})
	}
}

func TestStoreApplication_Reject(t *testing.T) {
	reviewerID, now := uuid.New(), time.Now()
	reason := "宅建業の免許番号を確認できない"

	tests := []struct {
		name    string
		status  model.StoreApplicationStatus
		wantErr bool
	}{
		{name: "正常系: 審査中の申請を却下できる", status: model.Pending},
		{name: "異常系: 承認済みの申請は却下できない", status: model.Approved, wantErr: true},
		{name: "異常系: 却下済みの申請は却下できない", status: model.Rejected, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newApplication(tt.status)

			err := a.Reject(reviewerID, reason, now)

			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, apperr.KindConflict))
				assert.Equal(t, tt.status, a.Status)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, model.Rejected, a.Status)
			assert.Equal(t, &reviewerID, a.ReviewerID)
			assert.Equal(t, &now, a.ReviewedAt)
			assert.Equal(t, &reason, a.RejectionReason)
			assert.NoError(t, a.Validate())
		})
	}
}

func TestStoreApplication_Validate(t *testing.T) {
	license := model.License{Authority: 27, RenewalCount: 2, Number: 10001}
	reviewerID, storeID, now := uuid.New(), uuid.New(), time.Now()
	reason, empty := "宅建業の免許番号を確認できない", ""

	tests := []struct {
		name            string
		storeName       string
		managerEmail    string
		license         model.License
		status          model.StoreApplicationStatus
		reviewerID      *uuid.UUID
		reviewedAt      *time.Time
		rejectionReason *string
		storeID         *uuid.UUID
		wantErr         bool
	}{
		{
			name:      "正常系: 審査中の申請が通る",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Pending,
		},
		{
			name:      "正常系: 承認の申請が通る",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Approved, reviewerID: &reviewerID, reviewedAt: &now, storeID: &storeID,
		},
		{
			name:      "正常系: 却下の申請が通る",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Rejected, reviewerID: &reviewerID, reviewedAt: &now, rejectionReason: &reason,
		},
		{
			name:      "異常系: 店舗名が空のときエラーになる",
			storeName: "", managerEmail: "yamada@example.com", license: license,
			status: model.Pending, wantErr: true,
		},
		{
			name:      "異常系: 管理責任者のメールアドレスが空のときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "", license: license,
			status: model.Pending, wantErr: true,
		},
		{
			name:      "異常系: 免許権者が負のときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: model.License{Authority: -1, RenewalCount: 2, Number: 10001},
			status: model.Pending, wantErr: true,
		},
		{
			name:      "異常系: 審査状態が定義外のときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: "canceled", wantErr: true,
		},
		{
			name:      "異常系: 審査中なのに審査者があるときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Pending, reviewerID: &reviewerID, wantErr: true,
		},
		{
			name:      "異常系: 承認なのに店舗がないときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Approved, reviewerID: &reviewerID, reviewedAt: &now, wantErr: true,
		},
		{
			name:      "異常系: 却下なのに店舗があるときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Rejected, reviewerID: &reviewerID, reviewedAt: &now, rejectionReason: &reason, storeID: &storeID,
			wantErr: true,
		},
		{
			name:      "異常系: 却下理由が空のときエラーになる",
			storeName: "みどり不動産 十三店", managerEmail: "yamada@example.com", license: license,
			status: model.Rejected, reviewerID: &reviewerID, reviewedAt: &now, rejectionReason: &empty,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := model.StoreApplication{
				StoreName:        tt.storeName,
				Address:          "大阪市淀川区十三本町1-2-3",
				License:          tt.license,
				ManagerLastName:  "山田",
				ManagerFirstName: "太郎",
				ManagerEmail:     tt.managerEmail,
				Status:           tt.status,
				ReviewerID:       tt.reviewerID,
				ReviewedAt:       tt.reviewedAt,
				RejectionReason:  tt.rejectionReason,
				StoreID:          tt.storeID,
			}

			err := a.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, apperr.KindInvalid))
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestStoreApplication_NewStore(t *testing.T) {
	t.Run("正常系: 申請内容から管理責任者のいる店舗を作れる", func(t *testing.T) {
		a := newApplication(model.Pending)

		s := a.NewStore()

		require.NoError(t, s.Validate())
		assert.Equal(t, a.StoreName, s.Name)
		assert.Equal(t, a.License, s.License)
		require.Len(t, s.Staffs, 1)
		assert.Equal(t, a.ManagerEmail, s.Staffs[0].Email)
		assert.Equal(t, model.Manager, s.Staffs[0].Role)
	})
}

func TestStoreApplication_CheckPending(t *testing.T) {
	tests := []struct {
		name    string
		status  model.StoreApplicationStatus
		wantErr bool
	}{
		{name: "正常系: 審査中の申請は審査できる", status: model.Pending},
		{name: "異常系: 承認済みの申請は審査できない", status: model.Approved, wantErr: true},
		{name: "異常系: 却下済みの申請は審査できない", status: model.Rejected, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newApplication(tt.status)

			err := a.CheckPending()

			if tt.wantErr {
				assert.True(t, apperr.IsKind(err, apperr.KindConflict))
				return
			}
			assert.NoError(t, err)
		})
	}
}
