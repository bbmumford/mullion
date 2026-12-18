//go:build darwin && !ios

package mullion

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/bbmumford/mullion/native"
)

// hiddenChildEnv carries, to the child process, the time by which it has to
// have reported: a Go-drawn window enters the platform's loop and never
// returns, so it runs in a process of its own.
const hiddenChildEnv = "MULLION_HIDDEN_WINDOW_DEADLINE"

func TestMain(m *testing.M) {
	if v := os.Getenv(hiddenChildEnv); v != "" {
		hiddenWindowChild(v)
		return
	}
	os.Exit(m.Run())
}

// hiddenWindowChild runs an application whose Go-drawn window starts Hidden,
// beside nothing else, and prints one RESULT line: OnReady has to run although
// no frame is drawn, the window has to be off screen at first, on screen after
// ShowWindow, and off screen again after HideWindow.
func hiddenWindowChild(deadline string) {
	ns, _ := strconv.ParseInt(deadline, 10, 64)
	until := time.Unix(0, ns)
	result := func(s string) {
		fmt.Println("RESULT " + s)
		os.Exit(0)
	}
	err := Run(App{
		Name:       "hidden-window-test",
		Background: true,
		Window: &Window{Title: "hidden", Width: 240, Height: 160, Hidden: true, Quiet: true,
			Draw: func() { native.Label("hidden") }},
		OnReady: func(s *Session) error {
			go func() {
				visible := func() bool {
					got := make(chan bool, 1)
					s.Do(func() {
						got <- objc.Send[bool](objc.ID(uintptr(s.NativeWindow())), objc.RegisterName("isVisible"))
					})
					return <-got
				}
				waitFor := func(want bool) bool {
					for time.Now().Before(until) {
						if visible() == want {
							return true
						}
						time.Sleep(20 * time.Millisecond)
					}
					return false
				}
				if visible() {
					result("visible at start")
				}
				if err := s.ShowWindow(); err != nil {
					result("ShowWindow: " + err.Error())
				}
				if !waitFor(true) {
					result("still off screen after ShowWindow")
				}
				if err := s.HideWindow(); err != nil {
					result("HideWindow: " + err.Error())
				}
				if !waitFor(false) {
					result("still on screen after HideWindow")
				}
				result("hidden-ok")
			}()
			return nil
		},
	})
	fmt.Println("RESULT Run returned:", err)
	os.Exit(3)
}

func TestHiddenWindowStartsOffScreenAndShowsOnRequest(t *testing.T) {
	if testing.Short() {
		t.Skip("GUI test skipped (-short)")
	}
	ctx := context.Background()
	limit := time.Now().Add(10 * time.Minute)
	if d, ok := t.Deadline(); ok {
		limit = d.Add(-30 * time.Second)
	}
	ctx, cancel := context.WithDeadline(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	// The child reports a few seconds before it would be cut off, so a hang
	// still says what it was waiting for.
	cmd.Env = append(os.Environ(), hiddenChildEnv+"="+strconv.FormatInt(limit.Add(-5*time.Second).UnixNano(), 10))
	out, err := cmd.CombinedOutput()
	var got string
	for _, line := range strings.Split(string(out), "\n") {
		if r, ok := strings.CutPrefix(line, "RESULT "); ok {
			got = r
		}
	}
	if got != "hidden-ok" {
		t.Fatalf("hidden window: %q (exit %v)\n%s", got, err, out)
	}
}
