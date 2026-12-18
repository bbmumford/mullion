package shell

import (
	"errors"
	"fmt"
	"image/color"
	"testing"

	"github.com/bbmumford/mullion/internal/tray"
)

func TestTitleIsInstalledByShowAndReplacedBySetTitle(t *testing.T) {
	r := withRecorder(t)
	tr := &Tray{Title: "42%"}
	if err := tr.SetTitle("41%"); err != nil {
		t.Fatalf("SetTitle before Show: %v", err)
	}
	if r.titles != 0 {
		t.Fatalf("SetTitle before Show reached the platform %d times; it has no tray to put it on yet", r.titles)
	}
	if err := tr.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	if r.title != "41%" {
		t.Fatalf("after Show the platform title is %q, want %q", r.title, "41%")
	}
	if err := tr.SetTitle("43%"); err != nil {
		t.Fatalf("SetTitle: %v", err)
	}
	if r.title != "43%" || tr.Title != "43%" {
		t.Fatalf("after SetTitle the platform title is %q and Title %q, want both %q", r.title, tr.Title, "43%")
	}
	if err := tr.SetTitle(""); err != nil || r.title != "" {
		t.Fatalf("SetTitle(\"\"): err %v, platform title %q, want it cleared", err, r.title)
	}
}

func TestNoTitleIsSentWhenNoneWasGiven(t *testing.T) {
	r := withRecorder(t)
	if err := (&Tray{Tooltip: "t"}).Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	if r.titles != 0 {
		t.Fatalf("Show sent a title %d times for a tray with none", r.titles)
	}
}

func TestAPlatformWithNoTitleStillShowsTheTrayAndSetTitleSaysWhy(t *testing.T) {
	r := withRecorder(t)
	r.titleErr = fmt.Errorf("no room: %w", errors.ErrUnsupported)
	tr := &Tray{Title: "3", Tooltip: "t"}
	if err := tr.Show(); err != nil {
		t.Fatalf("Show failed on a platform without titles: %v", err)
	}
	if r.tooltip != "t" {
		t.Fatalf("the rest of the tray was not installed: tooltip %q", r.tooltip)
	}
	err := tr.SetTitle("4")
	if !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("SetTitle on a platform without titles: %v, want an error wrapping ErrUnsupported", err)
	}
}

func TestAnotherTitleFailureStopsShow(t *testing.T) {
	r := withRecorder(t)
	r.titleErr = errors.New("status item gone")
	if err := (&Tray{Title: "3"}).Show(); err == nil {
		t.Fatal("Show succeeded although setting the title failed for a reason other than the platform's")
	}
}

func TestTrayMenuCarriesIconSizeAndTextStyle(t *testing.T) {
	m := Menu{
		{Label: "plain", Do: func() {}},
		{Label: "styled", Do: func() {}, IconSize: 32, Text: TextStyle{Color: color.RGBA{200, 0, 0, 255}, Bold: true}},
		{Label: "sub", Submenu: Menu{{Label: "x"}}, Text: TextStyle{Italic: true}},
		{Label: "check", Checkbox: true, Text: TextStyle{Bold: true}},
	}
	items := m.trayMenu().Items
	if len(items) != 4 {
		t.Fatalf("got %d items, want 4", len(items))
	}
	if items[0].IconSize != 0 || items[0].Style != (tray.TextStyle{}) {
		t.Errorf("plain item: size %d style %+v, want neither", items[0].IconSize, items[0].Style)
	}
	want := tray.TextStyle{Color: color.NRGBA{200, 0, 0, 255}, HasColor: true, Bold: true}
	if items[1].IconSize != 32 || items[1].Style != want {
		t.Errorf("styled item: size %d style %+v, want 32 and %+v", items[1].IconSize, items[1].Style, want)
	}
	if !items[2].Style.Italic || !items[3].Style.Bold || items[3].Style.HasColor {
		t.Errorf("submenu and checkbox styles: %+v, %+v", items[2].Style, items[3].Style)
	}
}
