package main

import (
	"github.com/bbmumford/mullion/internal/brand"
	"os"
	"path/filepath"
	"strings"

	"github.com/bbmumford/mullion/native/app"

	"github.com/bbmumford/mullion/native"
)

const (
	screenMain     = 0
	screenApp      = 1 // app hub: open version + platforms
	screenBasic    = 2 // shared package / identity config
	screenPlatform = 3 // one platform's packaging + identity overrides
	screenHistory  = 4 // secondary version archive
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

	saveErr        string
	actionErr      string
	showNewVersion bool // new-version draft panel on app page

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
		loadSigningLists(platformSigningSource())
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
