package model

import (
	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type StaffRole string

const (
	StaffRoleManager StaffRole = "manager"
	StaffRoleGeneral StaffRole = "general"
)

func (r StaffRole) Valid() bool {
	return r == StaffRoleManager || r == StaffRoleGeneral
}

type Store struct {
	ID      uuid.UUID
	Name    string
	Address string
	License License
	Staffs  []Staff
}

type Staff struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Role       StaffRole
}

func (s *Store) RemoveStaff(id uuid.UUID) error {
	for i, st := range s.Staffs {
		if st.ID != id {
			continue
		}
		if st.Role == StaffRoleManager {
			return apperr.Forbidden("管理責任者は削除できません")
		}
		s.Staffs = append(s.Staffs[:i], s.Staffs[i+1:]...)
		return nil
	}
	return apperr.NotFound("スタッフが見つかりません")
}

func (s *Store) Validate() error {
	if s.Name == "" {
		return apperr.Invalid("店舗名を入力してください")
	}
	if s.Address == "" {
		return apperr.Invalid("住所を入力してください")
	}
	if err := s.License.Validate(); err != nil {
		return err
	}
	return s.validateStaffs()
}

func (s *Store) validateStaffs() error {
	managers := 0
	emails := make(map[string]struct{}, len(s.Staffs))
	for _, st := range s.Staffs {
		if err := st.Validate(); err != nil {
			return err
		}
		if st.Role == StaffRoleManager {
			managers++
		}
		if _, ok := emails[st.Email]; ok {
			return apperr.AlreadyExists("このメールアドレスは既に使われています")
		}
		emails[st.Email] = struct{}{}
	}
	if managers != 1 {
		return apperr.Invalid("管理責任者は1店舗に1人です")
	}
	return nil
}

func (s *Staff) Validate() error {
	if s.LastName == "" || s.FirstName == "" {
		return apperr.Invalid("氏名を入力してください")
	}
	if s.Email == "" {
		return apperr.Invalid("メールアドレスを入力してください")
	}
	if !s.Role.Valid() {
		return apperr.Invalid("スタッフの区分が正しくありません")
	}
	return nil
}
