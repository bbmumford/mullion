package native

import (
	"strings"
	"testing"
)

// compactJson shows a value as one line of JSON, and says why when the value
// cannot be marshalled instead of showing nothing.
func TestCompactJson(t *testing.T) {
	if got := compactJson(map[string][]int{"a": {1, 2}}); got != `{"a":[1,2]}` {
		t.Fatalf("compactJson = %q, want %q", got, `{"a":[1,2]}`)
	}
	if got := compactJson(func() {}); !strings.HasPrefix(got, "json: ") {
		t.Fatalf("compactJson(func) = %q, want the marshal error", got)
	}
}
