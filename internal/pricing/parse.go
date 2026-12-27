// Package pricing reads only the public Standard text and Codex tables.
// It accepts no user data, endpoints, credentials or local model names.
package pricing

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// All prices are USD per million tokens. A nil cache rate is unavailable, not free.
type Unit struct {
	Input  float64  `json:"input"`
	Cached *float64 `json:"cached,omitempty"`
	Output float64  `json:"output"`
}
type Rates struct {
	Short Unit  `json:"short"`
	Long  *Unit `json:"long,omitempty"`
	Limit int   `json:"limit,omitempty"`
}
type Version struct {
	Rates
	From      int64 `json:"from,omitempty"`      // Unix milliseconds, omitted for the bundled baseline
	Effective bool  `json:"effective,omitempty"` // explicit source date, not first observation
}

var (
	errFormat    = errors.New("unrecognized Standard pricing document")
	idPattern    = regexp.MustCompile(`^[a-z][a-z0-9._-]{0,95}$`)
	pricePattern = regexp.MustCompile(`^\$[0-9]+(\.[0-9]+)?$`)
	limitPattern = regexp.MustCompile(`up to ([0-9,]+) input tokens, including cached input`)
)

func validPrice(p float64) bool { return p > 0 && p <= 100000 }
func (u Unit) valid() bool {
	return validPrice(u.Input) && validPrice(u.Output) && (u.Cached == nil || validPrice(*u.Cached))
}
func (r Rates) valid() bool {
	return r.Short.valid() && ((r.Long == nil && r.Limit == 0) ||
		(r.Long != nil && r.Long.valid() && r.Limit > 0 && r.Limit <= 100000000))
}
func usd(cell string) float64 {
	if !pricePattern.MatchString(cell) {
		return 0
	}
	n, _ := strconv.ParseFloat(cell[1:], 64)
	return n
}

func columns(line string) []string {
	fields := strings.Split(strings.Trim(line, "|"), "|")
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	return fields
}

// Table boundaries and column names matter. Other sections contain the same
// IDs with Fast, Batch, audio, and tool prices.
func Parse(doc string) (map[string]Version, error) {
	doc = strings.ReplaceAll(doc, "\r\n", "\n")
	intro, after, ok := strings.Cut(doc, "\n### Standard pricing data\n")
	if !ok || !strings.Contains(intro, "Prices per 1M tokens.") {
		return nil, errFormat
	}
	match := limitPattern.FindStringSubmatch(intro)
	if match == nil {
		return nil, errFormat
	}
	limit, err := strconv.Atoi(strings.ReplaceAll(match[1], ",", ""))
	if err != nil || limit <= 0 {
		return nil, errFormat
	}
	text, _, ok := strings.Cut(after, "\n### Fast pricing data\n")
	if !ok {
		return nil, errFormat
	}
	_, special, ok := strings.Cut(after, `<a id="specialized-models"></a>`)
	if !ok {
		return nil, errFormat
	}
	standard, _, ok := strings.Cut(special, "\nFast\n")
	if !ok || !strings.Contains(standard, "\nStandard\n") || !strings.Contains(standard, "Prices per 1M tokens.") {
		return nil, errFormat
	}

	out := make(map[string]Version)
	if !readTables(text, false, limit, out) || !readTables(standard, true, limit, out) {
		return nil, errFormat
	}
	return out, nil
}

func readTables(section string, codex bool, limit int, out map[string]Version) bool {
	lines := strings.Split(section, "\n")
	var regular, tiered int
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "|") {
			continue
		}
		header := columns(line)
		positions := make(map[string]int, len(header))
		for j, key := range header {
			if _, dup := positions[key]; dup {
				return false
			}
			positions[key] = j
		}
		_, hasCategory := positions["Category"]
		if hasCategory != codex {
			return false
		}
		_, hasLong := positions["Long context input"]
		i++
		if i >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i]), "| ---") || len(columns(strings.TrimSpace(lines[i]))) != len(header) {
			return false
		}
		for i+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i+1]), "|") {
			i++
			fields := columns(strings.TrimSpace(lines[i]))
			if len(fields) != len(header) {
				return false
			}
			get := func(key string) string {
				if idx, ok := positions[key]; ok {
					return fields[idx]
				}
				return ""
			}
			if codex && get("Category") != "Codex" {
				continue
			}
			model := get("Model")
			if hasLong {
				model = strings.TrimSuffix(model, " (<"+strconv.Itoa(limit/1000)+"K context length)")
			}
			if !idPattern.MatchString(model) {
				return false
			}
			unit := func(prefix string) Unit {
				input, output, cached := get("Input"), get("Output"), get("Cached input")
				if prefix != "" {
					input, output, cached = get(prefix+"input"), get(prefix+"output"), get(prefix+"cached input")
				}
				u := Unit{Input: usd(input), Output: usd(output)}
				if cached != "-" {
					v := usd(cached)
					u.Cached = &v
				}
				return u
			}
			var v Version
			if hasLong {
				v.Short = unit("Short context ")
				long := unit("Long context ")
				v.Long = &long
				v.Limit = limit
				tiered++
			} else {
				v.Short = unit("")
				regular++
			}
			if date := get("Effective date"); date != "" && date != "-" {
				when, err := time.Parse(time.DateOnly, date)
				if err != nil {
					return false
				}
				v.From = when.UnixMilli()
				v.Effective = true
			}
			if _, duplicate := out[model]; duplicate || !v.valid() {
				return false
			}
			out[model] = v
		}
	}
	// Fail closed if a partial response drops a table.
	if codex {
		return regular+tiered > 0
	}
	return regular > 0 && tiered > 0
}
