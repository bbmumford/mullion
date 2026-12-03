package widgets

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTextRingAppendAndEvict(t *testing.T) {
	r := NewTextRingSize(64, 32)
	r.AppendLine("one")
	r.AppendLine("two")
	r.AppendLine("three")
	if r.Len() != 3 {
		t.Fatalf("Len=%d want 3", r.Len())
	}
	if r.Line(0) != "one" || r.Line(1) != "two" || r.Line(2) != "three" {
		t.Fatalf("lines=%q %q %q", r.Line(0), r.Line(1), r.Line(2))
	}

	for i := 0; i < 40; i++ {
		r.AppendLine(fmt.Sprintf("line-%02d-xxxxxxxx", i))
	}
	if r.Bytes() > int64(r.Cap()) {
		t.Fatalf("Bytes=%d > Cap=%d", r.Bytes(), r.Cap())
	}
	if r.DroppedLines() == 0 {
		t.Fatal("expected some dropped lines")
	}
	for i := 0; i < r.Len(); i++ {
		s := r.Line(i)
		if !strings.HasPrefix(s, "line-") {
			t.Fatalf("line %d = %q", i, s)
		}
	}
}

func TestTextRingLineIDStableAcrossEvict(t *testing.T) {
	r := NewTextRingSize(48, 32)
	r.AppendLine("a")
	r.AppendLine("b")
	idB := r.LineID(1)
	for i := 0; i < 30; i++ {
		r.AppendLine(fmt.Sprintf("x%02dxxxxxx", i))
	}
	for i := 0; i < r.Len(); i++ {
		if r.Line(i) == "b" {
			if r.LineID(i) != idB {
				t.Fatalf("LineID for b changed: %d → %d", idB, r.LineID(i))
			}
		}
	}
}

func TestTextRingAppendRaw(t *testing.T) {
	r := NewTextRingSize(256, 32)
	r.Append([]byte("hello"))
	if r.Len() != 1 || r.Line(0) != "hello" {
		t.Fatalf("open fragment: Len=%d Line0=%q", r.Len(), r.Line(0))
	}
	r.Append([]byte(" world\nmore\n"))
	if r.Len() != 2 {
		t.Fatalf("Len=%d want 2 (hello world, more)", r.Len())
	}
	if r.Line(0) != "hello world" || r.Line(1) != "more" {
		t.Fatalf("%q / %q", r.Line(0), r.Line(1))
	}
}

func TestTextRingEmptyLines(t *testing.T) {
	r := NewTextRingSize(64, 16)
	r.AppendLine("")
	r.AppendLine("x")
	r.AppendLine("")
	if r.Len() != 3 {
		t.Fatalf("Len=%d", r.Len())
	}
	if r.Line(0) != "" || r.Line(1) != "x" || r.Line(2) != "" {
		t.Fatalf("%q %q %q", r.Line(0), r.Line(1), r.Line(2))
	}
}

func TestTextRingWrapPhysical(t *testing.T) {
	r := NewTextRingSize(32, 16)
	for i := 0; i < 20; i++ {
		r.AppendLine(fmt.Sprintf("%02d-aaaa", i)) // 8 bytes + nl = 9
	}
	if r.Len() == 0 {
		t.Fatal("empty after fills")
	}
	var total int
	for i := 0; i < r.Len(); i++ {
		total += len(r.Line(i))
	}
	if total == 0 {
		t.Fatal("all empty lines")
	}
}

func TestTextRingMaxLinesIndependentOfBytes(t *testing.T) {
	// Plenty of byte room; line ring of 4 forces forgetting boundaries.
	r := NewTextRingSize(1<<20, 4)
	for i := 0; i < 10; i++ {
		r.AppendLine(fmt.Sprintf("L%d", i))
	}
	if r.Len() != 4 {
		t.Fatalf("Len=%d want 4", r.Len())
	}
	if r.Line(0) != "L6" || r.Line(3) != "L9" {
		t.Fatalf("got %q .. %q", r.Line(0), r.Line(3))
	}
	if r.LineID(0) != 6 {
		t.Fatalf("first LineID=%d want 6", r.LineID(0))
	}
	// bytes for forgotten lines may still sit in the ring until Cap binds
	if r.Bytes() == 0 {
		t.Fatal("expected retained bytes")
	}
}

func TestTextRingMonotonicIDsPastWrap(t *testing.T) {
	r := NewTextRingSize(64, 8)
	var lastID int64 = -1
	for i := 0; i < 200; i++ {
		r.AppendLine(fmt.Sprintf("n%03d-xxxx", i))
		id := r.LineID(r.Len() - 1)
		if id <= lastID {
			t.Fatalf("LineID not monotonic: %d after %d", id, lastID)
		}
		lastID = id
	}
	if r.LineID(0) < 100 {
		t.Fatalf("expected first retained id well past wrap, got %d", r.LineID(0))
	}
	// every retained line readable and matches its id suffix pattern
	for i := 0; i < r.Len(); i++ {
		want := fmt.Sprintf("n%03d-xxxx", r.LineID(i))
		if got := r.Line(i); got != want {
			t.Fatalf("line %d id=%d: %q want %q", i, r.LineID(i), got, want)
		}
	}
}

func TestTextRingChunkBoundaries(t *testing.T) {
	r := NewTextRingSize(256, 64)
	// split lines across Append calls
	r.Append([]byte("aa"))
	r.Append([]byte("bb\ncc"))
	r.Append([]byte("dd\ne"))
	r.Append([]byte("e\n"))
	want := []string{"aabb", "ccdd", "ee"}
	if r.Len() != len(want) {
		t.Fatalf("Len=%d want %d", r.Len(), len(want))
	}
	for i, w := range want {
		if g := r.Line(i); g != w {
			t.Fatalf("Line(%d)=%q want %q", i, g, w)
		}
	}
}

// TestTextRingFloodAppendCost fills rings past capacity and checks that an
// append does no work in proportion to what the ring holds (no starts-slice
// copies once full). Once full, an append allocates nothing. A ring 64 times
// larger must append a chunk at a cost of the same order: a copy of the line
// starts would scale the cost with the ring, while memory caches alone stay
// within a few times. Each cost is the best of five timed runs, so a burst of
// load lengthens a run without deciding the outcome.
//
// The ratio cannot see an Append that is slow at every size, so each ring's
// best cost must also stay under appendBudget. A chunk costs well under a
// microsecond on a desktop machine; the budget is tens of times that, so a
// slower machine or a loaded one still passes and only an Append that does
// real extra work per call fails. A race build instruments every memory
// access and runs some tens of times slower, so it gets raceAllowance times
// the budget. Run with -v to see the timings:
//
//	go test ./native/widgets -run TestTextRingFloodAppendCost -v
func TestTextRingFloodAppendCost(t *testing.T) {
	const (
		smallCap = 64 << 10 // bytes; lines are capped at a byte count's eighth so bytes bind first
		scale    = 64
		chunkN   = 256 // bytes per Append, with newlines
		rounds   = 2000

		appendBudget  = 25 * time.Microsecond
		raceAllowance = 20
	)
	budget := appendBudget
	if raceBuild {
		budget *= raceAllowance
	}

	// build a chunk of ~chunkN bytes of short lines
	var chunk []byte
	for len(chunk) < chunkN {
		chunk = fmt.Appendf(chunk, "flood-%d-xxxxxxxx\n", len(chunk))
	}

	steadyCost := func(byteCap int) (time.Duration, *TextRing) {
		r := NewTextRingSize(byteCap, byteCap/8)
		for i := 0; i < (byteCap/len(chunk))*2; i++ { // fill to capacity and wrap
			r.Append(chunk)
		}
		if r.Bytes() > int64(byteCap) {
			t.Fatalf("Bytes=%d > Cap=%d", r.Bytes(), byteCap)
		}
		if r.DroppedLines() == 0 && r.Bytes() < int64(byteCap)/2 {
			t.Fatalf("expected to be near/full after fill; Bytes=%d dropped=%d", r.Bytes(), r.DroppedLines())
		}
		if n := testing.AllocsPerRun(200, func() { r.Append(chunk) }); n != 0 {
			t.Fatalf("a full ring of %d bytes allocates %v times per append, want 0", byteCap, n)
		}
		best := time.Duration(-1)
		for run := 0; run < 5; run++ {
			t0 := time.Now()
			for i := 0; i < rounds; i++ {
				r.Append(chunk)
			}
			if d := time.Since(t0) / rounds; best < 0 || d < best {
				best = d
			}
		}
		return best, r
	}

	small, _ := steadyCost(smallCap)
	large, r := steadyCost(smallCap * scale)
	t.Logf("steady append per chunk: %v at %d bytes, %v at %d bytes; Bytes=%d Len=%d droppedLines=%d",
		small, smallCap, large, smallCap*scale, r.Bytes(), r.Len(), r.DroppedLines())
	if large > 24*small {
		t.Fatalf("append cost grows with the ring: %v per chunk at %d bytes against %v at %d bytes — starts ring likely copying",
			large, smallCap*scale, small, smallCap)
	}
	for _, c := range []struct {
		cost time.Duration
		size int
	}{{small, smallCap}, {large, smallCap * scale}} {
		if c.cost > budget {
			t.Fatalf("a full ring of %d bytes takes %v per %d-byte chunk at best, over the %v budget (race build: %v)",
				c.size, c.cost, len(chunk), budget, raceBuild)
		}
	}

	// spot-check boundaries after flood: every line non-empty-ish and LineID contiguous
	n := r.Len()
	if n == 0 {
		t.Fatal("no lines after flood")
	}
	for i := 0; i < n; i++ {
		if r.LineID(i) != r.LineID(0)+int64(i) {
			t.Fatalf("LineID gap at %d", i)
		}
		s := r.Line(i)
		if !strings.HasPrefix(s, "flood-") {
			t.Fatalf("Line(%d)=%q", i, s)
		}
	}
}
