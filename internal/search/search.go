package search

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/trithemius/parq/internal/config"
	"github.com/trithemius/parq/internal/image"
)

// TokenType represents a boolean/search token kind.
type TokenType int

const (
	TokenWord TokenType = iota
	TokenOR
	TokenNOT
	TokenLParen
	TokenRParen
)

// Token is a parsed query token.
type Token struct {
	Type  TokenType
	Value string
}

// SearchParams contains all parsed search and filter criteria (modeled after qimg).
type SearchParams struct {
	Parquet       string
	Q             string
	QTerms        []string          // positive words or quoted phrases
	QExclude      []string          // -negative words or phrases
	Tokens        []Token           // full token stream supporting OR and () grouping
	FieldScope    map[string]bool   // canonical column names to search in Q
	ColumnFilters map[string]string // explicit per-column substring filters (lowercased)
	HasColumns    map[string]bool   // columns that must be non-empty (true) or empty (false)
	Name          string            // filename (basename) filter on path columns
	PathFilter    string            // full path substring filter on path columns
	Subdirs       []string          // directory segment filters on path columns
	ExtFilter     map[string]bool   // normalized extensions e.g. {".png": true}
	MinSize       int64             // minimum file size in bytes
	MaxSize       int64             // maximum file size in bytes
	FromDate      *time.Time        // start date (inclusive)
	ToDate        *time.Time        // end date (inclusive of full day)
	Aspect        string            // "square", "portrait", "landscape", "16:9", etc.
	HasImage      *bool             // true = valid probed image, false = missing/invalid
	Exact         map[string]string // exact column match map
	Sort          string
	Order         string
	Page          int
	Size          int
}

var rowDateFormats = []string{
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"02-Jan-2006",
}

// ParseSearchParams extracts and normalizes query parameters from an HTTP request.
func ParseSearchParams(values url.Values, cfg *config.Config) SearchParams {
	rawQ := strings.TrimSpace(values.Get("q"))
	if rawQ == "" {
		rawQ = strings.TrimSpace(values.Get("search"))
	}

	fieldsParam := strings.TrimSpace(values.Get("fields"))
	if fieldsParam == "" {
		fieldsParam = strings.TrimSpace(values.Get("search_col"))
	}

	colByLower := make(map[string]config.ColumnDef)
	if cfg != nil {
		for _, c := range cfg.Columns {
			colByLower[strings.ToLower(c.Name)] = c
		}
	}

	fieldScope := make(map[string]bool)
	if strings.EqualFold(fieldsParam, "all") || fieldsParam == "" {
		if cfg != nil {
			for _, c := range cfg.Columns {
				if c.Searchable {
					fieldScope[c.Name] = true
				}
			}
		}
	} else {
		for _, f := range strings.Split(fieldsParam, ",") {
			f = strings.TrimSpace(f)
			if f == "" {
				continue
			}
			if c, ok := colByLower[strings.ToLower(f)]; ok {
				fieldScope[c.Name] = true
			} else {
				fieldScope[f] = true
			}
		}
	}

	columnFilters := make(map[string]string)
	hasColumns := make(map[string]bool)

	// Explicit col.<name> query parameters
	for key, vals := range values {
		if strings.HasPrefix(key, "col.") && len(vals) > 0 {
			colKey := strings.TrimPrefix(key, "col.")
			val := strings.ToLower(strings.TrimSpace(vals[0]))
			if val != "" {
				if c, ok := colByLower[strings.ToLower(colKey)]; ok {
					columnFilters[c.Name] = val
				} else {
					columnFilters[colKey] = val
				}
			}
		}
	}

	// Convenience prompt & meta filters (matching qimg)
	if promptVal := strings.ToLower(strings.TrimSpace(values.Get("prompt"))); promptVal != "" {
		targetCol := resolveAliasColumn("prompt", cfg, colByLower)
		if targetCol != "" {
			appendColFilter(columnFilters, targetCol, promptVal)
		} else {
			columnFilters["__prompt__"] = promptVal
		}
	}
	if metaVal := strings.ToLower(strings.TrimSpace(values.Get("meta"))); metaVal != "" {
		targetCol := resolveAliasColumn("meta", cfg, colByLower)
		if targetCol != "" {
			appendColFilter(columnFilters, targetCol, metaVal)
		} else {
			columnFilters["__meta__"] = metaVal
		}
	}

	nameFilter := strings.ToLower(strings.TrimSpace(values.Get("name")))
	pathFilter := strings.ToLower(strings.TrimSpace(values.Get("pathFilter")))

	var subdirs []string
	for _, s := range values["subdir"] {
		s = strings.TrimSpace(s)
		if s != "" {
			subdirs = append(subdirs, s)
		}
	}

	var extFilter map[string]bool
	if extParam := values.Get("ext"); extParam != "" {
		extFilter = make(map[string]bool)
		for _, e := range strings.Split(extParam, ",") {
			e = strings.ToLower(strings.TrimSpace(e))
			if e != "" {
				if !strings.HasPrefix(e, ".") {
					e = "." + e
				}
				extFilter[e] = true
			}
		}
	}

	var hasImage *bool
	if hi := values.Get("hasImage"); hi != "" {
		val := hi == "true" || hi == "1"
		hasImage = &val
	}

	aspect := strings.ToLower(strings.TrimSpace(values.Get("aspect")))

	// Parse inline tokens from rawQ
	tokens, qTerms, qExclude, inlineHasImage := parseInlineQueryTokens(
		rawQ,
		cfg,
		colByLower,
		&nameFilter,
		&pathFilter,
		&subdirs,
		&extFilter,
		&aspect,
		columnFilters,
		hasColumns,
	)

	if inlineHasImage != nil {
		hasImage = inlineHasImage
	}

	minSize, _ := strconv.ParseInt(values.Get("minSize"), 10, 64)
	maxSize, _ := strconv.ParseInt(values.Get("maxSize"), 10, 64)

	var fromDate, toDate *time.Time
	if fd := strings.TrimSpace(values.Get("fromDate")); fd != "" {
		if t, err := time.Parse("2006-01-02", fd); err == nil {
			fromDate = &t
		} else if t, err := time.Parse(time.RFC3339, fd); err == nil {
			fromDate = &t
		}
	}
	if td := strings.TrimSpace(values.Get("toDate")); td != "" {
		if t, err := time.Parse("2006-01-02", td); err == nil {
			tEnd := t.Add(24*time.Hour - time.Nanosecond)
			toDate = &tEnd
		} else if t, err := time.Parse(time.RFC3339, td); err == nil {
			toDate = &t
		}
	}

	page, _ := strconv.Atoi(values.Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(values.Get("size"))
	if size < 0 {
		size = 0
	}

	return SearchParams{
		Parquet:       values.Get("parquet"),
		Q:             rawQ,
		QTerms:        qTerms,
		QExclude:      qExclude,
		Tokens:        tokens,
		FieldScope:    fieldScope,
		ColumnFilters: columnFilters,
		HasColumns:    hasColumns,
		Name:          nameFilter,
		PathFilter:    pathFilter,
		Subdirs:       subdirs,
		ExtFilter:     extFilter,
		MinSize:       minSize,
		MaxSize:       maxSize,
		FromDate:      fromDate,
		ToDate:        toDate,
		Aspect:        aspect,
		HasImage:      hasImage,
		Exact:         make(map[string]string),
		Sort:          values.Get("sort"),
		Order:         values.Get("order"),
		Page:          page,
		Size:          size,
	}
}

func resolveAliasColumn(alias string, cfg *config.Config, colByLower map[string]config.ColumnDef) string {
	if c, ok := colByLower[alias]; ok {
		return c.Name
	}
	if cfg == nil {
		return ""
	}
	switch alias {
	case "prompt":
		for _, candidate := range []string{"positive_prompt", "caption", "description", "text"} {
			if c, ok := colByLower[candidate]; ok {
				return c.Name
			}
		}
	case "meta":
		for _, candidate := range []string{"metadata", "params", "parameters", "info"} {
			if c, ok := colByLower[candidate]; ok {
				return c.Name
			}
		}
	}
	return ""
}

func appendColFilter(filters map[string]string, key, val string) {
	if val == "" {
		return
	}
	if existing, ok := filters[key]; ok && existing != "" {
		filters[key] = existing + " " + val
	} else {
		filters[key] = val
	}
}

func parseInlineQueryTokens(
	raw string,
	cfg *config.Config,
	colByLower map[string]config.ColumnDef,
	nameFilter *string,
	pathFilter *string,
	subdirs *[]string,
	extFilter *map[string]bool,
	aspect *string,
	columnFilters map[string]string,
	hasColumns map[string]bool,
) (tokens []Token, terms []string, exclude []string, hasImage *bool) {
	if raw == "" {
		return nil, nil, nil, nil
	}

	rawTokens := Tokenize(raw)
	for _, tok := range rawTokens {
		tokLower := strings.ToLower(tok)

		if tok == "(" {
			tokens = append(tokens, Token{Type: TokenLParen, Value: tok})
			continue
		}
		if tok == ")" {
			tokens = append(tokens, Token{Type: TokenRParen, Value: tok})
			continue
		}
		if strings.EqualFold(tok, "OR") {
			tokens = append(tokens, Token{Type: TokenOR, Value: tok})
			continue
		}

		if tokLower == "has:image" {
			val := true
			hasImage = &val
			continue
		}
		if tokLower == "-has:image" || tokLower == "has:no-image" {
			val := false
			hasImage = &val
			continue
		}

		if strings.HasPrefix(tokLower, "has:no-") {
			colKey := strings.TrimPrefix(tokLower, "has:no-")
			if target := resolveHasColumn(colKey, cfg, colByLower); target != "" {
				hasColumns[target] = false
				continue
			}
		}
		if strings.HasPrefix(tokLower, "-has:") {
			colKey := strings.TrimPrefix(tokLower, "-has:")
			if target := resolveHasColumn(colKey, cfg, colByLower); target != "" {
				hasColumns[target] = false
				continue
			}
		}
		if strings.HasPrefix(tokLower, "has:") {
			colKey := strings.TrimPrefix(tokLower, "has:")
			if target := resolveHasColumn(colKey, cfg, colByLower); target != "" {
				hasColumns[target] = true
				continue
			}
		}

		if strings.HasPrefix(tokLower, "name:") {
			val := strings.Trim(tok[5:], "\"")
			*nameFilter = strings.ToLower(val)
			continue
		}

		if strings.HasPrefix(tokLower, "path:") {
			val := strings.Trim(tok[5:], "\"")
			*pathFilter = strings.ToLower(val)
			continue
		}

		if strings.HasPrefix(tokLower, "subdir:") {
			val := strings.Trim(tok[7:], "\"")
			if val != "" {
				*subdirs = append(*subdirs, val)
			}
			continue
		}
		if strings.HasPrefix(tokLower, "dir:") {
			val := strings.Trim(tok[4:], "\"")
			if val != "" {
				*subdirs = append(*subdirs, val)
			}
			continue
		}

		if strings.HasPrefix(tokLower, "ext:") || strings.HasPrefix(tokLower, "type:") {
			parts := strings.SplitN(tokLower, ":", 2)
			if *extFilter == nil {
				*extFilter = make(map[string]bool)
			}
			for _, e := range strings.Split(strings.Trim(parts[1], "\""), ",") {
				e = strings.TrimSpace(strings.TrimPrefix(e, "."))
				if e != "" {
					(*extFilter)["."+e] = true
				}
			}
			continue
		}

		if strings.HasPrefix(tokLower, "aspect:") {
			val := strings.Trim(tokLower[7:], "\"")
			if val != "" {
				*aspect = val
			}
			continue
		}

		// Generic <column>:<value> or prompt:/meta: inline filter
		if colonIdx := strings.IndexByte(tok, ':'); colonIdx > 0 {
			prefix := strings.ToLower(tok[:colonIdx])
			val := strings.ToLower(strings.Trim(tok[colonIdx+1:], "\""))
			if c, ok := colByLower[prefix]; ok {
				appendColFilter(columnFilters, c.Name, val)
				continue
			}
			if prefix == "prompt" {
				if target := resolveAliasColumn("prompt", cfg, colByLower); target != "" {
					appendColFilter(columnFilters, target, val)
				} else {
					appendColFilter(columnFilters, "__prompt__", val)
				}
				continue
			}
			if prefix == "meta" {
				if target := resolveAliasColumn("meta", cfg, colByLower); target != "" {
					appendColFilter(columnFilters, target, val)
				} else {
					appendColFilter(columnFilters, "__meta__", val)
				}
				continue
			}
		}

		if strings.HasPrefix(tok, "-") && len(tok) > 1 {
			term := strings.ToLower(strings.Trim(tok[1:], "\""))
			if term != "" {
				exclude = append(exclude, term)
				tokens = append(tokens, Token{Type: TokenNOT, Value: "-"})
				tokens = append(tokens, Token{Type: TokenWord, Value: term})
			}
			continue
		}

		term := strings.ToLower(strings.Trim(tok, "\""))
		if term != "" {
			terms = append(terms, term)
			tokens = append(tokens, Token{Type: TokenWord, Value: term})
		}
	}

	return tokens, terms, exclude, hasImage
}

func resolveHasColumn(colKey string, cfg *config.Config, colByLower map[string]config.ColumnDef) string {
	if c, ok := colByLower[colKey]; ok {
		return c.Name
	}
	return resolveAliasColumn(colKey, cfg, colByLower)
}

// Tokenize splits a search string into tokens while preserving quoted phrases and separating parentheses.
func Tokenize(s string) []string {
	var tokens []string
	var current strings.Builder
	inQuotes := false

	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			inQuotes = !inQuotes
			current.WriteByte(c)
		} else if !inQuotes && (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
			flush()
		} else if !inQuotes && (c == '(' || c == ')') {
			flush()
			tokens = append(tokens, string(c))
		} else {
			current.WriteByte(c)
		}
	}
	flush()
	return tokens
}

// EvaluateExpression evaluates a boolean token expression against a row across the given fieldScope.
func EvaluateExpression(tokens []Token, start, end int, row map[string]any, columns []config.ColumnDef, fieldScope map[string]bool) bool {
	if start >= end {
		return true
	}

	groupStart := start
	for i := start; i < end; i++ {
		if tokens[i].Type == TokenOR {
			if evaluateGroup(tokens, groupStart, i, row, columns, fieldScope) {
				return true
			}
			groupStart = i + 1
		}
	}
	return evaluateGroup(tokens, groupStart, end, row, columns, fieldScope)
}

func evaluateGroup(tokens []Token, start, end int, row map[string]any, columns []config.ColumnDef, fieldScope map[string]bool) bool {
	i := start
	notActive := false

	for i < end {
		tok := tokens[i]
		switch tok.Type {
		case TokenNOT:
			notActive = true
			i++
		case TokenLParen:
			parenStart := i + 1
			parenEnd := findMatchingParen(tokens, i)
			groupMatch := EvaluateExpression(tokens, parenStart, parenEnd, row, columns, fieldScope)
			if notActive {
				groupMatch = !groupMatch
				notActive = false
			}
			if !groupMatch {
				return false
			}
			i = parenEnd + 1
		case TokenWord:
			match := matchWord(row, columns, fieldScope, tok.Value)
			if notActive {
				match = !match
				notActive = false
			}
			if !match {
				return false
			}
			i++
		default:
			i++
		}
	}
	return true
}

func findMatchingParen(tokens []Token, start int) int {
	count := 1
	i := start + 1
	for i < len(tokens) && count > 0 {
		if tokens[i].Type == TokenLParen {
			count++
		} else if tokens[i].Type == TokenRParen {
			count--
		}
		i++
	}
	if count > 0 {
		return len(tokens)
	}
	return i - 1
}

func matchWord(row map[string]any, columns []config.ColumnDef, fieldScope map[string]bool, word string) bool {
	searchLower := strings.ToLower(word)
	for _, col := range columns {
		if len(fieldScope) > 0 && !fieldScope[col.Name] {
			continue
		}
		if len(fieldScope) == 0 && !col.Searchable {
			continue
		}
		if val, ok := row[col.Name]; ok && val != nil {
			if strings.Contains(strings.ToLower(fmt.Sprintf("%v", val)), searchLower) {
				return true
			}
		}
	}
	return false
}

// ContainsAllTerms checks that text contains all positive terms and none of the excluded terms.
func ContainsAllTerms(text string, terms []string, exclude []string) bool {
	for _, ex := range exclude {
		if strings.Contains(text, ex) {
			return false
		}
	}
	for _, term := range terms {
		if !strings.Contains(text, term) {
			return false
		}
	}
	return true
}

// MatchesAspect checks if ImageMeta satisfies the requested aspect ratio filter.
func MatchesAspect(meta *image.ImageMeta, aspect string) bool {
	if meta == nil || meta.Width <= 0 || meta.Height <= 0 {
		return false
	}
	w, h := meta.Width, meta.Height
	switch aspect {
	case "square":
		return w == h
	case "portrait":
		return h > w
	case "landscape":
		return w > h
	default:
		if meta.Aspect == aspect {
			return true
		}
		parts := strings.Split(aspect, ":")
		if len(parts) == 2 {
			wTarget, err1 := strconv.ParseFloat(parts[0], 64)
			hTarget, err2 := strconv.ParseFloat(parts[1], 64)
			if err1 == nil && err2 == nil && hTarget > 0 {
				targetRatio := wTarget / hTarget
				actualRatio := float64(w) / float64(h)
				return math.Abs(targetRatio-actualRatio) < 0.05
			}
		}
		return false
	}
}

// BuildSnippet builds a ~120-char excerpt centered around term (ported from qimg).
func BuildSnippet(text string, term string) string {
	clean := strings.ReplaceAll(text, "\n", " ")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return ""
	}

	if term == "" {
		if len(clean) > 120 {
			return clean[:117] + "..."
		}
		return clean
	}

	idx := strings.Index(strings.ToLower(clean), strings.ToLower(term))
	if idx == -1 {
		if len(clean) > 120 {
			return clean[:117] + "..."
		}
		return clean
	}

	start := idx - 40
	prefix := "..."
	if start <= 0 {
		start = 0
		prefix = ""
	}

	end := start + 120
	suffix := "..."
	if end >= len(clean) {
		end = len(clean)
		suffix = ""
	}

	return prefix + strings.TrimSpace(clean[start:end]) + suffix
}

// ParseRowDate attempts to parse a Parquet datetime value (string or unix timestamp).
func ParseRowDate(val any) (time.Time, bool) {
	if val == nil {
		return time.Time{}, false
	}

	switch v := val.(type) {
	case time.Time:
		return v, true
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return time.Time{}, false
		}
		for _, layout := range rowDateFormats {
			if t, err := time.Parse(layout, v); err == nil {
				return t, true
			}
		}
		if num, err := strconv.ParseInt(v, 10, 64); err == nil {
			return parseUnixTimestamp(num)
		}
		return time.Time{}, false
	case int:
		return parseUnixTimestamp(int64(v))
	case int32:
		return parseUnixTimestamp(int64(v))
	case int64:
		return parseUnixTimestamp(v)
	case float64:
		return parseUnixTimestamp(int64(v))
	default:
		return time.Time{}, false
	}
}

func parseUnixTimestamp(num int64) (time.Time, bool) {
	if num < 946684800 { // before year 2000 in seconds
		return time.Time{}, false
	}
	if num > 1e16 { // nanoseconds
		return time.Unix(0, num), true
	}
	if num > 1e13 { // microseconds
		return time.UnixMicro(num), true
	}
	if num > 1e11 { // milliseconds
		return time.UnixMilli(num), true
	}
	return time.Unix(num, 0), true
}
