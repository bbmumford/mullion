package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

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
