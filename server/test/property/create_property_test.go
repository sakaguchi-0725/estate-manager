package property_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type createProperty struct {
	storeID   uuid.UUID
	juso      int64
	kanzaki   int64
	imageIDs  []uuid.UUID
	invalid   []uuid.UUID
	res       *apitest.Response
	responses []*apitest.Response
}

func initializeCreateProperty(sc *godog.ScenarioContext) {
	s := &createProperty{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.storeID = insertStore(t)
		s.juso = insertStation(t, "十三")
		s.kanzaki = insertStation(t, "神崎川")
		s.imageIDs, s.invalid, s.responses = nil, nil, nil
		return ctx, nil
	})

	sc.Given(`^店舗スタッフとしてログインしている$`, s.loginStaff)
	sc.Given(`^10MB を超える画像、または JPEG・PNG 以外のファイルをアップロードした$`, s.uploadInvalidImages)
	sc.Given(`^ユーザーとしてログインしている$`, func(ctx context.Context) { _ = loginUser(godog.T(ctx)) })

	sc.When(`^物件情報・最寄り駅2件・画像3枚を指定して登録する$`, s.createWithImages)
	sc.When(`^画像を指定せずに登録する$`, s.createWithoutImages)
	sc.When(`^その画像を指定して登録する$`, s.createWithInvalidImages)
	sc.When(`^上限枚数を超える画像を指定して登録する$`, s.createWithTooManyImages)
	sc.When(`^物件を登録しようとする$`, s.createWithoutImages)

	sc.Then(`^自店舗の物件として非公開で登録される$`, s.registeredUnpublished)
	sc.Then(`^最寄り駅が徒歩分数とともに登録される$`, s.stationsRegistered)
	sc.Then(`^画像が縮小・圧縮して保存され、指定した順が表示順になる$`, s.imagesSaved)
	sc.Then(`^画像のない物件として登録される$`, s.registeredWithoutImages)
	sc.Then(`^画像の形式またはサイズが条件を満たさない旨が返る$`, s.invalidImages)
	sc.Then(`^画像の枚数が上限を超えている旨が返る$`, s.tooManyImages)
	sc.Then(`^物件は登録されない$`, s.notRegistered)
	sc.Then(`^拒否される$`, s.rejected)
}

func (s *createProperty) loginStaff(ctx context.Context) {
	loginStaff(godog.T(ctx), s.storeID)
}

func (s *createProperty) uploadInvalidImages(ctx context.Context) {
	t := godog.T(ctx)
	s.loginStaff(ctx)
	s.invalid = []uuid.UUID{upload(t, oversizedImage(t)), upload(t, encodeGIF(t))}
}

func (s *createProperty) request(imageIDs []uuid.UUID) apihttp.CreatePropertyRequest {
	req := apihttp.CreatePropertyRequest{
		Name: "メゾン十三", Address: "大阪市淀川区十三東1-1-1",
		Rent: 80000, ManagementFee: 5000, Deposit: 80000, KeyMoney: 0, Layout: "1LDK",
		NearestStations: apihttp.NearestStationsInput{
			{StationId: s.kanzaki, WalkMinutes: 12},
			{StationId: s.juso, WalkMinutes: 5},
		},
	}
	if imageIDs != nil {
		req.ImageIds = &imageIDs
	}
	return req
}

func (s *createProperty) create(ctx context.Context, imageIDs []uuid.UUID) {
	s.res = client.Post(godog.T(ctx), "/agency/properties", s.request(imageIDs))
}

func (s *createProperty) createWithImages(ctx context.Context) {
	t := godog.T(ctx)
	s.imageIDs = []uuid.UUID{
		upload(t, encodeJPEG(t, 3200, 2400)),
		upload(t, encodePNG(t, 1000, 2000)),
		upload(t, encodeJPEG(t, 800, 600)),
	}
	s.create(ctx, s.imageIDs)
}

func (s *createProperty) createWithoutImages(ctx context.Context) {
	s.create(ctx, nil)
}

func (s *createProperty) createWithInvalidImages(ctx context.Context) {
	for _, id := range s.invalid {
		s.create(ctx, []uuid.UUID{id})
		s.responses = append(s.responses, s.res)
	}
}

func (s *createProperty) createWithTooManyImages(ctx context.Context) {
	t := godog.T(ctx)
	ids := make([]uuid.UUID, 11)
	for i := range ids {
		ids[i] = upload(t, encodeJPEG(t, 10, 10))
	}
	s.create(ctx, ids)
}

func (s *createProperty) registeredUnpublished(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.UNPUBLISHED, body.Status)
	assert.Equal(t, "メゾン十三", body.Name)
	got := selectProperty(t, body.Id)
	assert.Equal(t, s.storeID, got.StoreID)
	assert.False(t, got.Published)
}

func (s *createProperty) stationsRegistered(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusCreated)
	assert.Equal(t, []apihttp.NearestStation{
		{StationId: s.juso, StationName: "十三", WalkMinutes: 5},
		{StationId: s.kanzaki, StationName: "神崎川", WalkMinutes: 12},
	}, body.NearestStations)
	assert.Equal(t, []stationRow{{s.juso, 5}, {s.kanzaki, 12}}, selectStations(t, body.Id))
}

func (s *createProperty) imagesSaved(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusCreated)
	rows := selectImages(t, body.Id)
	require.Len(t, rows, 3)
	assert.Equal(t, s.imageIDs, imageIDs(rows))

	gotIDs := make([]uuid.UUID, len(body.Images))
	for i, img := range body.Images {
		gotIDs[i] = img.Id
		assert.Equal(t, imageBaseURL+"/"+rows[i].StorageKey, img.Url)
	}
	assert.Equal(t, s.imageIDs, gotIDs)

	want := [][2]int{{1600, 1200}, {800, 1600}, {800, 600}}
	for i, r := range rows {
		assert.Regexp(t, `^properties/`+body.Id.String()+`/[0-9a-f-]+\.jpg$`, r.StorageKey)
		w, h, format := imageSize(t, r.StorageKey)
		got := [2]int{w, h}
		assert.Equal(t, want[i], got)
		assert.Equal(t, "jpeg", format)
	}
}

func (s *createProperty) registeredWithoutImages(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeAgencyProperty(s.res, http.StatusCreated)
	assert.Empty(t, body.Images)
	assert.Empty(t, selectImages(t, body.Id))
}

func (s *createProperty) invalidImages(ctx context.Context) {
	t := godog.T(ctx)
	require.Len(t, s.responses, 2)
	for _, res := range s.responses {
		assertError(res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
	}
	assert.Equal(t, 0, countProperties(t))
	assert.Empty(t, storage.Keys("properties/"))
}

func (s *createProperty) tooManyImages() {
	assertError(s.res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
}

func (s *createProperty) notRegistered(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, 0, countProperties(t))
	assert.Empty(t, storage.Keys("properties/"))
}

func (s *createProperty) rejected(ctx context.Context) {
	assertError(s.res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
	assert.Equal(godog.T(ctx), 0, countProperties(godog.T(ctx)))
}
