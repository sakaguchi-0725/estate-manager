package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func TestNewPagination(t *testing.T) {
	intPtr := func(v int) *int { return &v }

	tests := []struct {
		name       string
		page       *int
		pageSize   *int
		wantLimit  int
		wantOffset int
	}{
		{name: "正常系: 指定がないとき1ページ目を20件で返す", wantLimit: 20, wantOffset: 0},
		{name: "正常系: 指定したページの開始位置を返す", page: intPtr(3), pageSize: intPtr(10), wantLimit: 10, wantOffset: 20},
		{name: "正常系: 100件を超える件数は100件として扱う", page: intPtr(2), pageSize: intPtr(101), wantLimit: 100, wantOffset: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := model.NewPagination(tt.page, tt.pageSize)

			assert.Equal(t, tt.wantLimit, p.Limit())
			assert.Equal(t, tt.wantOffset, p.Offset())
		})
	}
}
