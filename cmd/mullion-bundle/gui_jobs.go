package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

func startPlatformBundle(appIndex int, platform string) {
	switch platform {
	case platformIOS:
		startIOSBundle(appIndex)
	case platformAndroid:
		// Passwords via modal; do not start until the user confirms.
		androidPassErr = ""
		showAndroidPassModal = true
	case platformMacOS:
		startMacOSBundle(appIndex)
	case platformLinux:
		startLinuxBundle(appIndex)
	case platformWindows:
		startWindowsBundle(appIndex)
	}
}

// platformJobKeys returns job hub keys that belong in this platform panel.
func platformJobKeys(platform string) []string {
	if platform == platformMacOS {
		return []string{platformMacOS, "macos-notarize"}
	}
	return []string{platform}
}

// platformJobChrome paints progress for jobs owned by this OS panel (if any).
func platformJobChrome(platform string) {
	for _, key := range platformJobKeys(platform) {
		key := key
		prog := jobs.get(key)
		steps, status, result, errMsg, busy := prog.snapshot()
		if !busy && result == "" && errMsg == "" {
			continue
		}
		native.Container(native.Attrs(native.Pad(10), native.Gap(6), native.Expand,
			native.Background(220, 10, 97, 1), native.BorderWidth(1), native.BorderColor(0, 0, 88, 1), native.Corners(6)), func() {
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8), native.Expand), func() {
				title := jobTitle(key)
				if busy {
					native.Label(title+"…", native.FontSize(12), native.FontWeight(native.WeightBold))
				} else if errMsg != "" {
					native.Label(title+" failed", native.FontSize(12), native.FontWeight(native.WeightBold), native.TextColor(10, 70, 40, 1))
				} else {
					native.Label(title+" done", native.FontSize(12), native.FontWeight(native.WeightBold), native.TextColor(140, 50, 30, 1))
				}
				widgets.Filler(1)
				if busy {
					if widgets.ButtonExt("Cancel", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
						prog.RequestCancel()
						prog.appendfOnFrame("— cancel requested —")
					}
				} else {
					if widgets.ButtonExt("Dismiss", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
						prog.clearChrome()
						*jobLogOpen(key) = false
					}
				}
				logOpen := jobLogOpen(key)
				if widgets.ButtonExt("Show log", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
					*logOpen = !*logOpen
				}
				widgets.PopupPanel(logOpen, native.GetLastId(), native.Attrs(native.Pad(10), native.Gap(6),
					native.Background(0, 0, 100, 1), native.BorderWidth(1), native.BorderColor(0, 0, 80, 1),
					native.Corners(6), native.FixSize(520, 320)), func() {
					ring := prog.Ring()
					if ring == nil {
						native.Label("No log yet.", native.FontSize(12), native.TextColor(0, 0, 55, 1))
						return
					}
					native.Container(native.Attrs(native.Viewport, native.Expand, native.Grow(1)), func() {
						attrs := native.DefaultTextStyle()
						attrs.FontSize = 11
						attrs.SetFontFamilies(native.Monospace...)
						attrs.TextColor = native.Vec4{0, 0, 15, 1}
						widgets.LogView(ring, attrs)
					})
				})
			})
			doneN := 0
			activeName := ""
			for i, st := range status {
				if st == stepDone {
					doneN++
				}
				if st == stepActive && i < len(steps) {
					activeName = steps[i]
				}
			}
			total := len(steps)
			if total == 0 {
				total = 1
			}
			frac := float32(doneN) / float32(total)
			if busy && doneN < total {
				frac = (float32(doneN) + 0.35) / float32(total)
			}
			if !busy && result != "" {
				frac = 1
			}
			progressBar(frac)
			if busy && activeName != "" {
				native.Label(activeName, native.FontSize(11), native.TextColor(0, 0, 40, 1))
			} else if errMsg != "" {
				native.Label(errMsg, native.FontSize(11), native.TextColor(10, 60, 30, 1))
			} else if result != "" {
				native.Label(result, native.FontSize(11), native.TextColor(0, 0, 35, 1))
			}
		})
	}
}

func platformDisplayName(platform string) string {
	switch strings.ToLower(platform) {
	case platformIOS:
		return "iOS"
	case platformAndroid:
		return "Android"
	case platformMacOS:
		return "macOS"
	case platformLinux:
		return "Linux"
	case platformWindows:
		return "Windows"
	default:
		return platform
	}
}

func doDeletePlatformBuild(appID, version, platform string) {
	n, paths := releaseLog.deletePlatformBuild(appID, version, platform)
	for _, p := range paths {
		// Best-effort: remove files and .app bundles.
		_ = os.RemoveAll(p)
	}
	// The views ask the path cache whether a build's files exist; drop it so
	// the next frame shows the delete instead of an answer up to pathCacheTTL old.
	invalidatePathCache()
	if err := saveReleaseLog(releaseLog); err != nil {
		actionErr = "save after delete: " + err.Error()
		return
	}
	if n == 0 {
		installMsg = "No recorded build to delete"
	} else {
		installMsg = fmt.Sprintf("Deleted %s build for v%s (%d record(s))",
			platformDisplayName(platform), version, n)
	}
	actionErr = ""
	refreshVersionSnaps()
}

// syncInstallSerial keeps installSerial pointing at a live device when possible.
func syncInstallSerial(devices []ADBDevice) {
	if installSerial != "" {
		for _, d := range devices {
			if d.Serial == installSerial {
				return
			}
		}
	}
	installSerial = ""
	for _, d := range devices {
		if d.State == "device" {
			installSerial = d.Serial
			return
		}
	}
	if len(devices) > 0 {
		installSerial = devices[0].Serial
	}
}

func startInstallAPK(a App, e ReleaseEntry) {
	if installBusy {
		return
	}
	if !fileExists(e.Path) {
		installMsg = "APK file is missing"
		return
	}
	serial := installSerial
	pkgDir := resolvePackagePath(wd, a.Package)
	packageID := androidPackageName(a.platformBundleID(platformAndroid), a.platformAppIDPrefix(platformAndroid), filepath.Base(pkgDir))
	installBusy = true
	installMsg = "Installing…"
	path := e.Path
	go func() {
		var lines []string
		logf := func(format string, args ...any) {
			lines = append(lines, fmt.Sprintf(format, args...))
		}
		err := installAndroidAPK(path, packageID, serial, logf)
		// Apply result on frame lock path via simple assignment + RequestNextFrame
		// (installBusy is only set from UI + this goroutine).
		native.WithFrameLock(func() {
			installBusy = false
			if err != nil {
				installMsg = "Install failed: " + err.Error()
				if len(lines) > 0 {
					installMsg += "\n" + strings.Join(lines, "\n")
				}
			} else {
				installMsg = "Installed and launched on " + serial
			}
		})
		native.RequestNextFrame()
	}()
}

// progressBar paints a capsule track with a fill overlay (like custom-sliders):
// one rounded track + clipped fill, no rounded seam between green and gray.
func progressBar(frac float32) {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	const (
		barH float32 = 10
		barW float32 = 420
	)
	r := barH / 2
	// Outer capsule = full track. Clip so the fill is squared at the seam
	// but still rounded on the left by the parent.
	native.Container(native.Attrs(native.FixSize(barW, barH), native.Corners(r), native.Clip, native.Background(0, 0, 88, 1)), func() {
		if frac <= 0 {
			return
		}
		fillW := barW * frac
		if fillW < barH && frac > 0 {
			fillW = barH // keep a visible nub early on
		}
		if fillW > barW {
			fillW = barW
		}
		native.Element(native.Attrs(
			native.Float(0, 0),
			native.FixSize(fillW, barH),
			native.Background(140, 55, 45, 1),
			native.ClickThrough,
		))
	})
}
