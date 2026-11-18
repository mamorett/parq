package search

import (
	"net/url"
	"testing"
	"time"

	"github.com/trithemius/parq/internal/config"
	"github.com/trithemius/parq/internal/image"
)

func testConfig() *config.Config {
	return &config.Config{
		Columns: []config.ColumnDef{
			{Name: "image_path", Type: "path", Searchable: true},
			{Name: "prompt", Type: "string", Searchable: true},
			{Name: "model", Type: "string", Searchable: true},
			{Name: "created_at", Type: "string", Format: "datetime", Searchable: false},
		},
	}
}

func TestTokenizeQuotesAndParens(t *testing.T) {
	got := Tokenize(`("sunset beach" OR mountain) -blurry prompt:"cyberpunk city"`)
	want := []string{`(`, `"sunset beach"`, `OR`, `mountain`, `)`, `-blurry`, `prompt:"cyberpunk city"`}
	if len(got) != len(want) {
		t.Fatalf("expected %d tokens (%v), got %d (%v)", len(want), want, len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token[%d]: expected %q, got %q", i, want[i], got[i])
		}
	}
}

func TestParseSearchParamsAndInlineTokens(t *testing.T) {
	cfg := testConfig()
	vals := url.Values{
		"q":        {`prompt:"golden hour" ext:png,webp -blurry aspect:16:9 has:image subdir:2026`},
		"minSize":  {"1024"},
		"fromDate": {"2026-01-01"},
		"toDate":   {"2026-01-31"},
	}

	p := ParseSearchParams(vals, cfg)
	if p.ColumnFilters["prompt"] != "golden hour" {
		t.Errorf("expected prompt filter 'golden hour', got %q", p.ColumnFilters["prompt"])
	}
	if !p.ExtFilter[".png"] || !p.ExtFilter[".webp"] || len(p.ExtFilter) != 2 {
		t.Errorf("unexpected extFilter: %+v", p.ExtFilter)
	}
	if len(p.QExclude) != 1 || p.QExclude[0] != "blurry" {
		t.Errorf("expected exclude ['blurry'], got %+v", p.QExclude)
	}
	if p.Aspect != "16:9" {
		t.Errorf("expected aspect '16:9', got %q", p.Aspect)
	}
	if p.HasImage == nil || !*p.HasImage {
		t.Errorf("expected HasImage=true, got %+v", p.HasImage)
	}
	if len(p.Subdirs) != 1 || p.Subdirs[0] != "2026" {
		t.Errorf("expected subdirs ['2026'], got %+v", p.Subdirs)
	}
	if p.MinSize != 1024 {
		t.Errorf("expected minSize 1024, got %d", p.MinSize)
	}
	if p.FromDate == nil || p.ToDate == nil {
		t.Fatalf("expected fromDate and toDate to be parsed")
	}
	if p.ToDate.Hour() != 23 || p.ToDate.Minute() != 59 {
		t.Errorf("expected toDate end-of-day, got %v", p.ToDate)
	}
}

func TestParseSearchParamsLegacyFallback(t *testing.T) {
	cfg := testConfig()
	vals := url.Values{
		"search":     {"cat -dog"},
		"search_col": {"prompt"},
	}
	p := ParseSearchParams(vals, cfg)
	if p.Q != "cat -dog" {
		t.Errorf("expected Q='cat -dog', got %q", p.Q)
	}
	if !p.FieldScope["prompt"] || len(p.FieldScope) != 1 {
		t.Errorf("expected FieldScope={prompt:true}, got %+v", p.FieldScope)
	}

	rowMatch := map[string]any{"prompt": "a happy cat"}
	rowExclude := map[string]any{"prompt": "a cat and a dog"}
	if !EvaluateExpression(p.Tokens, 0, len(p.Tokens), rowMatch, cfg.Columns, p.FieldScope) {
		t.Errorf("expected rowMatch to match")
	}
	if EvaluateExpression(p.Tokens, 0, len(p.Tokens), rowExclude, cfg.Columns, p.FieldScope) {
		t.Errorf("expected rowExclude to be excluded by -dog")
	}
}

func TestMatchesAspect(t *testing.T) {
	if !MatchesAspect(&image.ImageMeta{Width: 1920, Height: 1080, Aspect: "16:9"}, "16:9") {
		t.Errorf("expected 1920x1080 to match 16:9")
	}
	if !MatchesAspect(&image.ImageMeta{Width: 1920, Height: 1080}, "landscape") {
		t.Errorf("expected 1920x1080 to match landscape")
	}
	if !MatchesAspect(&image.ImageMeta{Width: 512, Height: 512}, "square") {
		t.Errorf("expected 512x512 to match square")
	}
	if MatchesAspect(&image.ImageMeta{Width: 512, Height: 1024}, "landscape") {
		t.Errorf("expected 512x1024 not to match landscape")
	}
}

func TestBuildSnippet(t *testing.T) {
	longText := "This is a very long description of a serene landscape with mountains and a golden sunset reflecting over the calm alpine lake at dusk."
	snip := BuildSnippet(longText, "sunset")
	if snip == "" || len(snip) > 130 {
		t.Errorf("unexpected snippet length/content: %q", snip)
	}
}

func TestParseRowDate(t *testing.T) {
	if ts, ok := ParseRowDate("2026-05-10"); !ok || ts.Year() != 2026 || ts.Month() != time.May {
		t.Errorf("failed to parse YYYY-MM-DD: %v %v", ts, ok)
	}
	if ts, ok := ParseRowDate(int64(1700000000)); !ok || ts.Year() != 2023 {
		t.Errorf("failed to parse unix seconds: %v %v", ts, ok)
	}
}
