package store

import "testing"

func TestContextKind(t *testing.T) {
	cases := []struct {
		name            string
		distinct, total int
		maxCount        int
		want            string
	}{
		{name: "one value", distinct: 1, total: 284, maxCount: 284, want: contextConstant},
		{name: "few warehouses", distinct: 6, total: 284, maxCount: 247, want: contextSpread},
		{name: "repeated skus", distinct: 205, total: 284, maxCount: 12, want: contextSpread},
		{name: "repeated request ids", distinct: 68, total: 284, maxCount: 18, want: contextSpread},
		{name: "mostly unique urls", distinct: 234, total: 284, maxCount: 3, want: contextUnique},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := contextKind(tc.distinct, tc.total, tc.maxCount); got != tc.want {
				t.Fatalf("kind %s, want %s", got, tc.want)
			}
		})
	}
}

func TestExtraScalarsSkipsObjects(t *testing.T) {
	payload := []byte(`{"extra":{"sku":"ABC","warehouse_id":23,"ok":true,"nested":{"a":1},"list":[1],"blank":""}}`)
	got := extraScalars(payload)
	if got["sku"] != "ABC" || got["warehouse_id"] != "23" || got["ok"] != "true" {
		t.Fatalf("scalars %#v", got)
	}
	if _, ok := got["nested"]; ok {
		t.Fatal("nested object included")
	}
	if _, ok := got["list"]; ok {
		t.Fatal("array included")
	}
	if _, ok := got["blank"]; ok {
		t.Fatal("blank included")
	}
}

func TestIssueContextGroupsExtra(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"extra": map[string]any{"sku": "A", "note": "same", "blob": map[string]any{"x": 1}}}))
	in.ingest(eventJSON(t, map[string]any{"extra": map[string]any{"sku": "B", "note": "same"}}))
	in.ingest(eventJSON(t, map[string]any{"extra": map[string]any{"sku": "A", "note": "same"}}))
	groups := map[string]ContextGroup{}
	for _, g := range in.detail("APP-1").Context {
		groups[g.Key] = g
	}
	sku := groups["sku"]
	if sku.Kind != contextSpread || sku.Distinct != 2 || sku.Total != 3 {
		t.Fatalf("sku %#v", sku)
	}
	if sku.Values[0].Value != "A" || sku.Values[0].Count != 2 {
		t.Fatalf("sku values %#v", sku.Values)
	}
	note := groups["note"]
	if note.Kind != contextConstant || note.Values[0].Value != "same" {
		t.Fatalf("note %#v", note)
	}
	if _, ok := groups["blob"]; ok {
		t.Fatal("nested extra key was grouped")
	}
}
