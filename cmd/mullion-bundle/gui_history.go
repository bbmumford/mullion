package main

import (
	"time"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

func openHistoryScreen(i int) {
	historyIndex = i
	actionErr = ""
	releaseLog = loadReleaseLog()
	screen = screenHistory
}

// viewHistory is a secondary archive of marketing versions.
func viewHistory() {
	if historyIndex < 0 || historyIndex >= len(store.Apps) {
		screen = screenMain
		return
	}
	a := store.Apps[historyIndex]
	versions := releaseLog.versionList(a.ID)

	native.Container(native.Attrs(native.Pad2(12, 16), native.Gap(10), native.Grow(1), native.Expand), func() {
		header(a.displayName(), "History")

		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8), native.Wrap), func() {
			if widgets.ButtonExt("← App", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				openAppScreen(historyIndex)
			}
		})
		if actionErr != "" {
			native.Label(actionErr, native.FontSize(12), native.TextColor(10, 70, 40, 1))
		}

		if len(versions) == 0 {
			native.Container(native.Attrs(native.Pad(24), native.Center, native.Expand), func() {
				native.Label("No version history yet.", native.FontSize(13), native.TextColor(0, 0, 50, 1))
			})
			return
		}

		native.Container(native.Attrs(native.Viewport), func() {
			native.ScrollOnInput()
			native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
				for _, vr := range versions {
					vr := vr
					historyVersionRow(a, vr)
				}
			})
			widgets.ScrollBars()
		})
	})
}

func historyVersionRow(a App, vr VersionRelease) {
	when := vr.At
	if t, err := time.Parse(time.RFC3339, vr.At); err == nil {
		when = t.Local().Format("2006-01-02 15:04")
	}
	released := releaseLog.isVersionReleased(a.ID, vr.Version)
	open := openVersionFor(a.ID) == vr.Version
	status := ""
	if released {
		status = "Released"
	} else if open {
		status = "Open"
	}

	native.Container(native.Attrs(native.Expand, native.Pad(14), native.Gap(6),
		native.Background(0, 0, 100, 1), native.BorderWidth(1), native.BorderColor(0, 0, 82, 1), native.Corners(8)), func() {
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
			native.Label("v"+vr.Version, native.FontSize(16), native.FontWeight(native.WeightBold))
			if status != "" {
				col := native.TextColor(0, 0, 45, 1)
				if open {
					col = native.TextColor(220, 55, 40, 1)
				} else if released {
					col = native.TextColor(140, 50, 35, 1)
				}
				native.Label(status, native.FontSize(11), col)
			}
			widgets.Filler(1)
			if when != "" {
				native.Label(when, native.FontSize(11), native.TextColor(0, 0, 55, 1))
			}
		})
		// Placeholder: per-platform artifact reveal when present.
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(12), native.Wrap), func() {
			for _, plat := range []string{platformIOS, platformAndroid, platformMacOS, platformLinux, platformWindows} {
				e, ok := vr.Platforms[plat]
				if !ok {
					continue
				}
				label := platformDisplayName(plat) + " build " + orDash(e.Build)
				if widgets.CtrlButton(widgets.NoIcon, label, e.Path != "") {
					_ = revealInFileManager(e.Path)
				}
			}
		})
	})
}
