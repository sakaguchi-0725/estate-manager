package model

import "github.com/sakaguchi-0725/estate-manager/server/internal/apperr"

const (
	minLicenseAuthority = 0
	maxLicenseAuthority = 47
)

type License struct {
	Authority    int `db:"authority"`
	RenewalCount int `db:"renewal_count"`
	Number       int `db:"number"`
}

func (l License) Validate() error {
	if l.Authority < minLicenseAuthority || l.Authority > maxLicenseAuthority {
		return apperr.Invalid("免許権者が正しくありません")
	}
	if l.RenewalCount < 1 {
		return apperr.Invalid("免許の更新回数は1以上で入力してください")
	}
	return nil
}
