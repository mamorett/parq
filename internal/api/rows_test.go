package api

import (
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	libparquet "github.com/parquet-go/parquet-go"
	"github.com/trithemius/parq/internal/config"
	"github.com/trithemius/parq/internal/store"
)

type testParquetRow struct {
	ID        int64  `parquet:"id"`
	ImagePath string `parquet:"image_path"`
	Prompt    string `parquet:"prompt"`
	CreatedAt string `parquet:"created_at"`
}

func createTestImage(t *testing.T, p string, w, h int, asPNG bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	if asPNG {
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := jpeg.Encode(f, img, nil); err != nil {
			t.Fatal(err)
		}
	}
}

func setupTestAPI(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()

	img1 := filepath.Join(dir, "2026", "sunset.png")
	img2 := filepath.Join(dir, "2025", "forest.jpg")
	imgMissing := filepath.Join(dir, "2025", "missing.png")

	createTestImage(t, img1, 160, 90, true)  // 16:9 landscape
	createTestImage(t, img2, 64, 64, false)  // 1:1 square

	pqPath := filepath.Join(dir, "test.parquet")
	f, err := os.Create(pqPath)
	if err != nil {
		t.Fatal(err)
	}
	writer := libparquet.NewGenericWriter[testParquetRow](f)
	_, err = writer.Write([]testParquetRow{
		{
			ID:        1,
			ImagePath: img1,
			Prompt:    "A very long cinematic prompt describing a glowing golden sunset over calm alpine mountains and a crystal clear lake",
			CreatedAt: "2026-06-15",
		},
		{
			ID:        2,
			ImagePath: img2,
			Prompt:    "Dense emerald forest with morning mist",
			CreatedAt: "2025-03-10",
		},
		{
			ID:        3,
			ImagePath: imgMissing,
			Prompt:    "A blurry mountain sketch",
			CreatedAt: "2025-01-05",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	mc := &config.MultiConfig{
		Parquets: []config.ParquetEntry{
			{
				Path: pqPath,
				Name: "test",
				Columns: []config.ColumnDef{
					{Name: "id", Type: "int", Label: "ID", Sortable: true},
					{Name: "image_path", Type: "path", Label: "Image Path", Searchable: true, ProbeDimensions: true},
					{Name: "prompt", Type: "string", Label: "Prompt", Searchable: true},
					{Name: "created_at", Type: "string", Label: "Created At", Format: "datetime", Sortable: true},
				},
				DefaultSort: config.SortDef{Column: "id", Order: "asc"},
				Pagination:  config.Pagination{DefaultPageSize: 10, PageSizeOptions: []int{10}},
				Thumbnail:   config.Thumbnail{Column: "image_path", MaxSize: 300, Format: "webp"},
			},
		},
	}

	ms, err := store.NewMultiStore(mc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ms.Close() })

	staticFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html></html>")},
	}
	router := NewRouter(ms, mc, staticFS, "*", "/")
	return httptest.NewServer(router)
}

func queryRows(t *testing.T, baseURL string, params url.Values) (int, []store.Row) {
	t.Helper()
	res, err := http.Get(baseURL + "/api/rows?" + params.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status %d", res.StatusCode)
	}
	var payload struct {
		Total int         `json:"total"`
		Rows  []store.Row `json:"rows"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	return payload.Total, payload.Rows
}

func TestHandleGetRowsSearchCapabilities(t *testing.T) {
	ts := setupTestAPI(t)
	defer ts.Close()

	// 1. Query with q + matched_fields + snippet
	total, rows := queryRows(t, ts.URL, url.Values{"q": {"sunset"}})
	if total != 1 || len(rows) != 1 || rows[0].Index != 0 {
		t.Fatalf("expected 1 row (index 0) for q=sunset, got total=%d rows=%+v", total, rows)
	}
	if len(rows[0].MatchedFields) == 0 || rows[0].Snippet == "" {
		t.Errorf("expected matched_fields and snippet to be populated, got %+v", rows[0])
	}

	// 2. Extension filter (ext=jpg)
	total, rows = queryRows(t, ts.URL, url.Values{"ext": {"jpg"}})
	if total != 1 || rows[0].Index != 1 {
		t.Errorf("expected row 1 for ext=jpg, got total=%d", total)
	}

	// 3. Aspect ratio filter (Phase 2 parallel probing)
	total, rows = queryRows(t, ts.URL, url.Values{"aspect": {"16:9"}})
	if total != 1 || rows[0].Index != 0 {
		t.Errorf("expected row 0 for aspect=16:9, got total=%d", total)
	}

	// 4. hasImage=true vs hasImage=false
	total, _ = queryRows(t, ts.URL, url.Values{"hasImage": {"true"}})
	if total != 2 {
		t.Errorf("expected 2 valid images for hasImage=true, got %d", total)
	}
	total, rows = queryRows(t, ts.URL, url.Values{"hasImage": {"false"}})
	if total != 1 || rows[0].Index != 2 {
		t.Errorf("expected row 2 for hasImage=false, got total=%d", total)
	}

	// 5. Inline tokens: prompt:"emerald forest" -blurry
	total, rows = queryRows(t, ts.URL, url.Values{"q": {`prompt:"emerald forest" -blurry`}})
	if total != 1 || rows[0].Index != 1 {
		t.Errorf("expected row 1 for inline prompt filter, got total=%d", total)
	}

	// 6. Date range filter
	total, rows = queryRows(t, ts.URL, url.Values{"fromDate": {"2026-01-01"}, "toDate": {"2026-12-31"}})
	if total != 1 || rows[0].Index != 0 {
		t.Errorf("expected row 0 for 2026 date range, got total=%d", total)
	}

	// 7. Legacy search & search_col compatibility
	total, rows = queryRows(t, ts.URL, url.Values{"search": {"mountain -blurry"}, "search_col": {"prompt"}})
	if total != 1 || rows[0].Index != 0 {
		t.Errorf("expected row 0 for legacy search, got total=%d", total)
	}
}
