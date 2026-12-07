package property_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

func TestListProperties(t *testing.T) {
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	t.Run("正常系: 条件に合う公開中の物件がある場合、その物件と件数が返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		storeID := insertStore(t)
		juso := insertStation(t, "十三")
		target := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "十三グリーンハイツ 201", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})
		insertProperty(t, &propertyFixture{
			storeID: storeID, name: "賃料が上限を超える", rent: 120000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})
		insertProperty(t, &propertyFixture{
			storeID: storeID, name: "間取りが違う", rent: 80000, layout: "1K", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})

		res := client.Get(t, fmt.Sprintf("/properties?stationIds=%d&maxRent=100000&layouts=1LDK", juso))

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		assert.Equal(t, []uuid.UUID{target}, propertyIDs(body.Properties))
		assert.Equal(t, 1, body.TotalSize)
	})

	t.Run("正常系: 条件に合う非公開の物件は結果にも件数にも含まれない", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		juso := insertStation(t, "十三")
		insertProperty(t, &propertyFixture{
			storeID: insertStore(t), name: "非公開の物件", rent: 80000, layout: "1LDK", published: false,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})

		res := client.Get(t, fmt.Sprintf("/properties?stationIds=%d", juso))

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		assert.Empty(t, body.Properties)
		assert.Equal(t, 0, body.TotalSize)
	})

	t.Run("正常系: 最寄り駅が複数ある場合、同じ最寄り駅で駅と駅徒歩の両方を満たすときだけ返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		storeID := insertStore(t)
		juso := insertStation(t, "十三")
		kanzakigawa := insertStation(t, "神崎川")
		insertProperty(t, &propertyFixture{
			storeID: storeID, name: "十三から遠い", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 12}, {kanzakigawa, 5}}, createdAt: base,
		})
		target := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "十三から近い", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 8}}, createdAt: base,
		})

		res := client.Get(t, fmt.Sprintf("/properties?stationIds=%d&maxWalkMinutes=10", juso))

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		assert.Equal(t, []uuid.UUID{target}, propertyIDs(body.Properties))
		assert.Equal(t, 1, body.TotalSize)
	})

	t.Run("正常系: 条件を指定しない場合、公開中の物件がすべて登録の新しい順に返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		storeID := insertStore(t)
		juso := insertStation(t, "十三")
		oldest := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "古い物件", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})
		newest := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "新しい物件", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base.Add(2 * time.Hour),
		})
		middle := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "中間の物件", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base.Add(time.Hour),
		})
		insertProperty(t, &propertyFixture{
			storeID: storeID, name: "非公開の物件", rent: 80000, layout: "1LDK", published: false,
			stations: []nearestStation{{juso, 5}}, createdAt: base.Add(3 * time.Hour),
		})

		res := client.Get(t, "/properties")

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		assert.Equal(t, []uuid.UUID{newest, middle, oldest}, propertyIDs(body.Properties))
		assert.Equal(t, 3, body.TotalSize)
	})

	t.Run("正常系: 3LDK以上を指定した場合、3LDK以上の物件が返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		storeID := insertStore(t)
		juso := insertStation(t, "十三")
		target := insertProperty(t, &propertyFixture{
			storeID: storeID, name: "3LDKの物件", rent: 150000, layout: "3LDK+", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})
		insertProperty(t, &propertyFixture{
			storeID: storeID, name: "2LDKの物件", rent: 120000, layout: "2LDK", published: true,
			stations: []nearestStation{{juso, 5}}, createdAt: base,
		})

		res := client.Get(t, "/properties?layouts=3LDK_OR_MORE")

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		require.Len(t, body.Properties, 1)
		assert.Equal(t, target, body.Properties[0].Id)
		assert.Equal(t, apihttp.N3LDKORMORE, body.Properties[0].Layout)
	})

	t.Run("正常系: 物件の概要として徒歩分数が最も短い最寄り駅と表示順1の画像が返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		juso := insertStation(t, "十三")
		kanzakigawa := insertStation(t, "神崎川")
		target := insertProperty(t, &propertyFixture{
			storeID: insertStore(t), name: "十三グリーンハイツ 201", rent: 80000, layout: "1LDK", published: true,
			stations:  []nearestStation{{juso, 12}, {kanzakigawa, 5}},
			imageKeys: []string{"properties/a/first.jpg", "properties/a/second.jpg"},
			createdAt: base,
		})

		res := client.Get(t, "/properties")

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		require.Len(t, body.Properties, 1)
		got := body.Properties[0]
		assert.Equal(t, target, got.Id)
		assert.Equal(t, apihttp.PUBLISHED, got.Status)
		assert.Equal(t, apihttp.NearestStation{StationId: kanzakigawa, StationName: "神崎川", WalkMinutes: 5}, got.NearestStation)
		require.NotNil(t, got.ImageUrl)
		assert.Equal(t, imageBaseURL+"/properties/a/first.jpg", *got.ImageUrl)
	})

	t.Run("正常系: 条件に合う物件が21件以上ある場合、20件ずつに分けて返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		storeID := insertStore(t)
		juso := insertStation(t, "十三")
		newestFirst := make([]uuid.UUID, 24)
		for i := range newestFirst {
			newestFirst[len(newestFirst)-1-i] = insertProperty(t, &propertyFixture{
				storeID: storeID, name: fmt.Sprintf("物件%d", i), rent: 80000, layout: "1LDK", published: true,
				stations: []nearestStation{{juso, 5}}, createdAt: base.Add(time.Duration(i) * time.Hour),
			})
		}

		res1 := client.Get(t, "/properties?page=1")
		res2 := client.Get(t, "/properties?page=2")

		res1.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var page1 apihttp.ListPropertiesResponse
		res1.DecodeJSON(&page1)
		assert.Equal(t, newestFirst[:20], propertyIDs(page1.Properties))
		assert.Equal(t, 24, page1.TotalSize)

		res2.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var page2 apihttp.ListPropertiesResponse
		res2.DecodeJSON(&page2)
		assert.Equal(t, newestFirst[20:], propertyIDs(page2.Properties))
		assert.Equal(t, 24, page2.TotalSize)
	})

	t.Run("正常系: 条件に合う物件がない場合、0件が返る", func(t *testing.T) {
		pgtest.Cleanup(t, db)
		insertProperty(t, &propertyFixture{
			storeID: insertStore(t), name: "十三グリーンハイツ 201", rent: 80000, layout: "1LDK", published: true,
			stations: []nearestStation{{insertStation(t, "十三"), 5}}, createdAt: base,
		})

		res := client.Get(t, "/properties?maxRent=50000")

		res.AssertStatus(http.StatusOK).AssertConformsToSpec()
		var body apihttp.ListPropertiesResponse
		res.DecodeJSON(&body)
		assert.Empty(t, body.Properties)
		assert.Equal(t, 0, body.TotalSize)
	})

	t.Run("異常系: 駅徒歩に0分を指定したとき INVALID_ARGUMENT になる", func(t *testing.T) {
		res := client.Get(t, "/properties?maxWalkMinutes=0")

		res.AssertStatus(http.StatusBadRequest).
			AssertConformsToSpec().
			AssertErrorCode(apperr.ErrCodeInvalidArgument)
	})
}

func propertyIDs(props []apihttp.PropertySummary) []uuid.UUID {
	ids := make([]uuid.UUID, len(props))
	for i := range props {
		ids[i] = props[i].Id
	}
	return ids
}
