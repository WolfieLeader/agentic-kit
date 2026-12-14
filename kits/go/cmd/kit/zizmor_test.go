package main

import (
	"encoding/json/v2"
	"strconv"
	"testing"
)

func TestZizmorProblems(t *testing.T) {
	t.Parallel()

	// zizmor 1.33.1 --format json, cut down to the fields the kit reads.
	finding := func(ident, persona string, row, column int) string {
		return `{"ident":"` + ident + `","desc":"d","determinations":{"persona":"` + persona + `"},"locations":[` +
			`{"symbolic":{"key":{"Local":{"verbatim_path":"./.github/workflows/ci.yml"}},"annotation":"a","kind":"Related"},` +
			`"concrete":{"location":{"start_point":{"row":0,"column":0}}}},` +
			`{"symbolic":{"key":{"Local":{"verbatim_path":"./.github/workflows/ci.yml"}},"annotation":"a","kind":"Primary"},` +
			`"concrete":{"location":{"start_point":{"row":` + strconv.Itoa(row) + `,"column":` + strconv.Itoa(column) + `}}}}]}`
	}

	var found []zizmorFinding
	if err := json.Unmarshal([]byte("["+
		finding("template-injection", "Pedantic", 20, 99)+","+
		finding("template-injection", "Pedantic", 20, 23)+","+
		finding("template-injection", "Pedantic", 20, 23)+","+
		finding("concurrency-limits", "Auditor", 1, 0)+","+
		finding("unpinned-uses", "Regular", 8, 0)+"]"), &found); err != nil {
		t.Fatal(err)
	}

	want := ".github/workflows/ci.yml:9:1: unpinned-uses: a (d)\n" +
		".github/workflows/ci.yml:21:24: template-injection: a (d)\n" +
		".github/workflows/ci.yml:21:100: template-injection: a (d)"
	if err := zizmorProblems(found); err == nil || err.Error() != want {
		t.Errorf("zizmorProblems() = %v, want\n%s", err, want)
	}

	if err := zizmorProblems(nil); err != nil {
		t.Errorf("zizmorProblems(nil) = %v, want nil", err)
	}
}
