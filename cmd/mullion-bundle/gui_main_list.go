package main

import (
	"github.com/bbmumford/mullion/internal/brand"
	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

func viewMain() {
	header(brand.Title+" Bundle", "Release packaging for "+brand.Name+" apps")
	native.Label(wd, native.FontSize(11), native.TextColor(0, 0, 55, 1))

	if len(store.Apps) == 0 {
		native.Container(native.Attrs(native.Pad(40), native.Gap(16), native.Center, native.Expand), func() {
			native.Label("No applications configured yet.", native.FontSize(14), native.TextColor(0, 0, 40, 1))
			if widgets.ButtonExt("Add application", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
				startAddApp()
			}
		})
		return
	}

	native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10)), func() {
		widgets.Filler(1)
		if widgets.ButtonExt("Add application", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
			startAddApp()
		}
	})

	native.Container(native.Attrs(native.Gap(12), native.Expand), func() {
		for i := range store.Apps {
			i := i
			a := store.Apps[i]
			appListCard(i, a)
		}
	})
}

// appListCard is one full-width application row on the main screen.
// The whole row opens the app page.
func appListCard(i int, a App) {
	var snap mainAppSnap
	if i < len(mainSnaps) {
		snap = mainSnaps[i]
	}

	native.Container(native.Attrs(native.Expand, native.Pad(16), native.Gap(12),
		native.Background(0, 0, 100, 1),
		native.BorderWidth(1), native.BorderColor(0, 0, 82, 1),
		native.Corners(10)), func() {
		st := widgets.ProcessButtonEvents(false)
		if st.Hovered {
			native.ModAttrs(native.Background(0, 0, 97, 1))
		}
		if st.Clicked {
			openAppScreen(i)
		}

		native.Container(native.Attrs(native.Row, native.CrossAlign(native.AlignStart), native.Gap(16), native.Expand), func() {
			native.Container(native.Attrs(native.FixSize(72, 72), native.Clip, native.Corners(16),
				native.Background(0, 0, 92, 1), native.BorderWidth(1), native.BorderColor(0, 0, 80, 1), native.Center), func() {
				if snap.IconOK && snap.IconPath != "" {
					native.Image(snap.IconPath, native.Vec2{72, 72})
					return
				}
				native.Label("—", native.FontSize(18), native.TextColor(0, 0, 60, 1))
			})

			native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
				native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10), native.Expand), func() {
					native.Container(native.Attrs(native.Gap(2)), func() {
						native.Label(a.displayName(), native.FontSize(17), native.FontWeight(native.WeightBold))
						pkg := a.Package
						if pkg == "" {
							pkg = "(no package)"
						}
						native.Label(pkg, native.FontSize(12), native.TextColor(0, 0, 45, 1))
					})
					widgets.Filler(1)
					if snap.Invalid {
						native.Label("Invalid configuration", native.FontSize(11), native.TextColor(10, 70, 40, 1))
					}
					openVer := openVersionFor(a.ID)
					if openVer != "" {
						native.Label("v"+openVer+" open", native.FontSize(12), native.TextColor(220, 55, 40, 1))
					} else if lv := releaseLog.latestVersion(a.ID); lv != "" {
						native.Label("v"+lv, native.FontSize(12), native.TextColor(0, 0, 45, 1))
					}
				})

				native.Container(native.Attrs(native.Row, native.CrossAlign(native.AlignStart), native.Gap(20), native.Wrap), func() {
					mainPlatformChip(a, platformIOS, widgets.TypVendorApple, "iOS", a.IOS != nil)
					mainPlatformChip(a, platformAndroid, widgets.TypVendorAndroid, "Android", a.Android != nil)
					mainPlatformChip(a, platformMacOS, widgets.TypDeviceDesktop, "macOS", a.MacOS != nil)
					mainPlatformChip(a, platformLinux, widgets.TypDeviceLaptop, "Linux", a.Linux != nil)
					mainPlatformChip(a, platformWindows, widgets.TypVendorMicrosoft, "Windows", a.Windows != nil)
				})
			})
		})
	})
}

// mainPlatformChip shows enabled platforms with last release, or muted "not configured".
func mainPlatformChip(a App, platform string, icon widgets.IconGlyph, name string, enabled bool) {
	if enabled {
		ver, build := releaseLog.lastForPlatform(a.ID, platform)
		platformReleaseChip(icon, name, ver, build)
		return
	}
	native.Container(native.Attrs(native.Gap(4), native.MinWidth(88)), func() {
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(6)), func() {
			widgets.Icon(icon, native.FontSize(16), native.TextColor(0, 0, 60, 1))
			native.Label(name, native.FontSize(13), native.FontWeight(native.WeightBold), native.TextColor(0, 0, 55, 1))
		})
		native.Label("not configured", native.FontSize(11), native.TextColor(0, 0, 60, 1))
	})
}

// openVersionFor returns the mutable (open) marketing version, if any.
func openVersionFor(appID string) string {
	if ov := releaseLog.openVersion(appID); ov != "" && releaseLog.versionIsMutable(appID, ov) {
		return ov
	}
	latest := releaseLog.latestVersion(appID)
	if latest == "" {
		return ""
	}
	if releaseLog.versionIsMutable(appID, latest) {
		return latest
	}
	return ""
}

func openAppScreen(i int) {
	if i < 0 || i >= len(store.Apps) {
		return
	}
	historyIndex = i
	installMsg = ""
	installBusy = false
	actionErr = ""
	showNewVersion = false
	showAndroidPassModal = false
	androidPassErr = ""
	confirmDeletePlat = ""
	confirmDeleteVer = ""
	releaseLog = loadReleaseLog()
	a := store.Apps[i]
	detailVersion = openVersionFor(a.ID)
	if detailVersion == "" {
		// Suggest next version when nothing is open (first release or all frozen).
		newVersionDraft = defaultReleaseVersion(releaseLog.lastVersion(a.ID))
	} else {
		newVersionDraft = bumpPatchVersion(detailVersion)
	}
	if a.Android != nil && !adbDevCache.ready && !adbDevCache.scanning {
		rescanADBDevices()
	}
	refreshVersionSnaps()
	screen = screenApp
}

func platformReleaseChip(icon widgets.IconGlyph, name, version, build string) {
	native.Container(native.Attrs(native.Gap(4), native.MinWidth(88)), func() {
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(6)), func() {
			widgets.Icon(icon, native.FontSize(16), native.TextColor(0, 0, 35, 1))
			native.Label(name, native.FontSize(13), native.FontWeight(native.WeightBold))
		})
		if version != "" {
			native.Label("v"+version, native.FontSize(12), native.TextColor(0, 0, 30, 1))
		} else {
			native.Label("no release", native.FontSize(12), native.TextColor(0, 0, 55, 1))
		}
		if build != "" {
			native.Label("build "+build, native.FontSize(11), native.TextColor(0, 0, 50, 1))
		} else {
			native.Label("—", native.FontSize(11), native.TextColor(0, 0, 60, 1))
		}
	})
}

func startAddApp() {
	editIsNew = true
	editIndex = -1
	editPlatform = ""
	editApp = App{
		ID:          newAppID(),
		AppIDPrefix: "systems.judi",
	}
	saveErr = ""
	actionErr = ""
	refreshEditSnap()
	screen = screenBasic
}

func startBasicEdit(i int) {
	editIsNew = false
	editIndex = i
	editPlatform = ""
	editApp = copyAppDraft(store.Apps[i])
	saveErr = ""
	actionErr = ""
	refreshEditSnap()
	screen = screenBasic
}

func startPlatformEdit(appIndex int, platform string) {
	if appIndex < 0 || appIndex >= len(store.Apps) {
		return
	}
	editIsNew = false
	editIndex = appIndex
	editPlatform = platform
	editApp = copyAppDraft(store.Apps[appIndex])
	// Ensure platform block exists so the form can edit it.
	switch platform {
	case platformIOS:
		if editApp.IOS == nil {
			editApp.IOS = defaultIOSConfig()
		}
	case platformAndroid:
		if editApp.Android == nil {
			editApp.Android = defaultAndroidConfig()
		}
	case platformMacOS:
		if editApp.MacOS == nil {
			editApp.MacOS = defaultMacOSConfig()
		}
	case platformLinux:
		if editApp.Linux == nil {
			editApp.Linux = defaultLinuxConfig()
		}
	case platformWindows:
		if editApp.Windows == nil {
			editApp.Windows = defaultWindowsConfig()
		}
	}
	saveErr = ""
	actionErr = ""
	refreshEditSnap()
	screen = screenPlatform
}

func copyAppDraft(a App) App {
	out := a
	if a.IOS != nil {
		ios := *a.IOS
		out.IOS = &ios
	}
	if a.Android != nil {
		and := *a.Android
		out.Android = &and
	}
	if a.MacOS != nil {
		m := *a.MacOS
		out.MacOS = &m
	}
	if a.Linux != nil {
		l := *a.Linux
		out.Linux = &l
	}
	if a.Windows != nil {
		w := *a.Windows
		out.Windows = &w
	}
	return out
}

// --- Basic config (shared identity) ---
