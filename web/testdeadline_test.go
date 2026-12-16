//go:build darwin || linux || windows

package web

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// binaryStart is when this test binary started. Package variables are
// initialised before TestMain runs, and cmd/go measures -timeout from the
// binary's start when it decides to kill it.
var binaryStart = time.Now()

// deadlineMargin is how long before -timeout a waiting scenario gives up, so
// it still returns the message naming what it was waiting for instead of being
// killed in the middle of the wait.
const deadlineMargin = 30 * time.Second

// noTimeoutLimit bounds a wait when the binary runs with -test.timeout=0, or
// directly without the flag, where go test sets no deadline at all.
const noTimeoutLimit = 10 * time.Minute

// untilTestDeadline is how long a GUI scenario may still wait for something it
// is owed (a page's report, a callback, a window reaching a state): until
// shortly before this binary's -timeout. A loaded machine can hold a WebView
// back for many seconds, so the only limit on a wait whose outcome is expected
// is the one go test enforces anyway; a scenario that really hangs still ends
// with its own message.
//
// The scenarios run in TestMain, before testing starts its -timeout alarm, so
// the deadline is measured from the binary's start rather than read from
// t.Deadline. It needs the flags parsed, which TestMain and testing both do
// before any scenario runs.
func untilTestDeadline() time.Duration {
	limit := noTimeoutLimit
	if f := flag.Lookup("test.timeout"); f != nil {
		if getter, ok := f.Value.(flag.Getter); ok {
			if d, ok := getter.Get().(time.Duration); ok && d > 0 {
				limit = d
			}
		}
	}
	return max(time.Until(binaryStart.Add(limit))-deadlineMargin, 0)
}

// fixedWaitFloor is the shortest fixed limit the guard below treats as a wait
// on an outcome. Shorter constants in these tests are delays that drive a
// scenario (close the window after a second, observe for three), not limits on
// something the scenario is owed.
const fixedWaitFloor = 5 * time.Second

// TestScenarioWaitsFollowTheTestDeadline reads this package's test files and
// fails on any wait whose limit is a fixed constant of fixedWaitFloor or more
// in time.After, time.AfterFunc, time.NewTimer, time.Sleep or
// context.WithTimeout: under load such a limit runs out before the WebView
// answers and turns a slow run into a failure. Those waits take
// untilTestDeadline() instead. A probe whose running out leads to a skip, not
// a failure, goes through probeUntil, which this guard does not read.
func TestScenarioWaitsFollowTheTestDeadline(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("listing the test files: %v (%d files)", err, len(files))
	}
	limitArg := map[string]int{"After": 0, "AfterFunc": 0, "NewTimer": 0, "Sleep": 0, "WithTimeout": 1}
	fset := token.NewFileSet()
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || (pkg.Name != "time" && pkg.Name != "context") {
				return true
			}
			i, ok := limitArg[sel.Sel.Name]
			if !ok || (sel.Sel.Name == "WithTimeout") != (pkg.Name == "context") || len(call.Args) <= i {
				return true
			}
			if d, ok := constDuration(call.Args[i]); ok && d >= fixedWaitFloor {
				t.Errorf("%s: %s.%s waits a fixed %v; a wait on an outcome takes untilTestDeadline()",
					fset.Position(call.Pos()), pkg.Name, sel.Sel.Name, d)
			}
			return true
		})
	}
}

// constDuration evaluates the duration forms these tests write: an integer
// literal times a time unit, in either order, a bare unit, and parentheses.
func constDuration(e ast.Expr) (time.Duration, bool) {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return constDuration(e.X)
	case *ast.SelectorExpr:
		pkg, ok := e.X.(*ast.Ident)
		if !ok || pkg.Name != "time" {
			return 0, false
		}
		units := map[string]time.Duration{"Nanosecond": time.Nanosecond, "Microsecond": time.Microsecond,
			"Millisecond": time.Millisecond, "Second": time.Second, "Minute": time.Minute, "Hour": time.Hour}
		d, ok := units[e.Sel.Name]
		return d, ok
	case *ast.BasicLit:
		if e.Kind != token.INT {
			return 0, false
		}
		n, err := strconv.ParseInt(e.Value, 0, 64)
		return time.Duration(n), err == nil
	case *ast.BinaryExpr:
		if e.Op != token.MUL {
			return 0, false
		}
		x, okx := constDuration(e.X)
		y, oky := constDuration(e.Y)
		return x * y, okx && oky
	}
	return 0, false
}

// TestConstDurationReadsTheWrittenForms keeps the guard's evaluator honest:
// a form it cannot read would let a fixed wait through unnoticed.
func TestConstDurationReadsTheWrittenForms(t *testing.T) {
	for src, want := range map[string]time.Duration{
		"15 * time.Second":         15 * time.Second,
		"time.Second * 20":         20 * time.Second,
		"(10 * time.Second)":       10 * time.Second,
		"time.Minute":              time.Minute,
		"500 * time.Millisecond":   500 * time.Millisecond,
		"2 * (3 * time.Second)":    6 * time.Second,
		"0x10 * time.Second":       16 * time.Second,
		"untilTestDeadline()":      -1,
		"limit * time.Second":      -1,
		"15 * time.Second / 2":     -1,
		"time.Duration(n) * 1e9":   -1,
		"pkg.Second * 15":          -1,
		"15 * time.Fortnight":      -1,
		"time.Second + time.Hour":  -1,
		"(time.Second) * (2)":      2 * time.Second,
		"3 * 4 * time.Millisecond": 12 * time.Millisecond,
	} {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		got, ok := constDuration(e)
		if want < 0 {
			if ok {
				t.Errorf("%s: read as the constant %v, want not constant", src, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("%s: got %v (constant %v), want %v", src, got, ok, want)
		}
	}
}

// TestUntilTestDeadlineFollowsTheTimeoutFlag sets -test.timeout to known
// values and checks the wait each one gives: the binary's start plus the
// timeout, less the margin, or noTimeoutLimit when the flag sets none, and
// never less than nothing once that moment has passed.
// testing reads the flag once, when it starts its alarm, so changing it here
// does not move the alarm; the old value is put back afterwards.
func TestUntilTestDeadlineFollowsTheTimeoutFlag(t *testing.T) {
	f := flag.Lookup("test.timeout")
	if f == nil {
		t.Fatal("testing registered no test.timeout flag")
	}
	old := f.Value.String()
	defer func() {
		if err := f.Value.Set(old); err != nil {
			t.Errorf("restoring test.timeout %q: %v", old, err)
		}
	}()
	for _, c := range []struct {
		flag  string
		limit time.Duration
	}{{"1h", time.Hour}, {"3h", 3 * time.Hour}, {"0", noTimeoutLimit}} {
		if err := f.Value.Set(c.flag); err != nil {
			t.Fatalf("setting test.timeout %q: %v", c.flag, err)
		}
		want := max(time.Until(binaryStart.Add(c.limit))-deadlineMargin, 0)
		got := untilTestDeadline()
		if diff := want - got; diff < 0 || diff > time.Second {
			t.Errorf("-test.timeout=%s: untilTestDeadline() = %v, want %v (binary start plus %v, less %v)",
				c.flag, got, want, c.limit, deadlineMargin)
		}
	}
}
