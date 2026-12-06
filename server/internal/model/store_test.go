package model_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func staff(email string, role model.StaffRole) model.Staff {
	return model.Staff{ID: uuid.New(), LastName: "山田", FirstName: "太郎", Email: email, Role: role}
}

func TestStore_Validate(t *testing.T) {
	license := model.License{Authority: 27, RenewalCount: 2, Number: 10001}
	manager := staff("yamada@example.com", model.StaffRoleManager)
	general := staff("suzuki@example.com", model.StaffRoleGeneral)

	tests := []struct {
		name      string
		storeName string
		license   model.License
		staffs    []model.Staff
		wantKind  *apperr.Kind
	}{
		{
			name:      "正常系: 管理責任者1人と一般スタッフで通る",
			storeName: "みどり不動産 十三店", license: license, staffs: []model.Staff{manager, general},
		},
		{
			name:      "異常系: 店舗名が空のときエラーになる",
			storeName: "", license: license, staffs: []model.Staff{manager},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: 免許権者が48のときエラーになる",
			storeName: "みどり不動産 十三店", license: model.License{Authority: 48, RenewalCount: 2, Number: 10001}, staffs: []model.Staff{manager},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: 免許の更新回数が0のときエラーになる",
			storeName: "みどり不動産 十三店", license: model.License{Authority: 27, RenewalCount: 0, Number: 10001}, staffs: []model.Staff{manager},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: 管理責任者がいないときエラーになる",
			storeName: "みどり不動産 十三店", license: license, staffs: []model.Staff{general},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: 管理責任者が2人のときエラーになる",
			storeName: "みどり不動産 十三店", license: license,
			staffs:   []model.Staff{manager, staff("suzuki@example.com", model.StaffRoleManager)},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: 区分が定義外のときエラーになる",
			storeName: "みどり不動産 十三店", license: license,
			staffs:   []model.Staff{manager, staff("suzuki@example.com", "owner")},
			wantKind: new(apperr.KindInvalid),
		},
		{
			name:      "異常系: スタッフのメールアドレスが重複するときエラーになる",
			storeName: "みどり不動産 十三店", license: license,
			staffs:   []model.Staff{manager, staff("yamada@example.com", model.StaffRoleGeneral)},
			wantKind: new(apperr.KindConflict),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := model.Store{
				Name:    tt.storeName,
				Address: "大阪市淀川区十三本町1-2-3",
				License: tt.license,
				Staffs:  tt.staffs,
			}

			err := s.Validate()

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestStore_RemoveStaff(t *testing.T) {
	manager := staff("yamada@example.com", model.StaffRoleManager)
	general := staff("suzuki@example.com", model.StaffRoleGeneral)

	tests := []struct {
		name       string
		target     uuid.UUID
		wantStaffs []model.Staff
		wantKind   *apperr.Kind
	}{
		{name: "正常系: 一般スタッフを削除できる", target: general.ID, wantStaffs: []model.Staff{manager}},
		{name: "異常系: 管理責任者を指定したとき拒否される", target: manager.ID, wantStaffs: []model.Staff{manager, general}, wantKind: new(apperr.KindForbidden)},
		{name: "異常系: 存在しないスタッフを指定したとき見つからない", target: uuid.New(), wantStaffs: []model.Staff{manager, general}, wantKind: new(apperr.KindNotFound)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := model.Store{
				Name:    "みどり不動産 十三店",
				Address: "大阪市淀川区十三本町1-2-3",
				License: model.License{Authority: 27, RenewalCount: 2, Number: 10001},
				Staffs:  []model.Staff{manager, general},
			}

			err := s.RemoveStaff(tt.target)

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantStaffs, s.Staffs)
		})
	}
}
