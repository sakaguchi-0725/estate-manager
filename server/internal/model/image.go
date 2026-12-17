package model

import "github.com/sakaguchi-0725/estate-manager/server/internal/apperr"

const (
	MaxImageSize     = 10 << 20
	MaxImageLongSide = 1600
)

type ImageFormat string

const (
	JPEG ImageFormat = "jpeg"
	PNG  ImageFormat = "png"
)

type UploadedImage struct {
	Size   int64
	Format ImageFormat
}

func ValidateImageSize(size int64) error {
	if size > MaxImageSize {
		return apperr.Invalid("画像は1枚%dMBまでです", MaxImageSize>>20)
	}
	return nil
}

func (i UploadedImage) Validate() error {
	if err := ValidateImageSize(i.Size); err != nil {
		return err
	}
	if i.Format != JPEG && i.Format != PNG {
		return apperr.Invalid("画像は JPEG または PNG にしてください")
	}
	return nil
}
