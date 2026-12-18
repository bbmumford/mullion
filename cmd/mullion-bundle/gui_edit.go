package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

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
