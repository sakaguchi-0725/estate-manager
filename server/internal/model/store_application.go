package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type StoreApplicationStatus string

const (
	StoreApplicationStatusPending  StoreApplicationStatus = "pending"
	StoreApplicationStatusApproved StoreApplicationStatus = "approved"
	StoreApplicationStatusRejected StoreApplicationStatus = "rejected"
)

type StoreApplication struct {
	ID               uuid.UUID
	StoreName        string
	Address          string
	License          License
	ManagerLastName  string
	ManagerFirstName string
	ManagerEmail     string
	Status           StoreApplicationStatus
	ReviewerID       *uuid.UUID
	ReviewedAt       *time.Time
	RejectionReason  *string
	StoreID          *uuid.UUID
	CreatedAt        time.Time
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
			Role:      StaffRoleManager,
		}},
	}
}

func (a *StoreApplication) Approve(reviewerID, storeID uuid.UUID, now time.Time) error {
	if a.Status != StoreApplicationStatusPending {
		return apperr.Conflict("この申請は既に審査済みです")
	}
	a.Status = StoreApplicationStatusApproved
	a.ReviewerID = &reviewerID
	a.ReviewedAt = &now
	a.StoreID = &storeID
	return nil
}

func (a *StoreApplication) Reject(reviewerID uuid.UUID, reason string, now time.Time) error {
	if a.Status != StoreApplicationStatusPending {
		return apperr.Conflict("この申請は既に審査済みです")
	}
	a.Status = StoreApplicationStatusRejected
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
	case StoreApplicationStatusPending:
		if a.ReviewerID != nil || a.ReviewedAt != nil || a.RejectionReason != nil || a.StoreID != nil {
			return apperr.Invalid("審査中の申請に審査結果があります")
		}
	case StoreApplicationStatusApproved:
		if !reviewed || a.StoreID == nil || a.RejectionReason != nil {
			return apperr.Invalid("承認の審査結果が正しくありません")
		}
	case StoreApplicationStatusRejected:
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
