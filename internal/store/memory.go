package store

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/trithemius/parq/internal/config"
	"github.com/trithemius/parq/internal/image"
	"github.com/trithemius/parq/internal/parquet"
	"github.com/trithemius/parq/internal/pathrewrite"
	"github.com/trithemius/parq/internal/search"
	"github.com/trithemius/parq/internal/stats"
	libparquet "github.com/parquet-go/parquet-go"
)

type MemoryStore struct {
	mu         sync.RWMutex
	cfg        *config.Config
	data       []map[string]any
	rowIDs     []int
	stats      stats.Stats
	rewriters  map[string]*pathrewrite.Rewriter
	metaCache  map[int]*image.ImageMeta
	schema     *libparquet.Schema
	skipReload bool
}

func NewMemoryStore(cfg *config.Config) (*MemoryStore, error) {
	s := &MemoryStore{
		cfg:       cfg,
		rewriters: make(map[string]*pathrewrite.Rewriter),
		metaCache: make(map[int]*image.ImageMeta),
	}

	if cfg != nil {
		for _, col := range cfg.Columns {
			if col.Type == "path" && len(col.Remap) > 0 {
				rw, err := pathrewrite.New(col.Remap)
				if err == nil {
					s.rewriters[col.Name] = rw
				}
			}
		}

		if cfg.ParquetFile != "" {
			if err := s.Reload(); err != nil {
				return nil, err
			}
		}
	}

	return s, nil
}

func (s *MemoryStore) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.skipReload {
		slog.Info("Skipping watcher reload (self-write)", "file", s.cfg.ParquetFile)
		s.skipReload = false
		return nil
	}

	data, err := parquet.ReadAll(s.cfg.ParquetFile)
	if err != nil {
		return err
	}
	slog.Info("Reloaded parquet data", "file", s.cfg.ParquetFile, "rows", len(data))
	s.data = data

	s.rowIDs = make([]int, len(data))
	for i := range s.rowIDs {
		s.rowIDs[i] = i
	}
	s.metaCache = make(map[int]*image.ImageMeta)

	f, err := os.Open(s.cfg.ParquetFile)
	if err != nil {
		return fmt.Errorf("open parquet for schema: %w", err)
	}
	info, _ := f.Stat()
	pf, err := libparquet.OpenFile(f, info.Size())
	if err != nil {
		f.Close()
		return fmt.Errorf("read parquet schema: %w", err)
	}
	s.schema = pf.Schema()
	f.Close()

	fileInfo, err := os.Stat(s.cfg.ParquetFile)
	if err != nil {
		return err
	}

	s.stats = stats.Compute(data, s.cfg)
	s.stats.FileSize = fileInfo.Size()

	return nil
}

func (s *MemoryStore) Query(f Filter, sortOpt Sort, p Pagination) ([]Row, int, error) {
	params := f.Params

	s.mu.RLock()
	cols := s.cfg.Columns
	hasDatetimeCol := false
	for _, c := range cols {
		if c.Format == "datetime" {
			hasDatetimeCol = true
			break
		}
	}

	// Phase 1: Fast in-memory pre-filtering (no disk I/O)
	candidates := make([]Row, 0)
	for i, r := range s.data {
		matched, matchedFields, snippet, snippetCol := s.matchesPhase1(r, params, hasDatetimeCol)
		if !matched {
			continue
		}
		rowID := s.rowIDs[i]
		row := Row{
			Index:         rowID,
			Columns:       r,
			MatchedFields: matchedFields,
			Snippet:       snippet,
			SnippetCol:    snippetCol,
		}
		if meta, ok := s.metaCache[rowID]; ok && meta != nil {
			row.ImageMeta = meta
		}
		candidates = append(candidates, row)
	}
	s.mu.RUnlock()

	needsDeep := params.Aspect != "" ||
		params.MinSize > 0 ||
		params.MaxSize > 0 ||
		params.HasImage != nil ||
		((params.FromDate != nil || params.ToDate != nil) && !hasDatetimeCol)

	if needsDeep && len(candidates) > 0 {
		// Phase 2: Parallel probing of candidate images
		s.ensureProbed(candidates)

		deepMatched := make([]Row, 0, len(candidates))
		for _, row := range candidates {
			meta := row.ImageMeta
			if params.HasImage != nil {
				if *params.HasImage && meta == nil {
					continue
				}
				if !*params.HasImage && meta != nil {
					continue
				}
			}
			if params.MinSize > 0 && (meta == nil || meta.SizeBytes < params.MinSize) {
				continue
			}
			if params.MaxSize > 0 && (meta == nil || meta.SizeBytes > params.MaxSize) {
				continue
			}
			if params.Aspect != "" && !search.MatchesAspect(meta, params.Aspect) {
				continue
			}
			if !hasDatetimeCol && (params.FromDate != nil || params.ToDate != nil) {
				if meta == nil || meta.ModTime.IsZero() {
					continue
				}
				if params.FromDate != nil && meta.ModTime.Before(*params.FromDate) {
					continue
				}
				if params.ToDate != nil && meta.ModTime.After(*params.ToDate) {
					continue
				}
			}
			deepMatched = append(deepMatched, row)
		}
		candidates = deepMatched
	}

	total := len(candidates)

	// Sorting with deterministic tie-breaker
	isDesc := strings.EqualFold(sortOpt.Order, "desc")
	if sortOpt.Column != "" || total > 1 {
		var sortColDef *config.ColumnDef
		for idx := range cols {
			if cols[idx].Name == sortOpt.Column {
				sortColDef = &cols[idx]
				break
			}
		}

		sort.Slice(candidates, func(i, j int) bool {
			if sortOpt.Column != "" {
				var cmp int
				if strings.EqualFold(sortOpt.Column, "size") && sortColDef == nil {
					var sI, sJ int64
					if candidates[i].ImageMeta != nil {
						sI = candidates[i].ImageMeta.SizeBytes
					}
					if candidates[j].ImageMeta != nil {
						sJ = candidates[j].ImageMeta.SizeBytes
					}
					if sI < sJ {
						cmp = -1
					} else if sI > sJ {
						cmp = 1
					}
				} else {
					valI := candidates[i].Columns[sortOpt.Column]
					valJ := candidates[j].Columns[sortOpt.Column]
					cmp = compareValues(valI, valJ, sortColDef)
				}
				if cmp != 0 {
					if isDesc {
						return cmp > 0
					}
					return cmp < 0
				}
			}

			if isDesc {
				return candidates[i].Index > candidates[j].Index
			}
			return candidates[i].Index < candidates[j].Index
		})
	}

	// Pagination
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = 10
	}
	start := (p.Page - 1) * p.Size
	if start >= total {
		return []Row{}, total, nil
	}
	end := start + p.Size
	if end > total {
		end = total
	}

	result := candidates[start:end]

	// When Phase 2 was skipped, probe dimensions lazily for just the current page
	if !needsDeep && len(result) > 0 {
		s.ensureProbed(result)
	}

	return result, total, nil
}

// ensureProbed checks s.metaCache and probes any uncached rows in parallel using a bounded worker pool.
func (s *MemoryStore) ensureProbed(rows []Row) {
	var probeCol *config.ColumnDef
	s.mu.RLock()
	for i := range s.cfg.Columns {
		if s.cfg.Columns[i].ProbeDimensions && s.cfg.Columns[i].Type == "path" {
			probeCol = &s.cfg.Columns[i]
			break
		}
	}
	if probeCol == nil {
		s.mu.RUnlock()
		return
	}
	rw := s.rewriters[probeCol.Name]

	type probeJob struct {
		sliceIdx int
		rowID    int
		path     string
	}
	var jobs []probeJob
	for i := range rows {
		if meta, cached := s.metaCache[rows[i].Index]; cached {
			rows[i].ImageMeta = meta
			continue
		}
		if pathVal, ok := rows[i].Columns[probeCol.Name].(string); ok && pathVal != "" {
			finalPath := pathVal
			if rw != nil {
				finalPath = rw.Rewrite(pathVal)
			}
			jobs = append(jobs, probeJob{sliceIdx: i, rowID: rows[i].Index, path: finalPath})
		}
	}
	s.mu.RUnlock()

	if len(jobs) == 0 {
		return
	}

	workerCount := runtime.NumCPU()
	if workerCount < 2 {
		workerCount = 2
	}
	if workerCount > 8 {
		workerCount = 8
	}
	if workerCount > len(jobs) {
		workerCount = len(jobs)
	}

	jobCh := make(chan probeJob, len(jobs))
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	type probeResult struct {
		sliceIdx int
		rowID    int
		meta     *image.ImageMeta
	}
	results := make([]probeResult, 0, len(jobs))
	var resMu sync.Mutex
	var wg sync.WaitGroup

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				meta, err := image.Probe(j.path)
				if err != nil {
					meta = nil
				}
				resMu.Lock()
				results = append(results, probeResult{sliceIdx: j.sliceIdx, rowID: j.rowID, meta: meta})
				resMu.Unlock()
			}
		}()
	}
	wg.Wait()

	s.mu.Lock()
	for _, res := range results {
		s.metaCache[res.rowID] = res.meta
		rows[res.sliceIdx].ImageMeta = res.meta
	}
	s.mu.Unlock()
}

func (s *MemoryStore) findRowIdx(rowID int) (int, error) {
	for i, id := range s.rowIDs {
		if id == rowID {
			return i, nil
		}
	}
	return -1, fmt.Errorf("row %d not found", rowID)
}

func (s *MemoryStore) Get(rowID int) (Row, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	idx, err := s.findRowIdx(rowID)
	if err != nil {
		return Row{}, err
	}
	row := Row{Index: rowID, Columns: s.data[idx]}
	if meta, ok := s.metaCache[rowID]; ok {
		row.ImageMeta = meta
	}
	return row, nil
}

func (s *MemoryStore) Update(rowID int, cols map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx, err := s.findRowIdx(rowID)
	if err != nil {
		return err
	}

	for k, v := range cols {
		s.data[idx][k] = v
	}

	if s.schema == nil {
		slog.Error("Cannot persist: parquet schema not loaded")
		return fmt.Errorf("parquet schema not loaded")
	}

	slog.Info("Persisting update to parquet", "file", s.cfg.ParquetFile, "rowID", rowID, "totalRows", len(s.data))
	if err := parquet.WriteAll(s.cfg.ParquetFile, s.data, s.schema); err != nil {
		slog.Error("Failed to persist parquet", "error", err)
		return fmt.Errorf("persist parquet: %w", err)
	}
	s.skipReload = true
	slog.Info("Parquet persisted successfully")
	return nil
}

func (s *MemoryStore) Delete(rowID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx, err := s.findRowIdx(rowID)
	if err != nil {
		return err
	}

	s.data = append(s.data[:idx], s.data[idx+1:]...)
	s.rowIDs = append(s.rowIDs[:idx], s.rowIDs[idx+1:]...)
	delete(s.metaCache, rowID)

	s.stats = stats.Compute(s.data, s.cfg)
	fileInfo, err := os.Stat(s.cfg.ParquetFile)
	if err == nil {
		s.stats.FileSize = fileInfo.Size()
	}

	if s.schema == nil {
		slog.Error("Cannot persist: parquet schema not loaded")
		return fmt.Errorf("parquet schema not loaded")
	}

	slog.Info("Persisting delete to parquet", "file", s.cfg.ParquetFile, "rowID", rowID, "totalRows", len(s.data))
	if err := parquet.WriteAll(s.cfg.ParquetFile, s.data, s.schema); err != nil {
		slog.Error("Failed to persist parquet after delete", "error", err)
		return fmt.Errorf("persist parquet: %w", err)
	}
	s.skipReload = true
	slog.Info("Parquet persisted successfully after delete")
	return nil
}

func (s *MemoryStore) Stats() (stats.Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats, nil
}

func (s *MemoryStore) Subdirs(colName string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	unique := make(map[string]struct{})
	for _, r := range s.data {
		val, ok := r[colName]
		if !ok {
			continue
		}
		path, ok := val.(string)
		if !ok {
			continue
		}
		parts := strings.Split(path, "/")
		for _, p := range parts {
			if p != "" && !strings.Contains(p, ".") {
				unique[p] = struct{}{}
			}
		}
	}

	res := make([]string, 0, len(unique))
	for k := range unique {
		res = append(res, k)
	}
	sort.Strings(res)
	return res, nil
}

func (s *MemoryStore) Close() error {
	return nil
}

// GetConfig returns the config for this store
func (s *MemoryStore) GetConfig() *config.Config {
	return s.cfg
}

func (s *MemoryStore) matchesPhase1(r map[string]any, p search.SearchParams, hasDatetimeCol bool) (bool, []string, string, string) {
	// 1. Exact column filters
	for col, target := range p.Exact {
		val, ok := r[col]
		if !ok || fmt.Sprintf("%v", val) != target {
			return false, nil, "", ""
		}
	}

	// 2. HasColumns filters
	for colName, mustExist := range p.HasColumns {
		val, ok := r[colName]
		nonEmpty := ok && val != nil && strings.TrimSpace(fmt.Sprintf("%v", val)) != ""
		if mustExist && !nonEmpty {
			return false, nil, "", ""
		}
		if !mustExist && nonEmpty {
			return false, nil, "", ""
		}
	}

	// 3. Path-based filters (ExtFilter, Name, PathFilter, Subdirs)
	needPathCheck := len(p.ExtFilter) > 0 || p.Name != "" || p.PathFilter != "" || len(p.Subdirs) > 0
	if needPathCheck {
		var pathValues []string
		for _, col := range s.cfg.Columns {
			if col.Type != "path" {
				continue
			}
			if val, ok := r[col.Name]; ok && val != nil {
				pathValues = append(pathValues, fmt.Sprintf("%v", val))
			}
		}

		if len(p.ExtFilter) > 0 {
			matchedExt := false
			for _, pv := range pathValues {
				ext := strings.ToLower(filepath.Ext(pv))
				if p.ExtFilter[ext] {
					matchedExt = true
					break
				}
			}
			if !matchedExt {
				return false, nil, "", ""
			}
		}

		if p.Name != "" {
			matchedName := false
			for _, pv := range pathValues {
				base := strings.ToLower(filepath.Base(pv))
				if strings.Contains(base, p.Name) {
					matchedName = true
					break
				}
			}
			if !matchedName {
				return false, nil, "", ""
			}
		}

		if p.PathFilter != "" {
			matchedPath := false
			for _, pv := range pathValues {
				if strings.Contains(strings.ToLower(pv), p.PathFilter) {
					matchedPath = true
					break
				}
			}
			if !matchedPath {
				return false, nil, "", ""
			}
		}

		for _, subdir := range p.Subdirs {
			found := false
			for _, pv := range pathValues {
				if strings.Contains(pv, "/"+subdir+"/") || strings.HasPrefix(pv, subdir+"/") || strings.HasSuffix(pv, "/"+subdir) {
					found = true
					break
				}
			}
			if !found {
				return false, nil, "", ""
			}
		}
	}

	// 4. Date range filter against datetime column(s) if available
	if hasDatetimeCol && (p.FromDate != nil || p.ToDate != nil) {
		matchedDate := false
		for _, col := range s.cfg.Columns {
			if col.Format != "datetime" {
				continue
			}
			if t, ok := search.ParseRowDate(r[col.Name]); ok {
				if p.FromDate != nil && t.Before(*p.FromDate) {
					continue
				}
				if p.ToDate != nil && t.After(*p.ToDate) {
					continue
				}
				matchedDate = true
				break
			}
		}
		if !matchedDate {
			return false, nil, "", ""
		}
	}

	// 5. Explicit ColumnFilters
	var matchedFields []string
	seenFields := make(map[string]bool)
	addField := func(name string) {
		if !seenFields[name] {
			seenFields[name] = true
			matchedFields = append(matchedFields, name)
		}
	}

	snippet := ""
	snippetCol := ""

	for colKey, filterVal := range p.ColumnFilters {
		terms := strings.Fields(filterVal)
		if len(terms) == 0 {
			continue
		}

		if colKey == "__prompt__" || colKey == "__meta__" {
			matchedAny := false
			for _, col := range s.cfg.Columns {
				if !col.Searchable || col.Type == "path" {
					continue
				}
				if val, ok := r[col.Name]; ok && val != nil {
					text := fmt.Sprintf("%v", val)
					if search.ContainsAllTerms(strings.ToLower(text), terms, nil) {
						matchedAny = true
						addField(col.Name)
						if snippet == "" && len(text) > 0 {
							snippet = search.BuildSnippet(text, terms[0])
							snippetCol = col.Label
						}
					}
				}
			}
			if !matchedAny {
				return false, nil, "", ""
			}
			continue
		}

		val, ok := r[colKey]
		if !ok || val == nil {
			return false, nil, "", ""
		}
		text := fmt.Sprintf("%v", val)
		if !search.ContainsAllTerms(strings.ToLower(text), terms, nil) {
			return false, nil, "", ""
		}
		addField(colKey)
		if snippet == "" && len(text) > 40 {
			snippet = search.BuildSnippet(text, terms[0])
			snippetCol = colKey
			for _, c := range s.cfg.Columns {
				if c.Name == colKey && c.Label != "" {
					snippetCol = c.Label
					break
				}
			}
		}
	}

	// 6. Main boolean / term expression (p.Tokens)
	if len(p.Tokens) > 0 {
		if !search.EvaluateExpression(p.Tokens, 0, len(p.Tokens), r, s.cfg.Columns, p.FieldScope) {
			return false, nil, "", ""
		}

		// Record which columns in FieldScope matched positive terms
		for _, col := range s.cfg.Columns {
			if len(p.FieldScope) > 0 && !p.FieldScope[col.Name] {
				continue
			}
			if len(p.FieldScope) == 0 && !col.Searchable {
				continue
			}
			val, ok := r[col.Name]
			if !ok || val == nil {
				continue
			}
			text := fmt.Sprintf("%v", val)
			lower := strings.ToLower(text)
			for _, term := range p.QTerms {
				if strings.Contains(lower, term) {
					addField(col.Name)
					if snippet == "" && col.Type != "path" && len(text) > 60 {
						snippet = search.BuildSnippet(text, term)
						snippetCol = col.Label
						if snippetCol == "" {
							snippetCol = col.Name
						}
					}
					break
				}
			}
		}
	}

	return true, matchedFields, snippet, snippetCol
}

func compareValues(a, b any, colDef *config.ColumnDef) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	if colDef != nil && colDef.Format == "datetime" {
		tA, okA := search.ParseRowDate(a)
		tB, okB := search.ParseRowDate(b)
		if okA && okB {
			if tA.Before(tB) {
				return -1
			}
			if tA.After(tB) {
				return 1
			}
			return 0
		}
	}

	if colDef != nil && colDef.Type == "int" {
		nA, errA := strconv.ParseFloat(fmt.Sprintf("%v", a), 64)
		nB, errB := strconv.ParseFloat(fmt.Sprintf("%v", b), 64)
		if errA == nil && errB == nil {
			if nA < nB {
				return -1
			}
			if nA > nB {
				return 1
			}
			return 0
		}
	}

	strA := strings.ToLower(fmt.Sprintf("%v", a))
	strB := strings.ToLower(fmt.Sprintf("%v", b))
	if strA == strB {
		return 0
	}
	if strA < strB {
		return -1
	}
	return 1
}
