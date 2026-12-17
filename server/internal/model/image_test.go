package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func TestUploadedImage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		image   model.UploadedImage
		wantErr bool
	}{
		{name: "正常系: 10MB の JPEG は通る", image: model.UploadedImage{Size: model.MaxImageSize, Format: model.JPEG}},
		{name: "正常系: PNG は通る", image: model.UploadedImage{Size: 1, Format: model.PNG}},
		{name: "異常系: 10MB を超えるときエラーになる", image: model.UploadedImage{Size: model.MaxImageSize + 1, Format: model.JPEG}, wantErr: true},
		{name: "異常系: GIF のときエラーになる", image: model.UploadedImage{Size: 1, Format: "gif"}, wantErr: true},
		{name: "異常系: 画像として読めないときエラーになる", image: model.UploadedImage{Size: 1, Format: ""}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.image.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, apperr.IsKind(err, apperr.KindInvalid))
				return
			}
			require.NoError(t, err)
		})
	}
}
