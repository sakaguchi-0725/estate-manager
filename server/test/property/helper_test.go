package property_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

func loginStaff(t require.TestingT, storeID uuid.UUID) {
	email := "staff-" + uuid.NewString() + "@example.com"
	sub := agencyPool.AddAccount(email, password, mock.AccountOptions{})
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: storeID, CognitoSub: sub, LastName: "鈴木", FirstName: "一郎", Email: email, Role: "manager",
	})
	tokens := agencyPool.IssueTokens(sub)
	client.SetCookie("agency_session", tokens.AccessToken)
	client.SetCookie("agency_refresh", tokens.RefreshToken)
}

func loginUser(t require.TestingT) uuid.UUID {
	email := "user-" + uuid.NewString() + "@example.com"
	sub := userPool.AddAccount(email, password, mock.AccountOptions{})
	id := fixture.InsertUser(t, db, &fixture.User{
		CognitoSub: sub, LastName: "佐藤", FirstName: "花子", Email: email, Phone: "080-1111-2222",
	})
	tokens := userPool.IssueTokens(sub)
	client.SetCookie("user_session", tokens.AccessToken)
	client.SetCookie("user_refresh", tokens.RefreshToken)
	return id
}

func encodeJPEG(t require.TestingT, w, h int) []byte {
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, solid(w, h), nil))
	return buf.Bytes()
}

func encodePNG(t require.TestingT, w, h int) []byte {
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, solid(w, h)))
	return buf.Bytes()
}

func encodeGIF(t require.TestingT) []byte {
	var buf bytes.Buffer
	require.NoError(t, gif.Encode(&buf, solid(100, 100), nil))
	return buf.Bytes()
}

func oversizedImage(t require.TestingT) []byte {
	return append(encodeJPEG(t, 100, 100), make([]byte, 10<<20)...)
}

func solid(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	return img
}

func upload(t godog.TestingT, body []byte) uuid.UUID {
	res := client.Post(t, "/agency/image-uploads", nil)
	res.AssertStatus(http.StatusCreated).AssertConformsToSpec()
	var out apihttp.ImageUpload
	res.DecodeJSON(&out)
	assert.Contains(t, out.Url, "uploads/"+out.Id.String())
	storage.Put("uploads/"+out.Id.String(), body)
	return out.Id
}

func imageSize(t require.TestingT, key string) (int, int, string) {
	body, ok := storage.Object(key)
	require.True(t, ok, key)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
	require.NoError(t, err)
	return cfg.Width, cfg.Height, format
}

type imageRow struct {
	ID           uuid.UUID `db:"id"`
	StorageKey   string    `db:"storage_key"`
	DisplayOrder int       `db:"display_order"`
}

func selectImages(t require.TestingT, propertyID uuid.UUID) []imageRow {
	var rows []imageRow
	require.NoError(t, db.SelectContext(context.Background(), &rows,
		`SELECT id, storage_key, display_order FROM property_images WHERE property_id = $1 ORDER BY display_order`, propertyID))
	return rows
}

type stationRow struct {
	StationID   int64 `db:"station_id"`
	WalkMinutes int   `db:"walk_minutes"`
}

func selectStations(t require.TestingT, propertyID uuid.UUID) []stationRow {
	var rows []stationRow
	require.NoError(t, db.SelectContext(context.Background(), &rows,
		`SELECT station_id, walk_minutes FROM property_stations WHERE property_id = $1 ORDER BY walk_minutes`, propertyID))
	return rows
}

type propertyRow struct {
	StoreID   uuid.UUID `db:"store_id"`
	Rent      int       `db:"rent"`
	Published bool      `db:"published"`
}

func selectProperty(t require.TestingT, id uuid.UUID) propertyRow {
	var r propertyRow
	require.NoError(t, db.GetContext(context.Background(), &r,
		`SELECT store_id, rent, published FROM properties WHERE id = $1`, id))
	return r
}

func countProperties(t require.TestingT) int {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, `SELECT count(*) FROM properties`))
	return n
}

func decodeAgencyProperty(res *apitest.Response, status int) apihttp.AgencyProperty {
	res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.AgencyProperty
	res.DecodeJSON(&body)
	return body
}

func assertError(res *apitest.Response, status int, code apperr.ErrCode) {
	res.AssertStatus(status).AssertConformsToSpec().AssertErrorCode(code)
}

func imageIDs(rows []imageRow) []uuid.UUID {
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids
}
