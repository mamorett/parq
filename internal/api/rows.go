package api

import (
	"encoding/json"
	"net/http"

	"github.com/trithemius/parq/internal/search"
	"github.com/trithemius/parq/internal/store"
)

func (s *Server) handleGetRows(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name := q.Get("parquet")
	if name == "" {
		names := s.store.StoreNames()
		if len(names) > 0 {
			name = names[0]
		}
	}

	memStore, cfg, err := s.getStoreAndConfig(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	params := search.ParseSearchParams(q, cfg)
	if params.Size < 1 {
		params.Size = cfg.Pagination.DefaultPageSize
	}
	if params.Size > 500 {
		params.Size = 500
	}

	sort := store.Sort{
		Column: params.Sort,
		Order:  params.Order,
	}
	if sort.Column == "" {
		sort.Column = cfg.DefaultSort.Column
		sort.Order = cfg.DefaultSort.Order
	}

	rows, total, err := memStore.Query(
		store.Filter{Params: params},
		sort,
		store.Pagination{Page: params.Page, Size: params.Size},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"total":   total,
		"page":    params.Page,
		"size":    params.Size,
		"rows":    rows,
		"parquet": name,
	})
}
