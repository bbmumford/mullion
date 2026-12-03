package native

import "testing"

var (
	builtAttrs AttrSet
	builtStyle TextStyleAttrs
)

// The builders call each setter through a func value, which escape analysis
// must assume keeps its argument; noescape is what keeps the struct being
// built on the builder's stack. An allocation per call means it went to the
// heap.
func TestBuildersKeepTheirStructOnTheStack(t *testing.T) {
	attrs := []AttrsFn{Row, Pad(4), FixSize(20, 20)}
	style := []TextStyleFn{FontSize(12)}
	base := Attrs()
	var baseStyle TextStyleAttrs
	cases := []struct {
		name string
		fn   func()
	}{
		{"Attrs", func() { builtAttrs = Attrs(attrs...) }},
		{"AttrsWith", func() { builtAttrs = AttrsWith(base, attrs...) }},
		{"TextStyleWith", func() { builtStyle = TextStyleWith(baseStyle, style...) }},
	}
	for _, c := range cases {
		if n := testing.AllocsPerRun(100, c.fn); n != 0 {
			t.Errorf("%s allocates %v times per call, want 0", c.name, n)
		}
	}
}
