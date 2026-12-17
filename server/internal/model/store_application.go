package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type StoreApplicationStatus string

const (
	Pending  StoreApplicationStatus = "pending"
	Approved StoreApplicationStatus = "approved"
	Rejected StoreApplicationStatus = "rejected"
)

type StoreApplication struct {
	ID               uuid.UUID              `db:"id"`
	StoreName        string                 `db:"store_name"`
	Address          string                 `db:"address"`
	License          License                `db:"license"`
	ManagerLastName  string                 `db:"manager_last_name"`
	ManagerFirstName string                 `db:"manager_first_name"`
	ManagerEmail     string                 `db:"manager_email"`
	Status           StoreApplicationStatus `db:"status"`
	ReviewerID       *uuid.UUID             `db:"reviewer_id"`
	ReviewedAt       *time.Time             `db:"reviewed_at"`
	RejectionReason  *string                `db:"rejection_reason"`
	StoreID          *uuid.UUID             `db:"store_id"`
	CreatedAt        time.Time              `db:"created_at"`
	UpdatedAt        time.Time              `db:"updated_at"`
}

func (a *StoreApplication) NewStore() Store {
	return Store{
		Name:    a.StoreName,
		Address: a.Address,
		License: a.License,
		Staffs: []Staff{{
			LastName:  a.ManagerLastName,
			FirstName: a.ManagerFirstName,
			Email:     a.ManagerEmail,
			Role:      Manager,
		}},
	}
}

func (a *StoreApplication) CheckPending() error {
	if a.Status != Pending {
		return apperr.Conflict("この申請は既に審査済みです")
	}
	return nil
}

func (a *StoreApplication) Approve(reviewerID, storeID uuid.UUID, now time.Time) error {
	if err := a.CheckPending(); err != nil {
		return err
	}
	a.Status = Approved
	a.ReviewerID = &reviewerID
	a.ReviewedAt = &now
	a.StoreID = &storeID
	return nil
}

func (a *StoreApplication) Reject(reviewerID uuid.UUID, reason string, now time.Time) error {
	if err := a.CheckPending(); err != nil {
		return err
	}
	a.Status = Rejected
	a.ReviewerID = &reviewerID
	a.ReviewedAt = &now
	a.RejectionReason = &reason
	return nil
}

func (a *StoreApplication) Validate() error {
	if a.StoreName == "" {
		return apperr.Invalid("店舗名を入力してください")
	}
	if a.Address == "" {
		return apperr.Invalid("住所を入力してください")
	}
	if err := a.License.Validate(); err != nil {
		return err
	}
	if a.ManagerLastName == "" || a.ManagerFirstName == "" {
		return apperr.Invalid("管理責任者の氏名を入力してください")
	}
	if a.ManagerEmail == "" {
		return apperr.Invalid("管理責任者のメールアドレスを入力してください")
	}
	return a.validateReview()
}

func (a *StoreApplication) validateReview() error {
	reviewed := a.ReviewerID != nil && a.ReviewedAt != nil
	switch a.Status {
	case Pending:
		if a.ReviewerID != nil || a.ReviewedAt != nil || a.RejectionReason != nil || a.StoreID != nil {
			return apperr.Invalid("審査中の申請に審査結果があります")
		}
	case Approved:
		if !reviewed || a.StoreID == nil || a.RejectionReason != nil {
			return apperr.Invalid("承認の審査結果が正しくありません")
		}
	case Rejected:
		if !reviewed || a.StoreID != nil {
			return apperr.Invalid("却下の審査結果が正しくありません")
		}
		if a.RejectionReason == nil || *a.RejectionReason == "" {
			return apperr.Invalid("却下理由を入力してください")
		}
	default:
		return apperr.Invalid("審査状態が正しくありません")
	}
	return nil
}
