package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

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
