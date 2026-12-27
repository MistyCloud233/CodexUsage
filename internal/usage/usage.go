// Adapted from CodexScope v0.1.9 under MIT. See licenses/CodexScope.txt.
package usage

import "github.com/tidwall/gjson"

// Usage mirrors the token fields emitted by Codex token_count events.
// Total is kept from the log when present; it is not recomputed from the
// other fields because Codex may define totals differently across versions.
type Usage struct {
	Input     int64 `json:"input_tokens"`
	Cached    int64 `json:"cached_input_tokens"`
	Output    int64 `json:"output_tokens"`
	Reasoning int64 `json:"reasoning_output_tokens"`
	Total     int64 `json:"total_tokens"`
}

func usageSnapshotResult(value gjson.Result) (Usage, bool) {
	if !value.Exists() || !value.IsObject() {
		return Usage{}, false
	}
	hasValue := false
	read := func(key string) int64 {
		result := value.Get(key)
		if !result.Exists() {
			return 0
		}
		hasValue = true
		raw := result.Int()
		if raw < 0 {
			return 0
		}
		return raw
	}
	usage := Usage{
		Input:     read("input_tokens"),
		Cached:    read("cached_input_tokens"),
		Output:    read("output_tokens"),
		Reasoning: read("reasoning_output_tokens"),
		Total:     read("total_tokens"),
	}
	return usage, hasValue
}

func usageDelta(current, previous Usage) (Usage, bool) {
	// Codex often reports cumulative total_token_usage. The dashboard needs
	// per-event usage, so subtract the previous total and clamp negative values
	// to tolerate log rewrites or counter resets.
	usage := Usage{
		Input:     max(0, current.Input-previous.Input),
		Cached:    max(0, current.Cached-previous.Cached),
		Output:    max(0, current.Output-previous.Output),
		Reasoning: max(0, current.Reasoning-previous.Reasoning),
		Total:     max(0, current.Total-previous.Total),
	}
	return usage, usage.Input != 0 || usage.Cached != 0 || usage.Output != 0 || usage.Reasoning != 0 || usage.Total != 0
}
