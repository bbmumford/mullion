package main

import (
	"fmt"
	"github.com/bbmumford/mullion/internal/brand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/bbmumford/mullion/native/app"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

const (
	screenMain     = 0
	screenApp      = 1 // app hub: open version + platforms
	screenBasic    = 2 // shared package / identity config
	screenPlatform = 3 // one platform's packaging + identity overrides
	screenHistory  = 4 // secondary version archive
	// Legacy aliases (old navigation paths still resolve here).
	screenEdit     = screenBasic
	screenRelease  = screenApp
	screenProgress = 99
)

var (
	wd         string
	store      Store
	releaseLog ReleaseLog

	screen    int
	editApp   App // draft while editing
	editIsNew bool
	editIndex int // index in store.Apps when editing existing

	// Current app context (app / platform / history screens).
	historyIndex    int    // selected app index
	detailVersion   string // open marketing version on the app page
	newVersionDraft string // draft for "New version"
	editPlatform    string // platform id when on screenPlatform

	// Delete / re-bundle confirmation (Modal).
	confirmDeletePlat string // platform id when dialog open; empty = closed
	confirmDeleteVer  string // marketing version for that delete
	// Session-only Android signing secrets (never persisted).
	androidStorePass     string
	androidKeyPass       string // empty → use store password
	showAndroidPassModal bool   // Bundle/Re-bundle password prompt
	androidPassErr       string

	installSerial string // preferred adb serial for install
	installBusy   bool
	installMsg    string

	jobs       *JobHub
	showLogPtr map[string]*bool // platform → log popup open (addressable for PopupPanel)

	teams               []Team
	teamsReady          bool
	identities          []string // codesigning (app)
	installerIdentities []string // productbuild / pkg
	// Cached Mac App Store profiles (decoded once; menu must not re-scan).
	macProvisionProfiles []ProvisioningProfile
	identsReady          bool
	saveErr              string
	actionErr            string
	showNewVersion       bool // new-version draft panel on app page

	// provisionLabelCache avoids decoding a selected profile every frame.
	provisionLabelPath  string
	provisionLabelCache string

	// Screen snapshots: filled on navigation / explicit refresh, painted every frame.
	mainSnaps    []mainAppSnap
	editSnap     editScreenSnap
	versionSnaps map[string]platformSnap // platform → artifact snapshot
)

// mainAppSnap is disk/validation state for one main-list row (filled when entering main).
type mainAppSnap struct {
	IconPath string
	IconOK   bool
	Invalid  bool
}

// editScreenSnap is disk/validation state for the edit form.
type editScreenSnap struct {
	PkgKey  string // Package + IconPath — recompute when draft paths change
	IconAbs string
	IconOK  bool
	Issues  []ValidationIssue
}

// platformSnap is artifact state for one platform on the version page.
type platformSnap struct {
	Has       bool
	Exists    bool // primary path present
	Entry     ReleaseEntry
	PathOK    map[string]bool // path → exists
	Issues    []ValidationIssue
	LastVer   string
	LastBuild string
	NextBuild string
	Mutable   bool
}

func wakeUI() { native.RequestNextFrame() }

func initGUIState() {
	wd, _ = os.Getwd()
	if abs, err := filepath.Abs(wd); err == nil {
		wd = abs
	}
	store = loadStore()
	releaseLog = loadReleaseLog()
	jobs = newJobHub()
	showLogPtr = map[string]*bool{}
	screen = screenMain
	refreshMainSnaps()
}

func jobLogOpen(platform string) *bool {
	if p := showLogPtr[platform]; p != nil {
		return p
	}
	b := false
	showLogPtr[platform] = &b
	return &b
}

func jobTitle(platform string) string {
	switch platform {
	case platformIOS:
		return "iOS bundle"
	case platformAndroid:
		return "Android bundle"
	case platformMacOS:
		return "macOS bundle"
	case platformLinux:
		return "Linux bundle"
	case platformWindows:
		return "Windows bundle"
	case "macos-notarize":
		return "macOS notarize"
	default:
		return platform + " job"
	}
}

// recordAndSaveRelease updates history under a lock so parallel platform jobs
// do not clobber bundle-releases.json.
func recordAndSaveRelease(appID, platform, version, build, path string, extra ...string) error {
	releaseLogMu.Lock()
	defer releaseLogMu.Unlock()
	releaseLog.recordSuccess(appID, platform, version, build, path, extra...)
	return saveReleaseLog(releaseLog)
}

func markNotarizedAndSave(appID, version, platform string) error {
	releaseLogMu.Lock()
	defer releaseLogMu.Unlock()
	releaseLog.markNotarized(appID, version, platform)
	return saveReleaseLog(releaseLog)
}

// refreshMainSnaps loads path/validation data for the main list once per visit.
func refreshMainSnaps() {
	mainSnaps = make([]mainAppSnap, len(store.Apps))
	for i, a := range store.Apps {
		pkgDir := resolvePackagePath(wd, a.Package)
		iconPath := resolveIconPath(pkgDir, a.IconPath)
		exists, isDir := false, true
		if iconPath != "" {
			st, err := os.Stat(iconPath)
			exists = err == nil
			isDir = exists && st.IsDir()
		}
		mainSnaps[i] = mainAppSnap{
			IconPath: iconPath,
			IconOK:   exists && !isDir,
			Invalid:  appConfiguredIncomplete(a, wd),
		}
	}
}

// refreshEditSnap loads icon existence + validation for the current edit draft.
func refreshEditSnap() {
	pkgDir := resolvePackagePath(wd, editApp.Package)
	iconAbs := resolveIconPath(pkgDir, editApp.IconPath)
	ok := false
	if iconAbs != "" {
		if st, err := os.Stat(iconAbs); err == nil && !st.IsDir() {
			ok = true
		}
	}
	var issues []ValidationIssue
	if !editIsNew {
		issues = append(issues, validateAppShared(editApp, wd)...)
		if editApp.IOS != nil {
			issues = append(issues, validateIOSWithWD(editApp, wd)...)
		}
		if editApp.Android != nil {
			issues = append(issues, validateAndroidWithWD(editApp, wd)...)
		}
		if editApp.MacOS != nil {
			issues = append(issues, validateMacOSWithWD(editApp, wd)...)
		}
		if editApp.Linux != nil {
			issues = append(issues, validateLinuxWithWD(editApp, wd)...)
		}
		if editApp.Windows != nil {
			issues = append(issues, validateWindowsWithWD(editApp, wd)...)
		}
	}
	editSnap = editScreenSnap{
		PkgKey:  editApp.Package + "\x00" + editApp.IconPath,
		IconAbs: iconAbs,
		IconOK:  ok,
		Issues:  issues,
	}
}

// maybeRefreshEditSnap recomputes edit derived state when package/icon paths change.
func maybeRefreshEditSnap() {
	key := editApp.Package + "\x00" + editApp.IconPath
	if key != editSnap.PkgKey {
		refreshEditSnap()
	}
}

// refreshVersionSnaps reloads artifact existence for the open version page.
// Cost: a few os.Stat + in-memory validation — fine to call inline on the UI
// thread after open/delete/mark-released. From background jobs, use
// refreshVersionSnapsFromBackground so assignment happens under the frame lock.
func refreshVersionSnaps() {
	versionSnaps = computeVersionSnaps()
}

// refreshVersionSnapsFromBackground is for build/notarize goroutines.
// Still cheap (Stats), but must not mutate UI state off the frame lock.
func refreshVersionSnapsFromBackground() {
	snaps := computeVersionSnaps()
	native.WithFrameLock(func() {
		versionSnaps = snaps
	})
	native.RequestNextFrame()
}

func computeVersionSnaps() map[string]platformSnap {
	if historyIndex < 0 || historyIndex >= len(store.Apps) {
		return nil
	}
	a := store.Apps[historyIndex]
	ver := strings.TrimSpace(detailVersion)
	mutable := releaseLog.versionIsMutable(a.ID, ver)
	out := map[string]platformSnap{}
	for _, plat := range []string{platformIOS, platformAndroid, platformMacOS, platformLinux, platformWindows} {
		entry, has := releaseLog.entryFor(a.ID, ver, plat)
		pathOK := map[string]bool{}
		exists := false
		if has {
			for _, p := range append([]string{entry.Path}, entry.Extra...) {
				if p == "" {
					continue
				}
				st, err := os.Stat(p)
				ok := err == nil
				pathOK[p] = ok
				if p == entry.Path && ok {
					exists = true
				}
				if p == entry.Path && err == nil && st.IsDir() {
					exists = true
				}
			}
			if !exists {
				if _, err := os.Stat(entry.Path); err == nil {
					exists = true
				}
			}
		}
		lastVer, lastBuild := releaseLog.lastForPlatform(a.ID, plat)
		var issues []ValidationIssue
		if !has && mutable {
			switch plat {
			case platformIOS:
				issues = append(validateAppShared(a, wd), validateIOSWithWD(a, wd)...)
			case platformAndroid:
				issues = append(validateAppShared(a, wd), validateAndroidWithWD(a, wd)...)
			case platformMacOS:
				issues = append(validateAppShared(a, wd), validateMacOSWithWD(a, wd)...)
			case platformLinux:
				issues = append(validateAppShared(a, wd), validateLinuxWithWD(a, wd)...)
			case platformWindows:
				issues = append(validateAppShared(a, wd), validateWindowsWithWD(a, wd)...)
			}
		}
		out[plat] = platformSnap{
			Has: has, Exists: exists, Entry: entry, PathOK: pathOK,
			Issues: issues, LastVer: lastVer, LastBuild: lastBuild,
			NextBuild: nextBuildNumber(lastBuild), Mutable: mutable,
		}
	}
	return out
}

func guiMain() {
	initGUIState()

	go func() {
		if runtime.GOOS == "darwin" {
			t, _ := listXcodeTeams()
			teams = t
			teamsReady = true
			identities = listCodesignIdentities()
			installerIdentities = listInstallerIdentities()
			macProvisionProfiles = listMacAppStoreProfiles("")
			identsReady = true
		} else {
			teamsReady = true
			identsReady = true
		}
		_, _, _ = ensurePackages(wd)
		wakeUI()
	}()

	app.SetupIconBytes(iconPNG)
	app.SetupWindow(brand.Title+" Bundle", 880, 720)
	app.Run(RootView)
}

func RootView() {
	// Engine root is already window-sized. Viewport here matches mobilerun:
	// extrinsic budget so Grow children can take leftover main-axis space.
	native.ModAttrs(native.Viewport, native.Expand, native.Background(220, 12, 96, 1))

	switch screen {
	case screenApp:
		viewApp()
	case screenBasic:
		viewBasic()
	case screenPlatform:
		viewPlatform()
	case screenHistory:
		viewHistory()
	default:
		native.Container(native.Attrs(native.Pad2(12, 16), native.Gap(10), native.Expand), func() {
			viewMain()
		})
	}
}

func header(title, subtitle string) {
	native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(12)), func() {
		if appIcon != nil {
			native.ImageView(native.UseImage("bundle-app-icon", appIcon), native.Vec2{48, 48})
		}
		native.Container(native.Attrs(native.Gap(4)), func() {
			native.Label(title, native.FontSize(22), native.FontWeight(native.WeightBold))
			if subtitle != "" {
				native.Label(subtitle, native.FontSize(12), native.TextColor(0, 0, 45, 1))
			}
		})
	})
}

func fieldLabel(s string) {
	native.Label(s, native.FontSize(11), native.FontWeight(native.WeightBold), native.TextColor(220, 15, 30, 1))
}

// --- Main: list of apps ---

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

// startEditApp is the old entry; basic config only.
func startEditApp(i int) { startBasicEdit(i) }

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

func viewBasic() {
	pkgs, pkgsReady, pkgsErr := ensurePackages(wd)
	maybeRefreshEditSnap()

	title := "Basic configuration"
	if editIsNew {
		title = "Add application"
	}
	sub := "Shared package, name, app ID, and icon. Platforms can override these."

	native.Container(native.Attrs(native.Pad2(12, 16), native.Gap(10), native.Grow(1), native.Expand), func() {
		header(title, sub)

		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
			if widgets.ButtonExt("← Back", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				if editIsNew || editIndex < 0 {
					refreshMainSnaps()
					screen = screenMain
				} else {
					openAppScreen(editIndex)
				}
			}
			widgets.Filler(1)
			if widgets.ButtonExt("Save", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
				doSaveEdit()
			}
		})
		if saveErr != "" {
			native.Label(saveErr, native.FontSize(12), native.TextColor(10, 70, 40, 1))
		}
		if !editIsNew && len(editSnap.Issues) > 0 {
			native.Container(native.Attrs(native.Pad(8), native.Gap(2), native.Background(15, 40, 96, 1), native.Corners(6)), func() {
				native.Label("Needs attention:", native.FontSize(11), native.FontWeight(native.WeightBold), native.TextColor(10, 60, 30, 1))
				for _, is := range editSnap.Issues {
					native.Label("• "+is.Message, native.FontSize(11), native.TextColor(10, 55, 30, 1))
				}
			})
		}

		native.Container(native.Attrs(native.Viewport), func() {
			native.ScrollOnInput()
			basicFormBody(pkgs, pkgsReady, pkgsErr)
			widgets.ScrollBars()
		})
	})
}

// viewPlatform edits one platform: identity overrides + packaging.
func viewPlatform() {
	maybeRefreshEditSnap()
	plat := editPlatform
	title := platformDisplayName(plat) + " configuration"
	sub := "Empty identity fields inherit from basic configuration."

	native.Container(native.Attrs(native.Pad2(12, 16), native.Gap(10), native.Grow(1), native.Expand), func() {
		header(title, sub)

		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
			if widgets.ButtonExt("← Back", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
				if editIndex >= 0 {
					openAppScreen(editIndex)
				} else {
					refreshMainSnaps()
					screen = screenMain
				}
			}
			widgets.Filler(1)
			if widgets.ButtonExt("Save", widgets.ButtonAttrs{Accent: widgets.AccentMeadow}, widgets.DefaultButtonLook()) {
				doSaveEdit()
			}
		})
		if saveErr != "" {
			native.Label(saveErr, native.FontSize(12), native.TextColor(10, 70, 40, 1))
		}

		pkgDir := resolvePackagePath(wd, editApp.Package)
		native.Container(native.Attrs(native.Viewport), func() {
			native.ScrollOnInput()
			native.Container(native.Attrs(native.Gap(12), native.Expand), func() {
				native.Label("Identity overrides", native.FontSize(14), native.FontWeight(native.WeightBold))
				id := editApp.platformIdentityPtr(plat)
				if id != nil {
					platformIdentityFields(id, pkgDir)
				}
				native.Label("Packaging", native.FontSize(14), native.FontWeight(native.WeightBold))
				switch plat {
				case platformIOS:
					if editApp.IOS != nil {
						iosPackagingFields(editApp.IOS)
					}
				case platformAndroid:
					if editApp.Android != nil {
						androidPackagingFields(editApp.Android)
					}
				case platformMacOS:
					if editApp.MacOS != nil {
						macosPackagingFields(editApp.MacOS)
					}
				case platformLinux:
					if editApp.Linux != nil {
						linuxPackagingFields(editApp.Linux)
					}
				case platformWindows:
					if editApp.Windows != nil {
						windowsPackagingFields(editApp.Windows)
					}
				}
			})
			widgets.ScrollBars()
		})
	})
}

func basicFormBody(pkgs []MainPkg, pkgsReady bool, pkgsErr error) {
	native.Container(native.Attrs(native.Gap(12), native.Expand), func() {
		// Package
		native.Container(native.Attrs(native.Gap(4)), func() {
			fieldLabel("Package")
			current := editApp.Package
			if current == "" {
				current = "Select package…"
			}
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
				switch {
				case pkgsErr != nil && len(pkgs) == 0:
					widgets.ButtonExt(current, widgets.ButtonAttrs{Icon: widgets.TypArrowSortedDown, Disabled: true}, widgets.DefaultButtonLook())
				case !pkgsReady && len(pkgs) == 0:
					widgets.ButtonExt("Scanning…", widgets.ButtonAttrs{Icon: widgets.TypArrowSortedDown, Disabled: true}, widgets.DefaultButtonLook())
				default:
					widgets.MenuButton(widgets.MenuIcon, current, func() {
						_ = widgets.MenuFilterQuery()
						for _, p := range pkgs {
							p := p
							label := p.Rel
							if label == "" || label == "." {
								label = p.Dir
							}
							if !widgets.MenuFilterMatches(label) {
								continue
							}
							if widgets.MenuItem(widgets.NoIcon, label) {
								editApp.Package = p.Rel
								if p.Rel == "." {
									editApp.Package = p.Dir
								}
								// Fill defaults when empty
								if strings.TrimSpace(editApp.Name) == "" {
									editApp.Name = filepath.Base(p.Dir)
								}
								if strings.TrimSpace(editApp.AppID) == "" && strings.TrimSpace(editApp.AppIDPrefix) != "" {
									editApp.AppID = strings.TrimRight(editApp.AppIDPrefix, ".") + "." + sanitizeAppIDComponent(filepath.Base(p.Dir))
								}
								if strings.TrimSpace(editApp.IconPath) == "" {
									if rel := defaultPackageIconRel(p.Dir); rel != "" {
										editApp.IconPath = rel
									}
								}
								refreshEditSnap()
							}
						}
					})
				}
				if widgets.ButtonExt("", widgets.ButtonAttrs{Icon: widgets.SymRefresh}, widgets.DefaultButtonLook()) {
					invalidatePackages()
					_, _, _ = ensurePackages(wd)
				}
			})
		})

		pkgDir := resolvePackagePath(wd, editApp.Package)

		// Identity row
		native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossAlign(native.AlignStart)), func() {
			// Icon preview
			native.Container(native.Attrs(native.FixSize(96, 96), native.Clip, native.Corners(18),
				native.Background(0, 0, 90, 1), native.BorderWidth(1), native.BorderColor(0, 0, 75, 1), native.Center), func() {
				if editSnap.IconOK && editSnap.IconAbs != "" {
					native.Image(editSnap.IconAbs, native.Vec2{96, 96})
					return
				}
				native.Label("no icon", native.FontSize(11), native.TextColor(0, 0, 55, 1))
			})

			native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Application name")
					widgets.TextInput(&editApp.Name)
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("App ID prefix")
					widgets.TextInput(&editApp.AppIDPrefix)
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("App ID (full reverse-DNS)")
					widgets.TextInput(&editApp.AppID)
					if bid := editApp.effectiveBundleID(); bid != "" {
						native.Label("Effective: "+bid, native.FontSize(10), native.TextColor(0, 0, 50, 1))
					}
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Icon")
					widgets.DirectoryBrowseExt(&editApp.IconPath, widgets.FileBrowserAttrs{
						Files: true, Dirs: false, Title: "Choose app icon",
						Width: 560, Start: iconBrowseStart(pkgDir, editApp.IconPath),
						Exts: []string{".png", ".jpg", ".jpeg", ".webp", ".gif"},
					})
					native.Label("Relative to package when under the package directory",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
			})
		})
	})
}

func iosPackagingFields(c *IOSConfig) {
	native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Apple Team ID")
			if teamsReady && len(teams) > 0 {
				cur := c.TeamID
				lab := cur
				if lab == "" {
					lab = "Select team…"
				}
				for _, t := range teams {
					if t.ID == cur {
						lab = teamLabel(t)
						break
					}
				}
				widgets.MenuButton(widgets.MenuIcon, lab, func() {
					for _, t := range teams {
						t := t
						if widgets.MenuItem(widgets.NoIcon, teamLabel(t)) {
							c.TeamID = t.ID
						}
					}
				})
			} else {
				widgets.TextInput(&c.TeamID)
			}
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Signing identity (optional pin)")
			cur := c.Identity
			if cur == "" {
				cur = "Automatic"
			}
			widgets.MenuButton(widgets.MenuIcon, cur, func() {
				if widgets.MenuItem(widgets.NoIcon, "Automatic") {
					c.Identity = ""
				}
				for _, id := range identities {
					id := id
					if widgets.MenuItem(widgets.NoIcon, id) {
						c.Identity = id
					}
				}
			})
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Export method")
			widgets.SegmentedControl(&c.Method, func() {
				widgets.SegmentedCell("Debugging", "debugging")
				widgets.SegmentedCell("App Store", "app-store-connect")
				widgets.SegmentedCell("Ad Hoc", "ad-hoc")
			})
			native.Label("App Store export may show a system keychain password dialog (Allow / Always Allow).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Release directory")
			widgets.DirectoryBrowseExt(&c.ReleaseDir, widgets.FileBrowserAttrs{
				Files: false, Dirs: true, Title: "Release output directory",
				Width: 560, Start: releaseDirStart(c.ReleaseDir),
			})
			native.Label("IPA is written here (created if missing). Relative paths are from the working directory.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
	})
}

func androidPackagingFields(c *AndroidConfig) {
	native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Keystore")
			widgets.DirectoryBrowseExt(&c.Keystore, widgets.FileBrowserAttrs{
				Files: true, Dirs: false, Title: "Choose release keystore",
				Width: 560, Start: keystoreBrowseStart(c.Keystore),
				Exts: []string{".jks", ".keystore"},
			})
			native.Label("Path to your .jks / .keystore. Passwords are prompted when bundling, not saved.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Key alias")
			widgets.TextInput(&c.KeyAlias)
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("ABI")
			widgets.SegmentedControl(&c.Arch, func() {
				widgets.SegmentedCell("arm64", "arm64")
				widgets.SegmentedCell("arm 32-bit", "arm")
			})
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Release directory")
			widgets.DirectoryBrowseExt(&c.ReleaseDir, widgets.FileBrowserAttrs{
				Files: false, Dirs: true, Title: "Release output directory",
				Width: 560, Start: releaseDirStart(c.ReleaseDir),
			})
			native.Label("APK is written here (created if missing).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
	})
}

func macosPackagingFields(c *MacOSConfig) {
	normalizeMacOSConfig(c)
	native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
		native.Container(native.Attrs(native.Gap(4)), func() {
			fieldLabel("Architectures")
			native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossMid, native.Wrap), func() {
				widgets.CheckBox(&c.ArchARM64, "arm64")
				widgets.CheckBox(&c.ArchAMD64, "amd64")
			})
			native.Label("Select both to produce a universal binary (lipo).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		native.Container(native.Attrs(native.Gap(4)), func() {
			fieldLabel("Outputs")
			native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossMid, native.Wrap), func() {
				widgets.CheckBox(&c.SelfDist, "Self distribution (.app + zip)")
				widgets.CheckBox(&c.AppStore, "App Store submission (.pkg)")
			})
			native.Label("Self-dist uses Developer ID + optional notarize. App Store uses productbuild → Transporter.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		if c.SelfDist {
			native.Container(native.Attrs(native.Pad(10), native.Gap(8),
				native.Background(0, 0, 97, 1), native.BorderWidth(1), native.BorderColor(0, 0, 88, 1), native.Corners(6)), func() {
				native.Label("Self distribution", native.FontSize(12), native.FontWeight(native.WeightBold))
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Developer ID identity (optional pin)")
					cur := c.Identity
					if cur == "" {
						cur = "Automatic (first Developer ID Application)"
					}
					widgets.MenuButton(widgets.MenuIcon, cur, func() {
						if widgets.MenuItem(widgets.NoIcon, "Automatic") {
							c.Identity = ""
						}
						for _, id := range identities {
							id := id
							if !strings.Contains(id, "Developer ID Application") {
								continue
							}
							if widgets.MenuItem(widgets.NoIcon, id) {
								c.Identity = id
							}
						}
					})
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Notary keychain profile (for later notarize)")
					widgets.TextInput(&c.NotaryProfile)
					native.Label("Used when you run Notarize on a self-dist build.",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
			})
		}
		if c.AppStore {
			native.Container(native.Attrs(native.Pad(10), native.Gap(8),
				native.Background(0, 0, 97, 1), native.BorderWidth(1), native.BorderColor(0, 0, 88, 1), native.Corners(6)), func() {
				native.Label("App Store", native.FontSize(12), native.FontWeight(native.WeightBold))
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("App category (LSApplicationCategoryType)")
					widgets.MenuButton(widgets.MenuIcon, macOSCategoryLabel(c.Category), func() {
						for _, cat := range macOSAppCategories {
							cat := cat
							if widgets.MenuItem(widgets.NoIcon, cat.Label) {
								c.Category = cat.UTI
							}
						}
					})
					native.Label("Required in Info.plist for Transporter / Mac App Store.",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("App signing identity (optional pin)")
					cur := c.AppStoreIdentity
					if cur == "" {
						cur = "Automatic (Mac App Distribution)"
					}
					widgets.MenuButton(widgets.MenuIcon, cur, func() {
						if widgets.MenuItem(widgets.NoIcon, "Automatic") {
							c.AppStoreIdentity = ""
						}
						for _, id := range identities {
							id := id
							if !strings.Contains(id, "3rd Party Mac Developer Application") &&
								!strings.Contains(id, "Apple Distribution") &&
								!strings.Contains(id, "Mac App Distribution") {
								continue
							}
							if widgets.MenuItem(widgets.NoIcon, id) {
								c.AppStoreIdentity = id
							}
						}
					})
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Installer identity for .pkg")
					cur := c.InstallerIdentity
					if cur == "" {
						cur = "Automatic (3rd Party Mac Developer Installer)"
					}
					widgets.MenuButton(widgets.MenuIcon, cur, func() {
						if widgets.MenuItem(widgets.NoIcon, "Automatic") {
							c.InstallerIdentity = ""
						}
						for _, id := range installerIdentities {
							id := id
							if !isMacAppStoreInstallerIdentity(id) {
								continue
							}
							if widgets.MenuItem(widgets.NoIcon, id) {
								c.InstallerIdentity = id
							}
						}
						if len(installerIdentities) == 0 {
							widgets.MenuItem(widgets.NoIcon, "(none found — create Mac Installer Distribution in Xcode)")
						}
					})
					native.Label("Required for Transporter. Uses Mac Installer Distribution.",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Provisioning profile (Mac App Store)")
					bundleID := editApp.platformBundleID(platformMacOS)
					cur := strings.TrimSpace(c.ProvisionProfile)
					curLabel := provisionProfileMenuLabel(cur)
					widgets.MenuButton(widgets.MenuIcon, curLabel, func() {
						if widgets.MenuItem(widgets.NoIcon, "Automatic (from Xcode / known folders)") {
							c.ProvisionProfile = ""
						}
						found := filterMacProfilesCached(bundleID)
						for _, p := range found {
							p := p
							label := p.Name
							if label == "" {
								label = filepath.Base(p.Path)
							}
							if p.BundleID != "" {
								label += " · " + p.BundleID
							}
							if widgets.MenuItem(widgets.NoIcon, label) {
								c.ProvisionProfile = p.Path
								provisionLabelPath = ""
							}
						}
						if len(found) == 0 {
							widgets.MenuItem(widgets.NoIcon, "(none cached — Browse or restart after Download Manual Profiles)")
						}
					})
					widgets.DirectoryBrowseExt(&c.ProvisionProfile, widgets.FileBrowserAttrs{
						Files: true, Dirs: false,
						Title: "Mac App Store provisioning profile",
						Width: 560,
						Start: provisionBrowseStart(c.ProvisionProfile),
					})
					native.Label("Automatic uses profiles loaded at startup from Xcode’s folder.",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
			})
		}
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Release directory")
			widgets.DirectoryBrowseExt(&c.ReleaseDir, widgets.FileBrowserAttrs{
				Files: false, Dirs: true, Title: "Release output directory",
				Width: 560, Start: releaseDirStart(c.ReleaseDir),
			})
			native.Label("Artifacts (.app, .zip, .pkg) are written under this directory.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
	})
}

func linuxPackagingFields(c *LinuxConfig) {
	normalizeLinuxConfig(c)
	native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
		native.Container(native.Attrs(native.Gap(4)), func() {
			fieldLabel("Architectures")
			native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossMid, native.Wrap), func() {
				widgets.CheckBox(&c.ArchARM64, "arm64")
				widgets.CheckBox(&c.ArchAMD64, "amd64")
			})
			native.Label("One .tar.gz per selected arch (binary + .desktop + icon).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Release directory")
			widgets.DirectoryBrowseExt(&c.ReleaseDir, widgets.FileBrowserAttrs{
				Files: false, Dirs: true, Title: "Release output directory",
				Width: 560, Start: releaseDirStart(c.ReleaseDir),
			})
			native.Label("Tarballs are written under this directory.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
	})
}

func windowsPackagingFields(c *WindowsConfig) {
	normalizeWindowsConfig(c)
	native.Container(native.Attrs(native.Gap(8), native.Expand), func() {
		native.Container(native.Attrs(native.Gap(4)), func() {
			fieldLabel("Architectures")
			native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossMid, native.Wrap), func() {
				widgets.CheckBox(&c.ArchARM64, "arm64")
				widgets.CheckBox(&c.ArchAMD64, "amd64")
			})
			native.Label("One .zip per selected arch (App.exe + optional icon).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
		native.Container(native.Attrs(native.Gap(3)), func() {
			fieldLabel("Release directory")
			widgets.DirectoryBrowseExt(&c.ReleaseDir, widgets.FileBrowserAttrs{
				Files: false, Dirs: true, Title: "Release output directory",
				Width: 560, Start: releaseDirStart(c.ReleaseDir),
			})
			native.Label("Zips are written under this directory.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})
	})
}

// provisionProfileMenuLabel returns a display string without re-decoding every frame.
func provisionProfileMenuLabel(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "Automatic (match bundle id from Xcode profiles)"
	}
	if path == provisionLabelPath && provisionLabelCache != "" {
		return provisionLabelCache
	}
	// Prefer startup cache (no process spawn).
	for _, p := range macProvisionProfiles {
		if p.Path == path {
			label := p.Name
			if label == "" {
				label = filepath.Base(path)
			} else {
				label = label + " · " + filepath.Base(path)
			}
			provisionLabelPath = path
			provisionLabelCache = label
			return label
		}
	}
	label := filepath.Base(path)
	provisionLabelPath = path
	provisionLabelCache = label
	return label
}

// filterMacProfilesCached filters the startup profile cache by bundle id.
func filterMacProfilesCached(bundleID string) []ProvisioningProfile {
	bundleID = strings.TrimSpace(bundleID)
	if bundleID == "" {
		return append([]ProvisioningProfile(nil), macProvisionProfiles...)
	}
	var exact, all []ProvisioningProfile
	for _, p := range macProvisionProfiles {
		all = append(all, p)
		if p.BundleID == bundleID {
			exact = append(exact, p)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return all
}

func provisionBrowseStart(path string) string {
	path = strings.TrimSpace(path)
	if path != "" {
		if st, err := os.Stat(path); err == nil {
			if st.IsDir() {
				return path
			}
			return filepath.Dir(path)
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		xcode := filepath.Join(home, "Library", "Developer", "Xcode", "UserData", "Provisioning Profiles")
		if st, err := os.Stat(xcode); err == nil && st.IsDir() {
			return xcode
		}
		dl := filepath.Join(home, "Downloads")
		if st, err := os.Stat(dl); err == nil && st.IsDir() {
			return dl
		}
	}
	return wd
}

func keystoreBrowseStart(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return wd
	}
	if st, err := os.Stat(path); err == nil {
		if st.IsDir() {
			return path
		}
		return filepath.Dir(path)
	}
	return wd
}

// platformIdentityFields edits the four platform identity overrides.
// Empty fields inherit from shared App identity (hinted below each field).
func platformIdentityFields(id *PlatformIdentity, pkgDir string) {
	if id == nil {
		return
	}
	inheritHint := func(empty bool, inherited, emptyMsg string) {
		if empty {
			if inherited != "" {
				native.Label("Inherits: "+inherited, native.FontSize(10), native.TextColor(0, 0, 50, 1))
			} else {
				native.Label(emptyMsg, native.FontSize(10), native.TextColor(0, 0, 50, 1))
			}
		} else {
			native.Label("Platform-specific; clear to inherit", native.FontSize(10), native.TextColor(0, 0, 50, 1))
		}
	}
	native.Container(native.Attrs(native.Gap(3)), func() {
		fieldLabel("Application name (optional override)")
		widgets.TextInput(&id.Name)
		inheritHint(strings.TrimSpace(id.Name) == "", strings.TrimSpace(editApp.Name), "Empty = use shared name")
	})
	native.Container(native.Attrs(native.Gap(3)), func() {
		fieldLabel("App ID prefix (optional override)")
		widgets.TextInput(&id.AppIDPrefix)
		inheritHint(strings.TrimSpace(id.AppIDPrefix) == "", strings.TrimSpace(editApp.AppIDPrefix), "Empty = use shared prefix")
	})
	native.Container(native.Attrs(native.Gap(3)), func() {
		fieldLabel("App ID (optional override)")
		widgets.TextInput(&id.AppID)
		inheritHint(strings.TrimSpace(id.AppID) == "", editApp.effectiveBundleID(), "Empty = use shared App ID")
	})
	native.Container(native.Attrs(native.Gap(3)), func() {
		fieldLabel("Icon (optional override)")
		widgets.DirectoryBrowseExt(&id.IconPath, widgets.FileBrowserAttrs{
			Files: true, Dirs: false, Title: "Choose platform icon",
			Width: 560, Start: iconBrowseStart(pkgDir, id.IconPath),
			Exts: []string{".png", ".jpg", ".jpeg", ".webp", ".gif"},
		})
		inheritHint(strings.TrimSpace(id.IconPath) == "", strings.TrimSpace(editApp.IconPath), "Empty = use shared icon")
	})
}

func trimPlatformIdentity(id *PlatformIdentity, pkgDir string) {
	if id == nil {
		return
	}
	id.Name = strings.TrimSpace(id.Name)
	id.AppIDPrefix = strings.TrimSpace(id.AppIDPrefix)
	id.AppID = strings.TrimSpace(id.AppID)
	id.IconPath = relativizeIconPath(pkgDir, id.IconPath)
}

func doSaveEdit() {
	pkgDir := resolvePackagePath(wd, editApp.Package)
	editApp.IconPath = relativizeIconPath(pkgDir, editApp.IconPath)
	editApp.Package = strings.TrimSpace(editApp.Package)
	editApp.Name = strings.TrimSpace(editApp.Name)
	editApp.AppIDPrefix = strings.TrimSpace(editApp.AppIDPrefix)
	editApp.AppID = strings.TrimSpace(editApp.AppID)
	if editApp.IOS != nil {
		trimPlatformIdentity(&editApp.IOS.PlatformIdentity, pkgDir)
		editApp.IOS.TeamID = strings.TrimSpace(editApp.IOS.TeamID)
		editApp.IOS.Identity = strings.TrimSpace(editApp.IOS.Identity)
		editApp.IOS.Method = strings.TrimSpace(editApp.IOS.Method)
		editApp.IOS.ReleaseDir = strings.TrimSpace(editApp.IOS.ReleaseDir)
		if editApp.IOS.Method == "" {
			editApp.IOS.Method = "debugging"
		}
	}
	if editApp.Android != nil {
		trimPlatformIdentity(&editApp.Android.PlatformIdentity, pkgDir)
		editApp.Android.Keystore = strings.TrimSpace(editApp.Android.Keystore)
		editApp.Android.KeyAlias = strings.TrimSpace(editApp.Android.KeyAlias)
		editApp.Android.ReleaseDir = strings.TrimSpace(editApp.Android.ReleaseDir)
		editApp.Android.Arch = strings.TrimSpace(editApp.Android.Arch)
		if editApp.Android.Arch == "" {
			editApp.Android.Arch = "arm64"
		}
	}
	if editApp.MacOS != nil {
		trimPlatformIdentity(&editApp.MacOS.PlatformIdentity, pkgDir)
		editApp.MacOS.Identity = strings.TrimSpace(editApp.MacOS.Identity)
		editApp.MacOS.AppStoreIdentity = strings.TrimSpace(editApp.MacOS.AppStoreIdentity)
		editApp.MacOS.InstallerIdentity = strings.TrimSpace(editApp.MacOS.InstallerIdentity)
		editApp.MacOS.ProvisionProfile = strings.TrimSpace(editApp.MacOS.ProvisionProfile)
		editApp.MacOS.Category = strings.TrimSpace(editApp.MacOS.Category)
		editApp.MacOS.NotaryProfile = strings.TrimSpace(editApp.MacOS.NotaryProfile)
		editApp.MacOS.ReleaseDir = strings.TrimSpace(editApp.MacOS.ReleaseDir)
		normalizeMacOSConfig(editApp.MacOS)
	}
	if editApp.Linux != nil {
		trimPlatformIdentity(&editApp.Linux.PlatformIdentity, pkgDir)
		editApp.Linux.ReleaseDir = strings.TrimSpace(editApp.Linux.ReleaseDir)
		normalizeLinuxConfig(editApp.Linux)
	}
	if editApp.Windows != nil {
		trimPlatformIdentity(&editApp.Windows.PlatformIdentity, pkgDir)
		editApp.Windows.ReleaseDir = strings.TrimSpace(editApp.Windows.ReleaseDir)
		normalizeWindowsConfig(editApp.Windows)
	}
	if editIsNew {
		store.Apps = append(store.Apps, editApp)
		editIndex = len(store.Apps) - 1
		editIsNew = false
	} else if editIndex >= 0 && editIndex < len(store.Apps) {
		store.Apps[editIndex] = editApp
	}
	if err := saveStore(store); err != nil {
		saveErr = err.Error()
		return
	}
	saveErr = ""
	refreshMainSnaps()
	if editIndex >= 0 && editIndex < len(store.Apps) {
		openAppScreen(editIndex)
	} else {
		screen = screenMain
	}
}

func iconBrowseStart(pkgDir, iconPath string) string {
	iconPath = strings.TrimSpace(iconPath)
	if iconPath == "" {
		if pkgDir != "" {
			return pkgDir
		}
		return wd
	}
	abs := resolveIconPath(pkgDir, iconPath)
	if st, err := os.Stat(abs); err == nil {
		if st.IsDir() {
			return abs
		}
		return filepath.Dir(abs)
	}
	if pkgDir != "" {
		return pkgDir
	}
	return wd
}

func releaseDirStart(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return wd
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(wd, dir)
	}
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir
	}
	return wd
}

// --- Releases: version list + version detail ---

func openHistoryScreen(i int) {
	historyIndex = i
	actionErr = ""
	releaseLog = loadReleaseLog()
	screen = screenHistory
}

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

func platformVersionCard(a App, platform, version string) {
	snap, ok := versionSnaps[platform]
	if !ok {
		// Page opened without snap (shouldn't happen); fill once.
		refreshVersionSnaps()
		snap = versionSnaps[platform]
	}
	entry, has, exists := snap.Entry, snap.Has, snap.Exists
	mutable := snap.Mutable

	var icon widgets.IconGlyph
	var name string
	switch platform {
	case platformIOS:
		icon, name = widgets.TypVendorApple, "iOS"
	case platformAndroid:
		icon, name = widgets.TypVendorAndroid, "Android"
	case platformMacOS:
		icon, name = widgets.TypDeviceDesktop, "macOS"
	default:
		icon, name = widgets.TypDeviceDesktop, platform
	}

	lastVer, lastBuild, nextBuild := snap.LastVer, snap.LastBuild, snap.NextBuild
	thisBusy := jobs.isBusy(platform) || (platform == platformMacOS && jobs.isBusy("macos-notarize"))

	native.Container(native.Attrs(native.Pad(14), native.Gap(8), native.Expand,
		native.Background(0, 0, 100, 1), native.BorderWidth(1), native.BorderColor(0, 0, 82, 1), native.Corners(8)), func() {
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10)), func() {
			widgets.Icon(icon, native.FontSize(18))
			native.Label(name, native.FontSize(16), native.FontWeight(native.WeightBold))
			widgets.Filler(1)
			if has && exists {
				native.Label("Built", native.FontSize(11), native.TextColor(140, 50, 35, 1))
			} else if has && !exists {
				native.Label("file missing", native.FontSize(11), native.TextColor(10, 60, 40, 1))
			} else {
				native.Label("Not built", native.FontSize(11), native.TextColor(0, 0, 55, 1))
			}
		})

		// Config one-liner
		switch platform {
		case platformIOS:
			if a.IOS != nil {
				native.Label(fmt.Sprintf("Team %s · %s", orDash(a.IOS.TeamID), orDash(a.IOS.Method)),
					native.FontSize(11), native.TextColor(0, 0, 45, 1))
			}
		case platformAndroid:
			if a.Android != nil {
				native.Label(fmt.Sprintf("Keystore %s · %s",
					orDash(filepath.Base(a.Android.Keystore)), orDash(a.Android.Arch)),
					native.FontSize(11), native.TextColor(0, 0, 45, 1))
			}
		case platformMacOS:
			if a.MacOS != nil {
				normalizeMacOSConfig(a.MacOS)
				outs := []string{}
				if a.MacOS.SelfDist {
					outs = append(outs, "self-dist")
				}
				if a.MacOS.AppStore {
					outs = append(outs, "app-store")
				}
				native.Label(fmt.Sprintf("%s · %s", a.MacOS.macOSArchLabel(), strings.Join(outs, "+")),
					native.FontSize(11), native.TextColor(0, 0, 45, 1))
			}
		}

		if has {
			native.Label(fmt.Sprintf("build %s", orDash(entry.Build)), native.FontSize(11), native.TextColor(0, 0, 45, 1))
			for _, p := range append([]string{entry.Path}, entry.Extra...) {
				if p == "" {
					continue
				}
				col := native.TextColor(0, 0, 45, 1)
				if snap.PathOK != nil && !snap.PathOK[p] {
					col = native.TextColor(10, 50, 40, 1)
				}
				native.Label(p, native.FontSize(11), col)
			}
			if entry.Notarized {
				native.Label("Notarized", native.FontSize(11), native.TextColor(140, 50, 35, 1))
			}
		} else {
			native.Label(fmt.Sprintf("Last for this platform: v%s · build %s → next build %s",
				orDash(lastVer), orDash(lastBuild), nextBuild),
				native.FontSize(11), native.TextColor(0, 0, 45, 1))
		}

		// Validation + build affordances when not yet built for this version
		if !has {
			if !mutable {
				native.Label("This version is frozen — open the latest Open version to build.",
					native.FontSize(11), native.TextColor(0, 0, 50, 1))
				return
			}
			for _, is := range snap.Issues {
				native.Label("• "+is.Message, native.FontSize(11), native.TextColor(10, 55, 30, 1))
			}
			if verErr := versionFormatOK(version); verErr != nil {
				native.Label("• "+verErr.Error(), native.FontSize(11), native.TextColor(10, 55, 30, 1))
			}
			if platform == platformAndroid {
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Keystore password")
					widgets.PasswordInput(&androidStorePass)
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Key password (optional)")
					widgets.PasswordInput(&androidKeyPass)
				})
			}
			can := len(snap.Issues) == 0 &&
				versionFormatOK(version) == nil &&
				!thisBusy
			if platform == platformAndroid {
				can = can && strings.TrimSpace(androidStorePass) != ""
			}
			label := "Build " + name
			if widgets.ButtonExt(label, widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: !can || thisBusy}, widgets.DefaultButtonLook()) {
				switch platform {
				case platformIOS:
					startIOSBundle(historyIndex)
				case platformAndroid:
					startAndroidBundle(historyIndex)
				case platformMacOS:
					startMacOSBundle(historyIndex)
				}
			}
			return
		}

		// Built: post-build actions
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8), native.Wrap), func() {
			if exists {
				if widgets.ButtonExt(revealButtonLabel(), widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
					if err := revealInFileManager(entry.Path); err != nil {
						installMsg = "reveal: " + err.Error()
					}
				}
			}
			if mutable {
				if widgets.ButtonExt("Delete build…", widgets.ButtonAttrs{Disabled: thisBusy}, widgets.DefaultButtonLook()) {
					confirmDeletePlat = platform
					confirmDeleteVer = version
				}
			}
			switch platform {
			case platformAndroid:
				if exists {
					if widgets.ButtonExt("Install", widgets.ButtonAttrs{
						Accent:   widgets.AccentMeadow,
						Disabled: installBusy || installSerial == "" || thisBusy,
					}, widgets.DefaultButtonLook()) {
						startInstallAPK(a, entry)
					}
				}
			case platformIOS:
				native.Label("Upload with Transporter / App Store Connect for TestFlight",
					native.FontSize(11), native.TextColor(0, 0, 50, 1))
			case platformMacOS:
				zipPath, pkgPath := macOSArtifacts(entry)
				if pkgPath != "" {
					native.Label("Upload .pkg with Transporter for Mac App Store",
						native.FontSize(11), native.TextColor(0, 0, 50, 1))
					if snap.PathOK[pkgPath] {
						if widgets.ButtonExt("Reveal pkg", widgets.ButtonAttrs{}, widgets.DefaultButtonLook()) {
							_ = revealInFileManager(pkgPath)
						}
					}
				}
				if zipPath != "" {
					if entry.Notarized {
						native.Label("Self-dist notarized", native.FontSize(11), native.TextColor(0, 0, 50, 1))
					} else if mutable {
						profile := ""
						if a.MacOS != nil {
							profile = strings.TrimSpace(a.MacOS.NotaryProfile)
						}
						canNotary := snap.PathOK[zipPath] && profile != "" && !thisBusy
						if widgets.ButtonExt("Notarize", widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: !canNotary}, widgets.DefaultButtonLook()) {
							startMacOSNotarize(historyIndex, entry)
						}
						if profile == "" {
							native.Label("Set notary profile in Edit to enable Notarize (self-dist)",
								native.FontSize(10), native.TextColor(0, 0, 50, 1))
						}
					}
				}
			}
		})
	})
}

// macOSArtifacts picks zip/pkg paths from a release entry (primary + extras).
func macOSArtifacts(e ReleaseEntry) (zipPath, pkgPath string) {
	consider := func(p string) {
		switch strings.ToLower(filepath.Ext(p)) {
		case ".zip":
			if zipPath == "" {
				zipPath = p
			}
		case ".pkg":
			if pkgPath == "" {
				pkgPath = p
			}
		}
	}
	consider(e.Path)
	for _, p := range e.Extra {
		consider(p)
	}
	return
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

func startIOSBundle(appIndex int) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if issues := append(validateAppShared(a, wd), validateIOSWithWD(a, wd)...); len(issues) > 0 {
		var b strings.Builder
		b.WriteString("Cannot bundle — fix configuration:\n")
		for _, is := range issues {
			b.WriteString("• ")
			b.WriteString(is.Message)
			b.WriteByte('\n')
		}
		actionErr = strings.TrimSpace(b.String())
		return
	}
	version := strings.TrimSpace(detailVersion)
	if version == "" {
		actionErr = "version is required"
		return
	}
	if !releaseLog.versionIsMutable(a.ID, version) {
		actionErr = "this version is frozen — only the latest Open version can be built"
		return
	}
	if _, exists := releaseLog.entryFor(a.ID, version, platformIOS); exists {
		actionErr = "iOS already built — Delete build first, then Build again"
		return
	}
	if err := versionFormatOK(version); err != nil {
		actionErr = err.Error()
		return
	}
	prog := jobs.tryBegin(platformIOS, iosBundleSteps)
	if prog == nil {
		actionErr = "iOS already bundling"
		return
	}

	_, lastBuild := releaseLog.lastForPlatform(a.ID, platformIOS)
	build := nextBuildNumber(lastBuild)
	pkgDir := resolvePackagePath(wd, a.Package)
	ios := a.IOS
	outDir := ios.ReleaseDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(wd, outDir)
	}

	appID := a.ID
	opts := IOSBundleOpts{
		PkgDir:   pkgDir,
		TeamID:   ios.TeamID,
		Identity: ios.Identity,
		BundleID: a.platformBundleID(platformIOS),
		Name:     a.platformName(platformIOS),
		Version:  version,
		Build:    build,
		Method:   ios.Method,
		OutDir:   outDir,
		IconPath: a.resolvePlatformIcon(wd, platformIOS),
		Logf:     prog.appendf,
		OnStep:   prog.beginStep,
		Cancelled: func() bool {
			return prog.Cancelled()
		},
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		ipa, err := bundleIOS(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(iosBundleSteps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		if err := recordAndSaveRelease(appID, platformIOS, version, build, ipa); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		prog.finishOK(ipa)
		prog.appendf("— done: %s —", ipa)
		refreshVersionSnapsFromBackground()
	}()
}

func startAndroidBundle(appIndex int) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if issues := append(validateAppShared(a, wd), validateAndroidWithWD(a, wd)...); len(issues) > 0 {
		var b strings.Builder
		b.WriteString("Cannot bundle — fix configuration:\n")
		for _, is := range issues {
			b.WriteString("• ")
			b.WriteString(is.Message)
			b.WriteByte('\n')
		}
		actionErr = strings.TrimSpace(b.String())
		return
	}
	version := strings.TrimSpace(detailVersion)
	if version == "" {
		actionErr = "version is required"
		return
	}
	if !releaseLog.versionIsMutable(a.ID, version) {
		actionErr = "this version is frozen — only the latest Open version can be built"
		return
	}
	if _, exists := releaseLog.entryFor(a.ID, version, platformAndroid); exists {
		actionErr = "Android already built — Delete build first, then Build again"
		return
	}
	if err := versionFormatOK(version); err != nil {
		actionErr = err.Error()
		return
	}
	storePass := strings.TrimSpace(androidStorePass)
	if storePass == "" {
		actionErr = "Keystore password is required"
		return
	}
	prog := jobs.tryBegin(platformAndroid, androidBundleSteps)
	if prog == nil {
		actionErr = "Android already bundling"
		return
	}

	_, lastBuild := releaseLog.lastForPlatform(a.ID, platformAndroid)
	build := nextBuildNumber(lastBuild)
	pkgDir := resolvePackagePath(wd, a.Package)
	and := a.Android
	outDir := and.ReleaseDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(wd, outDir)
	}

	appID := a.ID
	// Android application ids must be valid reverse-DNS segments.
	appIDAndroid := androidPackageName(a.platformBundleID(platformAndroid), a.platformAppIDPrefix(platformAndroid), filepath.Base(pkgDir))

	opts := AndroidBundleOpts{
		PkgDir:    pkgDir,
		AppID:     appIDAndroid,
		Name:      a.platformName(platformAndroid),
		Version:   version,
		Build:     build,
		IconPath:  a.resolvePlatformIcon(wd, platformAndroid),
		Arch:      and.Arch,
		Keystore:  and.Keystore,
		KeyAlias:  and.KeyAlias,
		StorePass: storePass,
		KeyPass:   strings.TrimSpace(androidKeyPass),
		OutDir:    outDir,
		Logf:      prog.appendf,
		OnStep:    prog.beginStep,
		Cancelled: func() bool { return prog.Cancelled() },
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		apk, err := bundleAndroid(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(androidBundleSteps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		if err := recordAndSaveRelease(appID, platformAndroid, version, build, apk); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		// Clear passwords from memory after success.
		androidStorePass = ""
		androidKeyPass = ""
		prog.finishOK(apk)
		prog.appendf("— done: %s —", apk)
		refreshVersionSnapsFromBackground()
	}()
}

func startMacOSBundle(appIndex int) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if issues := append(validateAppShared(a, wd), validateMacOSWithWD(a, wd)...); len(issues) > 0 {
		var b strings.Builder
		b.WriteString("Cannot bundle — fix configuration:\n")
		for _, is := range issues {
			b.WriteString("• ")
			b.WriteString(is.Message)
			b.WriteByte('\n')
		}
		actionErr = strings.TrimSpace(b.String())
		return
	}
	version := strings.TrimSpace(detailVersion)
	if version == "" {
		actionErr = "version is required"
		return
	}
	if !releaseLog.versionIsMutable(a.ID, version) {
		actionErr = "this version is frozen — only the latest Open version can be built"
		return
	}
	if _, exists := releaseLog.entryFor(a.ID, version, platformMacOS); exists {
		actionErr = "macOS already built — Delete build first, then Build again"
		return
	}
	if err := versionFormatOK(version); err != nil {
		actionErr = err.Error()
		return
	}
	if jobs.isBusy("macos-notarize") {
		actionErr = "macOS notarize in progress"
		return
	}
	mac := a.MacOS
	normalizeMacOSConfig(mac)
	steps := macosBundleSteps(mac.SelfDist, mac.AppStore)
	prog := jobs.tryBegin(platformMacOS, steps)
	if prog == nil {
		actionErr = "macOS already bundling"
		return
	}

	_, lastBuild := releaseLog.lastForPlatform(a.ID, platformMacOS)
	build := nextBuildNumber(lastBuild)
	pkgDir := resolvePackagePath(wd, a.Package)
	outDir := mac.ReleaseDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(wd, outDir)
	}

	appID := a.ID
	opts := MacOSBundleOpts{
		PkgDir:            pkgDir,
		BundleID:          a.platformBundleID(platformMacOS),
		Name:              a.platformName(platformMacOS),
		Version:           version,
		Build:             build,
		IconPath:          a.resolvePlatformIcon(wd, platformMacOS),
		Archs:             mac.macOSArchs(),
		SelfDist:          mac.SelfDist,
		AppStore:          mac.AppStore,
		Identity:          mac.Identity,
		AppStoreIdentity:  mac.AppStoreIdentity,
		InstallerIdentity: mac.InstallerIdentity,
		ProvisionProfile:  mac.ProvisionProfile,
		Category:          mac.Category,
		ReleaseDir:        outDir,
		Logf:              prog.appendf,
		OnStep:            prog.beginStep,
		Cancelled:         func() bool { return prog.Cancelled() },
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		result, err := bundleMacOS(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(steps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		primary := result.Primary()
		if err := recordAndSaveRelease(appID, platformMacOS, version, build, primary, result.Extra()...); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		prog.finishOK(primary)
		prog.appendf("— done: %s —", primary)
		for _, e := range result.Extra() {
			prog.appendf("— also: %s —", e)
		}
		refreshVersionSnapsFromBackground()
	}()
}

func startLinuxBundle(appIndex int) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if issues := append(validateAppShared(a, wd), validateLinuxWithWD(a, wd)...); len(issues) > 0 {
		var b strings.Builder
		b.WriteString("Cannot bundle — fix configuration:\n")
		for _, is := range issues {
			b.WriteString("• ")
			b.WriteString(is.Message)
			b.WriteByte('\n')
		}
		actionErr = strings.TrimSpace(b.String())
		return
	}
	version := strings.TrimSpace(detailVersion)
	if version == "" {
		actionErr = "version is required"
		return
	}
	if !releaseLog.versionIsMutable(a.ID, version) {
		actionErr = "this version is frozen — only the latest Open version can be built"
		return
	}
	if _, exists := releaseLog.entryFor(a.ID, version, platformLinux); exists {
		actionErr = "Linux already built — Re-bundle to replace"
		return
	}
	if err := versionFormatOK(version); err != nil {
		actionErr = err.Error()
		return
	}
	prog := jobs.tryBegin(platformLinux, linuxBundleSteps)
	if prog == nil {
		actionErr = "Linux already bundling"
		return
	}

	_, lastBuild := releaseLog.lastForPlatform(a.ID, platformLinux)
	build := nextBuildNumber(lastBuild)
	pkgDir := resolvePackagePath(wd, a.Package)
	lin := a.Linux
	normalizeLinuxConfig(lin)
	outDir := lin.ReleaseDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(wd, outDir)
	}

	appID := a.ID
	opts := LinuxBundleOpts{
		PkgDir:     pkgDir,
		Name:       a.platformName(platformLinux),
		BundleID:   a.platformBundleID(platformLinux),
		Version:    version,
		Build:      build,
		IconPath:   a.resolvePlatformIcon(wd, platformLinux),
		Archs:      lin.linuxArchs(),
		ReleaseDir: outDir,
		Logf:       prog.appendf,
		OnStep:     prog.beginStep,
		Cancelled:  func() bool { return prog.Cancelled() },
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		primary, extra, err := bundleLinux(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(linuxBundleSteps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		if err := recordAndSaveRelease(appID, platformLinux, version, build, primary, extra...); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		prog.finishOK(primary)
		prog.appendf("— done: %s —", primary)
		for _, e := range extra {
			prog.appendf("— also: %s —", e)
		}
		refreshVersionSnapsFromBackground()
	}()
}

func startWindowsBundle(appIndex int) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if issues := append(validateAppShared(a, wd), validateWindowsWithWD(a, wd)...); len(issues) > 0 {
		var b strings.Builder
		b.WriteString("Cannot bundle — fix configuration:\n")
		for _, is := range issues {
			b.WriteString("• ")
			b.WriteString(is.Message)
			b.WriteByte('\n')
		}
		actionErr = strings.TrimSpace(b.String())
		return
	}
	version := strings.TrimSpace(detailVersion)
	if version == "" {
		actionErr = "version is required"
		return
	}
	if !releaseLog.versionIsMutable(a.ID, version) {
		actionErr = "this version is frozen — only the latest Open version can be built"
		return
	}
	if _, exists := releaseLog.entryFor(a.ID, version, platformWindows); exists {
		actionErr = "Windows already built — Re-bundle to replace"
		return
	}
	if err := versionFormatOK(version); err != nil {
		actionErr = err.Error()
		return
	}
	prog := jobs.tryBegin(platformWindows, windowsBundleSteps)
	if prog == nil {
		actionErr = "Windows already bundling"
		return
	}

	_, lastBuild := releaseLog.lastForPlatform(a.ID, platformWindows)
	build := nextBuildNumber(lastBuild)
	pkgDir := resolvePackagePath(wd, a.Package)
	win := a.Windows
	normalizeWindowsConfig(win)
	outDir := win.ReleaseDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(wd, outDir)
	}

	appID := a.ID
	opts := WindowsBundleOpts{
		PkgDir:     pkgDir,
		Name:       a.platformName(platformWindows),
		BundleID:   a.platformBundleID(platformWindows),
		Version:    version,
		Build:      build,
		IconPath:   a.resolvePlatformIcon(wd, platformWindows),
		Archs:      win.windowsArchs(),
		ReleaseDir: outDir,
		Logf:       prog.appendf,
		OnStep:     prog.beginStep,
		Cancelled:  func() bool { return prog.Cancelled() },
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		primary, extra, err := bundleWindows(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(windowsBundleSteps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		if err := recordAndSaveRelease(appID, platformWindows, version, build, primary, extra...); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		prog.finishOK(primary)
		prog.appendf("— done: %s —", primary)
		for _, e := range extra {
			prog.appendf("— also: %s —", e)
		}
		refreshVersionSnapsFromBackground()
	}()
}

func startMacOSNotarize(appIndex int, entry ReleaseEntry) {
	actionErr = ""
	if appIndex < 0 || appIndex >= len(store.Apps) {
		actionErr = "app not found"
		return
	}
	a := store.Apps[appIndex]
	if a.MacOS == nil {
		actionErr = "macOS not configured"
		return
	}
	profile := strings.TrimSpace(a.MacOS.NotaryProfile)
	if profile == "" {
		actionErr = "set notary keychain profile in Edit configuration"
		return
	}
	// Share the macOS job slot so bundle and notarize don't race on the same app.
	if jobs.isBusy(platformMacOS) {
		actionErr = "macOS is already busy"
		return
	}
	prog := jobs.tryBegin("macos-notarize", macosNotarizeSteps)
	if prog == nil {
		actionErr = "notarize already running"
		return
	}
	zipPath, _ := macOSArtifacts(entry)
	if zipPath == "" {
		zipPath = entry.Path
	}
	appPath := macOSAppBesideZip(zipPath)
	if appPath == "" || !pathExists(appPath) {
		prog.clearChrome()
		actionErr = "could not find self-dist .app next to " + zipPath
		return
	}
	if !fileExists(zipPath) {
		// Notarize will rewrite a zip beside the .app.
		zipPath = filepath.Join(filepath.Dir(appPath),
			strings.TrimSuffix(filepath.Base(appPath), ".app")+"-notarized.zip")
	}

	appID := a.ID
	version := entry.Version

	opts := MacOSNotarizeOpts{
		AppPath:   appPath,
		ZipPath:   zipPath,
		Profile:   profile,
		Logf:      prog.appendf,
		OnStep:    prog.beginStep,
		Cancelled: func() bool { return prog.Cancelled() },
		SetRunningCmd: func(cmd *exec.Cmd) {
			if cmd == nil {
				prog.clearRunningCmd()
			} else {
				prog.setRunningCmd(cmd)
			}
		},
	}

	go func() {
		outZip, err := notarizeMacOS(opts)
		if err != nil {
			prog.failStep(activeFailIndexFor(prog), err)
			if prog.Cancelled() {
				prog.appendf("— cancelled —")
			} else {
				prog.appendf("— error: %v —", err)
			}
			return
		}
		if prog.Cancelled() {
			prog.failStep(len(macosNotarizeSteps)-1, fmt.Errorf("cancelled"))
			prog.appendf("— cancelled —")
			return
		}
		if err := markNotarizedAndSave(appID, version, platformMacOS); err != nil {
			prog.appendf("warning: could not save release log: %v", err)
		}
		prog.finishOK(outZip)
		prog.appendf("— notarized: %s —", outZip)
		refreshVersionSnapsFromBackground()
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
