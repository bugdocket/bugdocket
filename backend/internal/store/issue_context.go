package store

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
)

const (
	contextConstant = "constant"
	contextSpread   = "spread"
	contextUnique   = "unique"
	contextPreview  = 8
)

func (s *Store) issueContext(ctx context.Context, issueID string) ([]ContextGroup, error) {
	rows, err := s.pool.Query(ctx, `SELECT payload FROM events WHERE issue_id = $1`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]map[string]int{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		for k, v := range extraScalars(payload) {
			if counts[k] == nil {
				counts[k] = map[string]int{}
			}
			counts[k][v]++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]ContextGroup, 0, len(counts))
	for key, vals := range counts {
		list := make([]TagValue, 0, len(vals))
		total := 0
		maxCount := 0
		for v, n := range vals {
			list = append(list, TagValue{Value: v, Count: n})
			total += n
			if n > maxCount {
				maxCount = n
			}
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].Count != list[j].Count {
				return list[i].Count > list[j].Count
			}
			return list[i].Value < list[j].Value
		})
		out = append(out, ContextGroup{
			Key:      key,
			Kind:     contextKind(len(list), total, maxCount),
			Values:   list,
			Total:    total,
			Distinct: len(list),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if contextRank(out[i].Kind) != contextRank(out[j].Kind) {
			return contextRank(out[i].Kind) < contextRank(out[j].Kind)
		}
		if out[i].Distinct != out[j].Distinct {
			return out[i].Distinct < out[j].Distinct
		}
		return out[i].Key < out[j].Key
	})
	return out, nil
}

// contextKind splits extra keys the way the issue page shows them.
// A single value is constant. A different value on almost every event, with no
// value repeated more than a few times, is unique. Everything else is spread.
func contextKind(distinct, total, maxCount int) string {
	if distinct <= 1 {
		return contextConstant
	}
	if distinct > contextPreview && total > 0 && maxCount <= 3 && distinct*4 >= total*3 {
		return contextUnique
	}
	return contextSpread
}

func contextRank(kind string) int {
	switch kind {
	case contextConstant:
		return 0
	case contextSpread:
		return 1
	default:
		return 2
	}
}

func extraScalars(payload []byte) map[string]string {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil
	}
	extra, ok := raw["extra"].(map[string]any)
	if !ok {
		return nil
	}
	out := map[string]string{}
	for k, v := range extra {
		s, ok := formatExtraScalar(v)
		if !ok || k == "" || s == "" {
			continue
		}
		out[k] = s
	}
	return out
}

func formatExtraScalar(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	case json.Number:
		return t.String(), true
	default:
		return "", false
	}
}
