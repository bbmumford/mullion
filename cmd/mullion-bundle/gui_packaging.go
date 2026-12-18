package main

import (
	"path/filepath"
	"strings"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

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
			identityPicker(&c.Identity, iosIdentityPick, identsReady, identities)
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
					identityPicker(&c.Identity, developerIDIdentityPick, identsReady, identities)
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
					identityPicker(&c.AppStoreIdentity, appStoreIdentityPick, identsReady, identities)
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Installer identity for .pkg")
					identityPicker(&c.InstallerIdentity, installerIdentityPick, identsReady, installerIdentities)
					native.Label("Required for Transporter. Uses Mac Installer Distribution.",
						native.FontSize(10), native.TextColor(0, 0, 50, 1))
				})
				native.Container(native.Attrs(native.Gap(3)), func() {
					fieldLabel("Provisioning profile (Mac App Store)")
					provisionProfilePicker(c, editApp.platformBundleID(platformMacOS))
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
