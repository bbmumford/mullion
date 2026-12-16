//go:build darwin || linux

package web

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var resSlowReport atomic.Value // string

// slowReportDelay is how long the report below takes to arrive after the page
// asks for it. It is longer than the fixed limits GUI scenarios could carry, so
// a scenario still bounding its wait by one gives up before the report and
// says so.
const slowReportDelay = 16 * time.Second

// slowReportScenario loads a page whose report reaches the scenario only
// slowReportDelay after the page sends it, the way a report on a loaded
// machine arrives late, and waits for it the way every scenario here waits:
// until untilTestDeadline. The delay is held on the Go side, not by a timer in
// the page: WebKit may hold a page's timers back while its window is not on
// screen, which would make this a test of the page's timer instead of the
// scenario's wait.
func slowReportScenario() string {
	var w WebView
	var reported atomic.Bool
	page := `<html><body><script>new Image().src = "report"</script></body></html>`
	handler := func(r *SchemeRequest) *SchemeResponse {
		if !strings.HasSuffix(r.URL, "/report") {
			return &SchemeResponse{Body: []byte(page), MIMEType: "text/html"}
		}
		time.AfterFunc(slowReportDelay, func() {
			w.Dispatch(func() {
				reported.Store(true)
				w.Terminate()
			})
		})
		return &SchemeResponse{}
	}
	w, err := NewWithOptions(Options{SchemeHandlers: map[string]SchemeHandler{"slow": handler}})
	if err != nil {
		return "new error: " + err.Error()
	}
	defer w.Destroy()
	w.SetSize(400, 300, HintNone)
	start := time.Now()
	defer time.AfterFunc(untilTestDeadline(), w.Terminate).Stop()
	w.Navigate("slow://test/")
	w.Run()
	if !reported.Load() {
		return fmt.Sprintf("no report after %v", time.Since(start).Round(time.Second))
	}
	return "reported"
}

func TestScenarioOutlastsASlowPage(t *testing.T) {
	got, _ := resSlowReport.Load().(string)
	requireGUI(t, got)
	if got != "reported" {
		t.Fatalf("a page reporting after %v: got %q, want %q", slowReportDelay, got, "reported")
	}
}
