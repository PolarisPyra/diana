package jsonx

import "testing"

func TestPyDumps(t *testing.T) {
	v := O("a", 1, "b", []any{1.5, "é😀\x7f\n\""}, "c", nil, "d", true, "e", New())
	// python3 -c 'import json; print(json.dumps(...))'
	want := "{\"a\": 1, \"b\": [1.5, \"\\u00e9\\ud83d\\ude00\\u007f\\n\\\"\"], \"c\": null, \"d\": true, \"e\": {}}"
	if got := PyDumps(v, true); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := PyDumps(New(), true); got != "{}" {
		t.Errorf("empty: %s", got)
	}
	if got := PyDumps(O("k", "é"), false); got != `{"k": "é"}` {
		t.Errorf("ensure_ascii=False: %s", got)
	}
}
