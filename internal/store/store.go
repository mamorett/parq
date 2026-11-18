package store

import (
	"github.com/trithemius/parq/internal/image"
	"github.com/trithemius/parq/internal/search"
	"github.com/trithemius/parq/internal/stats"
)

type Row struct {
	Index         int              `json:"index"`
	Columns       map[string]any   `json:"columns"`
	ImageMeta     *image.ImageMeta `json:"image_meta,omitempty"`
	MatchedFields []string         `json:"matched_fields,omitempty"`
	Snippet       string           `json:"snippet,omitempty"`
	SnippetCol    string           `json:"snippet_col,omitempty"`
}

type Filter struct {
	Params search.SearchParams `json:"params"`
}

type Sort struct {
	Column string `json:"column"`
	Order  string `json:"order"` // "asc", "desc"
}

type Pagination struct {
	Page int `json:"page"`
	Size int `json:"size"`
}



type RowStore interface {
	Query(f Filter, s Sort, p Pagination) ([]Row, int, error)
	Get(idx int) (Row, error)
	Update(idx int, cols map[string]any) error
	Delete(idx int) error
	Stats() (stats.Stats, error)
	Subdirs(col string) ([]string, error)
	Close() error
}
