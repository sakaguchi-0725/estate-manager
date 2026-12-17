package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func TestAuthStaff_CheckManager(t *testing.T) {
	tests := []struct {
		name     string
		role     model.StaffRole
		wantKind *apperr.Kind
	}{
		{name: "正常系: 管理責任者のとき通る", role: model.Manager},
		{name: "異常系: 一般のスタッフのとき拒否される", role: model.General, wantKind: new(apperr.KindForbidden)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := model.AuthStaff{Role: tt.role}.CheckManager()

			if tt.wantKind != nil {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, *tt.wantKind))
				return
			}
			require.NoError(t, err)
		})
	}
}
