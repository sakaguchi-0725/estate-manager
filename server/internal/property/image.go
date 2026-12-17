package property

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"

	"github.com/google/uuid"
	"golang.org/x/image/draw"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const jpegQuality = 80

type newImage struct {
	uploadID   uuid.UUID
	storageKey string
}

func uploadKey(id uuid.UUID) string {
	return "uploads/" + id.String()
}

func propertyImageKey(propertyID uuid.UUID) string {
	return fmt.Sprintf("properties/%s/%s.jpg", propertyID, uuid.NewString())
}

func (u *UseCase) buildImages(p *model.Property, ids []uuid.UUID) ([]model.PropertyImage, []newImage) {
	images := make([]model.PropertyImage, 0, len(ids))
	var added []newImage
	for _, id := range ids {
		if img, ok := p.ImageByID(id); ok {
			images = append(images, img)
			continue
		}
		key := propertyImageKey(p.ID)
		images = append(images, model.PropertyImage{ID: id, StorageKey: key})
		added = append(added, newImage{uploadID: id, storageKey: key})
	}
	return images, added
}

func (u *UseCase) saveImages(ctx context.Context, added []newImage) ([]string, error) {
	saved := make([]string, 0, len(added))
	for _, img := range added {
		body, err := u.loadUpload(ctx, img.uploadID)
		if err != nil {
			return saved, err
		}
		resized, err := resize(body)
		if err != nil {
			return saved, err
		}
		if err := u.storage.PutObject(ctx, img.storageKey, resized, "image/jpeg"); err != nil {
			return saved, err
		}
		saved = append(saved, img.storageKey)
	}
	return saved, nil
}

func (u *UseCase) loadUpload(ctx context.Context, id uuid.UUID) ([]byte, error) {
	key := uploadKey(id)
	size, err := u.storage.StatObject(ctx, key)
	if err != nil {
		if apperr.IsKind(err, apperr.KindNotFound) {
			return nil, apperr.Invalid("アップロードされていない画像が含まれています")
		}
		return nil, err
	}
	err = model.ValidateImageSize(size)
	if err != nil {
		return nil, err
	}

	body, err := u.storage.GetObject(ctx, key)
	if err != nil {
		return nil, err
	}
	_, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		format = ""
	}
	err = model.UploadedImage{Size: int64(len(body)), Format: model.ImageFormat(format)}.Validate()
	if err != nil {
		return nil, err
	}
	return body, nil
}

func resize(body []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, apperr.Invalid("画像を読み込めませんでした").Wrap(err)
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > model.MaxImageLongSide {
		w = w * model.MaxImageLongSide / long
		h = h * model.MaxImageLongSide / long
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("property.resize: %w", err)
	}
	return buf.Bytes(), nil
}

func (u *UseCase) deleteObjects(ctx context.Context, keys []string) error {
	var errs []error
	for _, key := range keys {
		if err := u.storage.DeleteObject(ctx, key); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
