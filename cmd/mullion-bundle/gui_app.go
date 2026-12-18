package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// viewApp is the primary hub: open version + platform rows.
func viewApp() {
	if historyIndex < 0 || historyIndex >= len(store.Apps) {
		screen = screenMain
		return
	}
	a := store.Apps[historyIndex]
	ver := strings.TrimSpace(detailVersion)
	// Keep open version in sync if log reloaded.
	if ver == "" {
		ver = openVersionFor(a.ID)
		detailVersion = ver
	}

	native.Container(native.Attrs(native.Pad2(12, 16), native.Gap(10), native.Grow(1), native.Expand), func() {
		header(a.displayName(), a.Package)

		// Confirm re-bundle (delete existing then build / password prompt).
		if confirmDeletePlat != "" && confirmDeleteVer == ver && ver != "" {
			native.Modal(420, func() {
				confirmDeletePlat = ""
				confirmDeleteVer = ""
			}, func() {
				native.Label("Re-bundle "+platformDisplayName(confirmDeletePlat)+"?",
					native.FontSize(16), native.FontWeight(native.WeightBold))
				native.Label(fmt.Sprintf("Removes the existing v%s build for this platform, then starts a new bundle.", ver),
					native.FontSize(13), native.TextColor(0, 0, 35, 1))
				native.Container(native.Attrs(native.Row, native.Gap(10), native.CrossMid), func() {
					if widgets.ButtonExt("Cancel", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
						confirmDeletePlat = ""
						confirmDeleteVer = ""
					}
					if widgets.ButtonExt("Re-bundle", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
						plat := confirmDeletePlat
						doDeletePlatformBuild(a.ID, ver, plat)
						confirmDeletePlat = ""
						confirmDeleteVer = ""
						startPlatformBundle(historyIndex, plat)
					}
				})
			})
		}

		// Android keystore passwords (only when bundling).
		if showAndroidPassModal {
			native.Modal(420, func() {
				showAndroidPassModal = false
				androidPassErr = ""
			}, func() {
				native.Label("Android keystore", native.FontSize(16), native.FontWeight(native.WeightBold))
				native.Label("Passwords are not saved — enter them to sign this bundle.",
					native.FontSize(13), native.TextColor(0, 0, 35, 1))
				native.Container(native.Attrs(native.Gap(3), native.Expand), func() {
					fieldLabel("Keystore password")
					widgets.PasswordInput(&androidStorePass)
				})
				native.Container(native.Attrs(native.Gap(3), native.Expand), func() {
					fieldLabel("Key password (optional)")
					widgets.PasswordInput(&androidKeyPass)
				})
				if androidPassErr != "" {
					native.Label(androidPassErr, native.FontSize(12), native.TextColor(10, 70, 40, 1))
				}
				native.Container(native.Attrs(native.Row, native.Gap(10), native.CrossMid), func() {
					if widgets.ButtonExt("Cancel", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
						showAndroidPassModal = false
						androidPassErr = ""
					}
					can := strings.TrimSpace(androidStorePass) != "" && !jobs.isBusy(platformAndroid)
					if widgets.ButtonExt("Bundle", widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: !can}, widgets.DefaultButtonLook()) {
						androidPassErr = ""
						startAndroidBundle(historyIndex)
						if actionErr != "" {
							// Keep modal open on validation failure.
							androidPassErr = actionErr
							actionErr = ""
						} else {
							showAndroidPassModal = false
						}
					}
				})
			})
		}

		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8), native.Wrap), func() {
			if widgets.ButtonExt("← Apps", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				if jobs.anyBusy() {
					actionErr = "Cancel running jobs before leaving"
				} else {
					actionErr = ""
					refreshMainSnaps()
					screen = screenMain
				}
			}
			if widgets.ButtonExt("Basic config", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				startBasicEdit(historyIndex)
			}
			if widgets.ButtonExt("History", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				openHistoryScreen(historyIndex)
			}
			widgets.Filler(1)
			if a.Android != nil {
				devices, devsReady, devsErr := ensureADBDevices()
				devLabel := "No Android device"
				if !devsReady {
					devLabel = "Scanning adb…"
				} else if devsErr != nil {
					devLabel = "adb error"
				} else if len(devices) == 0 {
					installSerial = ""
				} else {
					syncInstallSerial(devices)
					devLabel = "Select device…"
					for _, d := range devices {
						if d.Serial == installSerial {
							devLabel = d.Display()
							break
						}
					}
				}
				widgets.MenuButton(widgets.MenuIcon, devLabel, func() {
					if len(devices) == 0 {
						widgets.MenuItem(widgets.NoIcon, "(none — Refresh after plugging in)")
						return
					}
					for _, d := range devices {
						d := d
						if widgets.MenuItem(widgets.NoIcon, d.Display()) {
							installSerial = d.Serial
						}
					}
				})
				if widgets.CtrlButton(widgets.SymRefresh, "", true) {
					rescanADBDevices()
				}
			}
		})

		// Current version strip
		native.Container(native.Attrs(native.Pad(14), native.Gap(8), native.Expand,
			native.Background(0, 0, 100, 1), native.BorderWidth(1), native.BorderColor(0, 0, 82, 1), native.Corners(8)), func() {
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10), native.Expand), func() {
				if ver != "" {
					native.Label("Current version", native.FontSize(12), native.TextColor(0, 0, 45, 1))
					native.Label("v"+ver, native.FontSize(18), native.FontWeight(native.WeightBold))
					native.Label("Open", native.FontSize(11), native.TextColor(220, 55, 40, 1))
				} else {
					native.Label("No open version", native.FontSize(16), native.FontWeight(native.WeightBold))
					native.Label("Create a version to start bundling", native.FontSize(12), native.TextColor(0, 0, 45, 1))
				}
				widgets.Filler(1)
				if !showNewVersion {
					if widgets.ButtonExt("New version", widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: jobs.anyBusy()}, widgets.DefaultButtonLook()) {
						showNewVersion = true
						if ver != "" {
							newVersionDraft = bumpPatchVersion(ver)
						} else {
							newVersionDraft = defaultReleaseVersion(releaseLog.lastVersion(a.ID))
						}
					}
				}
			})
			if showNewVersion {
				native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10), native.Expand), func() {
					native.Container(native.Attrs(native.Gap(3), native.Expand), func() {
						fieldLabel("Version")
						widgets.TextInput(&newVersionDraft)
					})
					if widgets.ButtonExt("Create", widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: jobs.anyBusy()}, widgets.DefaultButtonLook()) {
						createNewVersion(a)
					}
					if widgets.ButtonExt("Cancel", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
						showNewVersion = false
						actionErr = ""
					}
				})
				if ver != "" {
					native.Label("Creating a new version freezes v"+ver+" (no further builds).",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				}
			}
		})

		if actionErr != "" {
			native.Label(actionErr, native.FontSize(12), native.TextColor(10, 70, 40, 1))
		}
		if installMsg != "" {
			native.Label(installMsg, native.FontSize(12), native.TextColor(0, 0, 35, 1))
		}

		native.Label("Platforms", native.FontSize(14), native.FontWeight(native.WeightBold))
		native.Container(native.Attrs(native.Viewport), func() {
			native.ScrollOnInput()
			native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
				appPlatformRow(a, platformIOS, ver)
				appPlatformRow(a, platformAndroid, ver)
				appPlatformRow(a, platformMacOS, ver)
				appPlatformRow(a, platformLinux, ver)
				appPlatformRow(a, platformWindows, ver)
			})
			widgets.ScrollBars()
		})
	})
}

func createNewVersion(a App) {
	v := strings.TrimSpace(newVersionDraft)
	if v == "" {
		actionErr = "version is required"
		return
	}
	if err := versionFormatOK(v); err != nil {
		actionErr = err.Error()
		return
	}
	// Freeze current open version if any.
	if cur := openVersionFor(a.ID); cur != "" && cur != v {
		releaseLog.markVersionReleased(a.ID, cur)
	}
	releaseLog.setOpenVersion(a.ID, v)
	if err := saveReleaseLog(releaseLog); err != nil {
		actionErr = "save: " + err.Error()
		return
	}
	detailVersion = v
	showNewVersion = false
	actionErr = ""
	installMsg = "v" + v + " is now open"
	newVersionDraft = bumpPatchVersion(v)
	refreshVersionSnaps()
}

// appPlatformRow is one platform on the app page (enabled or Enable CTA).
func appPlatformRow(a App, platform, version string) {
	var icon widgets.IconGlyph
	var name string
	var enabled bool
	switch platform {
	case platformIOS:
		icon, name, enabled = widgets.TypVendorApple, "iOS", a.IOS != nil
	case platformAndroid:
		icon, name, enabled = widgets.TypVendorAndroid, "Android", a.Android != nil
	case platformMacOS:
		icon, name, enabled = widgets.TypDeviceDesktop, "macOS", a.MacOS != nil
	case platformLinux:
		icon, name, enabled = widgets.TypDeviceLaptop, "Linux", a.Linux != nil
	case platformWindows:
		icon, name, enabled = widgets.TypVendorMicrosoft, "Windows", a.Windows != nil
	default:
		return
	}

	native.Container(native.Attrs(native.Pad(14), native.Gap(6), native.Expand,
		native.Background(0, 0, 100, 1), native.BorderWidth(1), native.BorderColor(0, 0, 82, 1), native.Corners(8)), func() {
		if !enabled {
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10), native.Expand), func() {
				widgets.Icon(icon, native.FontSize(18))
				native.Label(name, native.FontSize(16), native.FontWeight(native.WeightBold))
				native.Label("not configured", native.FontSize(12), native.TextColor(0, 0, 50, 1))
				widgets.Filler(1)
				if widgets.ButtonExt("Enable", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
					startPlatformEdit(historyIndex, platform)
				}
			})
			return
		}

		// Enabled: metadata + control buttons
		snap, ok := versionSnaps[platform]
		if !ok && version != "" {
			refreshVersionSnaps()
			snap = versionSnaps[platform]
		}
		lastVer, lastBuild := releaseLog.lastForPlatform(a.ID, platform)
		when := ""
		if snap.Has {
			if t, err := time.Parse(time.RFC3339, snap.Entry.At); err == nil {
				when = t.Local().Format("2006-01-02 15:04")
			} else {
				when = snap.Entry.At
			}
		}

		mutable := version != "" && releaseLog.versionIsMutable(a.ID, version)
		thisBusy := jobs.isBusy(platform) || (platform == platformMacOS && jobs.isBusy("macos-notarize"))
		has := snap.Has
		exists := snap.Exists

		// Left: metadata. Filler pushes the action column to the right edge.
		// (Expand is cross-axis only — need Filler/Grow on the main axis.)
		native.Container(native.Attrs(native.Row, native.CrossAlign(native.AlignStart), native.Gap(16), native.Expand), func() {
			native.Container(native.Attrs(native.Gap(3)), func() {
				native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
					widgets.Icon(icon, native.FontSize(18))
					native.Label(name, native.FontSize(16), native.FontWeight(native.WeightBold))
					if version == "" {
						native.Label("no open version", native.FontSize(11), native.TextColor(0, 0, 55, 1))
					} else if snap.Has && snap.Exists {
						native.Label("Built", native.FontSize(11), native.TextColor(140, 50, 35, 1))
						if snap.Entry.Notarized {
							native.Label("Notarized", native.FontSize(11), native.TextColor(140, 50, 35, 1))
						}
					} else if snap.Has && !snap.Exists {
						native.Label("file missing", native.FontSize(11), native.TextColor(10, 60, 40, 1))
					} else {
						native.Label("Not built", native.FontSize(11), native.TextColor(0, 0, 55, 1))
					}
				})
				if version != "" && snap.Has {
					native.Label(fmt.Sprintf("v%s · build %s", version, orDash(snap.Entry.Build)),
						native.FontSize(12), native.TextColor(0, 0, 40, 1))
					if when != "" {
						native.Label(when, native.FontSize(11), native.TextColor(0, 0, 55, 1))
					}
				} else {
					native.Label(fmt.Sprintf("Last: v%s · build %s", orDash(lastVer), orDash(lastBuild)),
						native.FontSize(12), native.TextColor(0, 0, 45, 1))
				}
				native.Label(a.platformBundleID(platform), native.FontSize(11), native.TextColor(0, 0, 50, 1))
			})

			widgets.Filler(1)

			// Action column (right edge): top = ctrl row, then Bundle below
			native.Container(native.Attrs(native.Gap(10), native.CrossAlign(native.AlignEnd)), func() {
				native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(6)), func() {
					// Open the platform output folder (all archs / formats live there).
					folder := ""
					if has {
						folder = artifactFolderFor(snap.Entry)
					}
					if widgets.CtrlButton(widgets.SymFolder, "Folder", folder != "" && !thisBusy) {
						if err := revealInFileManager(folder); err != nil {
							installMsg = "reveal: " + err.Error()
						}
					}
					if widgets.CtrlButton(widgets.SymEdit, "Edit", !thisBusy) {
						startPlatformEdit(historyIndex, platform)
					}
					if platform == platformMacOS && has && exists && mutable {
						zipPath, _ := macOSArtifacts(snap.Entry)
						profile := ""
						if a.MacOS != nil {
							profile = strings.TrimSpace(a.MacOS.NotaryProfile)
						}
						canNotary := zipPath != "" && snap.PathOK[zipPath] && profile != "" &&
							!snap.Entry.Notarized && !thisBusy
						if widgets.CtrlButton(widgets.TypCloudStorage, "Notarize", canNotary) {
							startMacOSNotarize(historyIndex, snap.Entry)
						}
					}
					if platform == platformAndroid && has && exists {
						if widgets.CtrlButton(widgets.SymPlay, "Install", !installBusy && installSerial != "" && !thisBusy) {
							startInstallAPK(a, snap.Entry)
						}
					}
				})

				const bundleTextSize float32 = 15
				if version == "" {
					// need an open version first
				} else if !mutable {
					native.Label("frozen", native.FontSize(11), native.TextColor(0, 0, 50, 1))
				} else if has {
					if widgets.ButtonExt("Re-bundle", widgets.ButtonAttrs{
						TextSize: bundleTextSize,
						Disabled: thisBusy,
					}, widgets.DefaultButtonLook()) {
						confirmDeletePlat = platform
						confirmDeleteVer = version
					}
				} else {
					can := len(snap.Issues) == 0 && versionFormatOK(version) == nil && !thisBusy
					if widgets.ButtonExt("Bundle", widgets.ButtonAttrs{
						Accent:   widgets.AccentMeadow,
						TextSize: bundleTextSize,
						Disabled: !can || thisBusy,
					}, widgets.DefaultButtonLook()) {
						startPlatformBundle(historyIndex, platform)
					}
				}
			})
		})

		// Job progress lives inside this platform panel.
		platformJobChrome(platform)

		// All artifacts for this platform build (primary + extras).
		if has {
			paths := releaseEntryPaths(snap.Entry)
			if len(paths) > 0 {
				native.Container(native.Attrs(native.Gap(4), native.Expand), func() {
					native.Label("Artifacts", native.FontSize(11), native.FontWeight(native.WeightBold), native.TextColor(0, 0, 45, 1))
					for _, p := range paths {
						p := p
						ok := snap.PathOK == nil || snap.PathOK[p]
						native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8), native.Expand), func() {
							name := filepath.Base(p)
							col := native.TextColor(0, 0, 35, 1)
							if !ok {
								col = native.TextColor(10, 55, 35, 1)
								name = name + " (missing)"
							}
							native.Label(name, native.FontSize(12), col)
							widgets.Filler(1)
							if widgets.CtrlButton(widgets.SymFolder, "Reveal", ok && !thisBusy) {
								if err := revealInFileManager(p); err != nil {
									installMsg = "reveal: " + err.Error()
								}
							}
						})
					}
				})
			}
		}

		if !snap.Has && version != "" && releaseLog.versionIsMutable(a.ID, version) {
			for _, is := range snap.Issues {
				native.Label("• "+is.Message, native.FontSize(11), native.TextColor(10, 55, 30, 1))
			}
		}
	})
}
