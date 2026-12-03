package main

import (
	"fmt"
	"github.com/bbmumford/mullion/internal/brand"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

var (
	wd     string
	cfg    Config
	runner *Runner

	teams        []Team
	teamsReady   bool
	deviceNames  []string
	runtimeNames []string

	lastPkgKey string
)

func RootView() {
	pkgs, pkgsReady, pkgsErr := ensureMullionPackages(wd)
	devices, devsReady, devsErr := ensureDevices()

	if key := packageKey(cfg.Package); key != lastPkgKey {
		if cfg.Packages == nil {
			cfg.Packages = map[string]PackageSettings{}
		}
		if lastPkgKey != "" {
			cfg.Packages[lastPkgKey] = PackageSettings{
				AppID:    strings.TrimSpace(cfg.AppID),
				AppName:  strings.TrimSpace(cfg.AppName),
				IconPath: strings.TrimSpace(cfg.IconPath),
			}
		}
		lastPkgKey = key
		cfg.applyPackageSettings()
	}

	native.ModAttrs(native.Viewport, native.Expand, native.Background(220, 12, 96, 1))
	// Header
	native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10)), func() {
		if appIcon != nil {
			native.ImageView(native.UseImage("mobilerun-app-icon", appIcon), native.Vec2{64, 64})
		}
		native.Container(native.Attrs(native.Gap(10)), func() {
			native.Label(brand.Title+" Mobile Run", native.FontSize(24), native.FontWeight(native.WeightBold))
			native.Label("Dev launcher: build a package main and run it on iOS or Android (not store packaging).",
				native.FontSize(12), native.TextColor(0, 0, 40, 1))
		})
	})
	native.Label(wd, native.FontSize(11), native.TextColor(0, 0, 55, 1))

	native.Container(native.Attrs(native.Pad2(10, 20), native.Gap(4)), func() {
		// Platform
		native.Container(native.Attrs(native.Gap(6)), func() {
			fieldLabel("Platform")
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(12), native.Wrap), func() {
				widgets.SegmentedControl(&cfg.Platform, func() {
					widgets.SegmentedCell("iOS", platformIOS)
					widgets.SegmentedCell("Android", platformAndroid)
				})
			})
			if cfg.Platform == platformIOS && runtime.GOOS != "darwin" {
				native.Label("iOS builds require macOS + Xcode.",
					native.FontSize(10), native.TextColor(10, 70, 40, 1))
			}
		})

		if cfg.Platform == platformIOS {
			iosTargetPanel()
		} else {
			androidDevicePanel(devices, devsReady, devsErr)
		}

		// Package (menu + rescan)
		native.Container(native.Attrs(native.Gap(6)), func() {
			fieldLabel("Package")
			// Always use menu chrome so height stays stable while scanning.
			current := cfg.Package
			if current == "" {
				current = "Select package…"
			}
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
				switch {
				case pkgsErr != nil && len(pkgs) == 0:
					widgets.ButtonExt(current, widgets.ButtonAttrs{Icon: widgets.TypArrowSortedDown, Disabled: true}, widgets.DefaultButtonLook())
				case !pkgsReady && len(pkgs) == 0:
					widgets.ButtonExt("Scanning for package main…", widgets.ButtonAttrs{Icon: widgets.TypArrowSortedDown, Disabled: true}, widgets.DefaultButtonLook())
				case pkgsReady && len(pkgs) == 0:
					widgets.ButtonExt("No package main found", widgets.ButtonAttrs{Icon: widgets.TypArrowSortedDown, Disabled: true}, widgets.DefaultButtonLook())
				default:
					widgets.MenuButton(widgets.MenuIcon, current, func() {
						// Opt into typeahead (MenuFilterQuery); long package lists are searchable.
						_ = widgets.MenuFilterQuery()
						for _, p := range pkgs {
							p := p
							label := p.Rel
							if !widgets.MenuFilterMatches(label) {
								continue
							}
							if widgets.MenuItem(widgets.NoIcon, label) {
								cfg.Package = p.Rel
								if p.Rel == "." {
									cfg.Package = p.Dir
								}
							}
						}
					})
				}
				if widgets.ButtonExt("", widgets.ButtonAttrs{Icon: widgets.SymRefresh, Disabled: runner.IsBusy()}, widgets.DefaultButtonLook()) {
					invalidatePackages()
					_, _, _ = ensureMullionPackages(wd)
				}
			})
			if pkgsErr != nil && len(pkgs) == 0 {
				native.Label(pkgsErr.Error(), native.FontSize(10), native.TextColor(10, 70, 40, 1))
			}
			native.Label("directories with a .go file containing func main (filterable; approximate).",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		})

		// Identity: row of three columns; every form field uses the same fixed
		// cell size so inputs line up horizontally (long help text must not
		// widen one column).
		pkgDir := packageDirOf(cfg.Package)
		if cfg.IconPath != "" && pkgDir != "" {
			cfg.IconPath = relativizeIconPath(pkgDir, cfg.IconPath)
		}
		const (
			idFieldW float32 = 260
			idFieldH float32 = 72
			idColGap float32 = 10
		)
		// No Clip: TextInput borders sit on the cell edge and would get shaved.
		identityField := func(body func()) {
			native.Container(native.Attrs(native.FixSize(idFieldW, idFieldH), native.Gap(4)), body)
		}

		native.Container(native.Attrs(native.Row, native.Gap(16), native.Expand, native.CrossAlign(native.AlignStart)), func() {
			// Col 0: launcher icon preview
			native.Container(native.Attrs(native.FixSize(128, 128), native.Clip, native.Corners(22),
				native.Background(0, 0, 90, 1), native.BorderWidth(1), native.BorderColor(0, 0, 75, 1), native.Center), func() {
				path := resolveIconPath(pkgDir, cfg.IconPath)
				if path != "" {
					if st, err := os.Stat(path); err == nil && !st.IsDir() {
						native.Image(path, native.Vec2{128, 128})
						return
					}
				}
				native.Label("no icon", native.FontSize(11), native.TextColor(0, 0, 55, 1))
			})

			// Col 1: App ID prefix, App ID
			native.Container(native.Attrs(native.Gap(idColGap)), func() {
				identityField(func() {
					fieldLabel("App ID prefix")
					widgets.TextInput(&cfg.AppIDPrefix)
					native.Label("Defaults to "+defaultAppIDPrefix, native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
				identityField(func() {
					fieldLabel("App ID")
					widgets.TextInput(&cfg.AppID)
					native.Label(fmt.Sprintf("Defaults to <folder>. Full App ID: %s.%s",
						cfg.effectiveAppIDPrefix(), filepath.Base(cfg.Package)),
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
			})

			// Col 2: App name, App icon
			native.Container(native.Attrs(native.Gap(idColGap)), func() {
				identityField(func() {
					fieldLabel("App name")
					widgets.TextInput(&cfg.AppName)
					native.Label("Defaults to folder name.", native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
				identityField(func() {
					fieldLabel("App icon")
					widgets.DirectoryBrowseExt(&cfg.IconPath, widgets.FileBrowserAttrs{
						Files:    true,
						Dirs:     false,
						Title:    "Choose app icon",
						Width:    560,
						Start:    iconBrowseStart(pkgDir, cfg.IconPath),
						MinWidth: idFieldW - 90,
						Exts:     []string{".png", ".jpg", ".jpeg", ".webp", ".gif"},
					})
					native.Label("Relative to package directory",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
			})
		})

		// Actions
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(10)), func() {
			busy := runner.IsBusy()
			runLabel := "Run"
			if busy {
				runLabel = "Running…"
			}
			if widgets.ButtonExt(runLabel, widgets.ButtonAttrs{Accent: widgets.AccentMeadow, Disabled: busy}, widgets.DefaultButtonLook()) {
				go persistAndRun()
			}
			if cfg.Platform == platformAndroid {
				if widgets.ButtonExt("Screencap", widgets.ButtonAttrs{Disabled: busy}, widgets.DefaultButtonLook()) {
					go grabScreencap()
				}
			}
		})
	})

	// Log
	native.Container(native.Attrs(native.Viewport, native.Background(0, 0, 100, 1),
		native.BorderWidth(1), native.BorderColor(0, 0, 80, 1)), func() {
		if runner.Ring().Len() == 0 {
			native.Container(native.Attrs(native.Pad(10)), func() {
				native.Label("build and device output appears here…",
					native.FontSize(12), native.TextColor(0, 0, 60, 1), native.FontStyle(native.StyleItalic))
			})
		} else {
			attrs := native.DefaultTextStyle()
			attrs.FontSize = 11
			attrs.SetFontFamilies(native.Monospace...)
			attrs.TextColor = native.Vec4{0, 0, 15, 1}
			widgets.LogView(runner.Ring(), attrs)
		}
	})
}

func iosTargetPanel() {
	native.Container(native.Attrs(native.Gap(6)), func() {
		fieldLabel("Target")
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(12), native.Wrap), func() {
			widgets.SegmentedControl(&cfg.IOSTarget, func() {
				widgets.SegmentedCell("Device", "device")
				widgets.SegmentedCell("Simulator", "sim")
			})
			if cfg.IOSTarget == "sim" {
				name := cfg.DeviceName
				if name == "" {
					name = "Automatic"
				}
				widgets.MenuButton(widgets.MenuIcon, name, func() {
					_ = widgets.MenuFilterQuery()
					if widgets.MenuFilterMatches("Automatic") && widgets.MenuItem(widgets.NoIcon, "Automatic") {
						cfg.DeviceName = ""
					}
					if len(deviceNames) == 0 {
						widgets.MenuItem(widgets.NoIcon, "(no device types — is Xcode installed?)")
						return
					}
					for _, n := range deviceNames {
						n := n
						if !widgets.MenuFilterMatches(n) {
							continue
						}
						if widgets.MenuItem(widgets.NoIcon, n) {
							cfg.DeviceName = n
						}
					}
				})
				rt := cfg.Runtime
				if rt == "" {
					rt = "Automatic"
				}
				widgets.MenuButton(widgets.MenuIcon, rt, func() {
					_ = widgets.MenuFilterQuery()
					if widgets.MenuFilterMatches("Automatic") && widgets.MenuItem(widgets.NoIcon, "Automatic") {
						cfg.Runtime = ""
					}
					if len(runtimeNames) == 0 {
						widgets.MenuItem(widgets.NoIcon, "(no iOS runtimes installed)")
						return
					}
					for _, n := range runtimeNames {
						n := n
						if !widgets.MenuFilterMatches(n) {
							continue
						}
						if widgets.MenuItem(widgets.NoIcon, n) {
							cfg.Runtime = n
						}
					}
				})
			}
		})
		if cfg.IOSTarget == "sim" {
			native.Label("Automatic → first booted or installed Simulator.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		} else {
			native.Label("Uses the physical iPhone currently connected over USB.",
				native.FontSize(10), native.TextColor(0, 0, 50, 1))
		}
	})

	const teamBlockH float32 = 40
	native.Container(native.Attrs(native.Gap(4), native.MinHeight(teamBlockH), native.MaxHeight(teamBlockH), native.Expand), func() {
		fieldLabel("Apple Team")
		switch {
		case !teamsReady:
			if cfg.TeamID != "" {
				native.Label(cfg.TeamID, native.FontSize(12), native.TextColor(0, 0, 40, 1))
			} else {
				native.Label("Looking up Xcode accounts…", native.FontSize(12), native.TextColor(0, 0, 50, 1))
			}
		case len(teams) == 0:
			widgets.TextInput(&cfg.TeamID)
		case len(teams) == 1:
			cfg.TeamID = teams[0].ID
			native.Label(teamLabel(teams[0]), native.FontSize(12))
		default:
			current := cfg.TeamID
			curLabel := current
			for _, t := range teams {
				if t.ID == current {
					curLabel = teamLabel(t)
					break
				}
			}
			if curLabel == "" {
				curLabel = "Select team…"
			}
			widgets.MenuButton(widgets.MenuIcon, curLabel, func() {
				for _, t := range teams {
					t := t
					if widgets.MenuItem(widgets.NoIcon, teamLabel(t)) {
						cfg.TeamID = t.ID
					}
				}
			})
		}
	})
	if teamsReady && len(teams) == 0 {
		native.Label("No Xcode teams found — paste a Team ID, or sign in via Xcode → Settings → Accounts.",
			native.FontSize(10), native.TextColor(10, 70, 40, 1))
	}
}

func androidDevicePanel(devices []ADBDevice, devsReady bool, devsErr error) {
	native.Container(native.Attrs(native.Gap(6)), func() {
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(8)), func() {
			fieldLabel("Device")
			widgets.Filler(1)
			if widgets.CtrlButton(widgets.NoIcon, "Refresh", !runner.IsBusy()) {
				rescanDevices()
			}
		})
		native.Container(native.Attrs(native.Row, native.CrossMid, native.Gap(12), native.Wrap), func() {
			current := "Select device…"
			if cfg.Serial != "" {
				current = cfg.Serial
				for _, d := range devices {
					if d.Serial == cfg.Serial {
						current = d.Display()
						break
					}
				}
			} else if len(devices) == 1 {
				current = devices[0].Display()
			}
			widgets.MenuButton(widgets.MenuIcon, current, func() {
				_ = widgets.MenuFilterQuery()
				if len(devices) == 0 {
					widgets.MenuItem(widgets.NoIcon, "(no devices — check USB / enable USB debugging)")
					return
				}
				if widgets.MenuFilterMatches("Default (only device)") && widgets.MenuItem(widgets.NoIcon, "Default (only device)") {
					cfg.Serial = ""
				}
				for _, d := range devices {
					d := d
					if !widgets.MenuFilterMatches(d.Display()) {
						continue
					}
					if widgets.MenuItem(widgets.NoIcon, d.Display()) {
						cfg.Serial = d.Serial
					}
				}
			})
			widgets.SegmentedControl(&cfg.Arch, func() {
				widgets.SegmentedCell("arm64", "arm64")
				widgets.SegmentedCell("arm 32-bit", "arm")
			})
		})
		switch {
		case !devsReady:
			native.Label("Scanning adb devices…", native.FontSize(10), native.TextColor(0, 0, 50, 1))
		case devsErr != nil:
			native.Label(devsErr.Error(), native.FontSize(10), native.TextColor(10, 70, 40, 1))
		case len(devices) == 0:
			native.Label("No devices. Plug a phone in with USB debugging on, accept the RSA prompt, then Refresh.",
				native.FontSize(10), native.TextColor(10, 70, 40, 1))
		default:
			for _, d := range devices {
				if d.State == "unauthorized" {
					native.Label("A device is unauthorized — accept the USB-debugging prompt on its screen.",
						native.FontSize(10), native.TextColor(10, 70, 40, 1))
					break
				}
			}
		}
	})
}

func fieldLabel(s string) {
	native.Label(s, native.FontSize(11), native.FontWeight(native.WeightBold), native.TextColor(220, 15, 30, 1))
}

// packageDirOf resolves cfg.Package to an absolute package directory.
func packageDirOf(pkg string) string {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return ""
	}
	if filepath.IsAbs(pkg) {
		return pkg
	}
	return filepath.Join(wd, pkg)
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
	if dir := filepath.Dir(abs); dir != "" && dir != "." {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	if pkgDir != "" {
		return pkgDir
	}
	return wd
}

func wakeUI() {
	native.RequestNextFrame()
}

func persistAndRun() {
	if err := saveConfig(cfg); err != nil {
		runner.appendf("save prefs: %v", err)
	}

	pkg := strings.TrimSpace(cfg.Package)
	if pkg == "" {
		runner.appendf("pick a package first")
		native.RequestNextFrame()
		return
	}
	pkgDir := pkg
	if !filepath.IsAbs(pkgDir) {
		pkgDir = filepath.Join(wd, pkgDir)
	}
	if st, err := os.Stat(pkgDir); err != nil || !st.IsDir() {
		runner.appendf("package path not found: %s", pkgDir)
		native.RequestNextFrame()
		return
	}

	if cfg.Platform == platformIOS && cfg.IOSTarget == "device" && strings.TrimSpace(cfg.TeamID) == "" {
		runner.appendf("Team ID required for device builds (Xcode → Settings → Accounts)")
		native.RequestNextFrame()
		return
	}
	if strings.TrimSpace(cfg.AppName) == "" {
		cfg.AppName = filepath.Base(pkgDir)
	}

	if err := runner.Start(pkgDir, cfg); err != nil {
		runner.appendf("%v", err)
		native.RequestNextFrame()
	}
}

func grabScreencap() {
	dir, err := os.UserCacheDir()
	if err != nil {
		runner.appendf("screencap: %v", err)
		return
	}
	out := filepath.Join(dir, brand.Name, fmt.Sprintf("android-screen-%d.png", os.Getpid()))
	if err := screencapNow(cfg.Serial, out); err != nil {
		runner.appendf("screencap: %v", err)
	} else {
		runner.appendf("screencap: %s", out)
	}
	native.RequestNextFrame()
}
