package main

import (
	"path/filepath"
	"runtime"
	"strings"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

// The signing lists the platform screens offer: Xcode's teams, the keychain's
// codesigning and installer identities, and the Mac App Store provisioning
// profiles. guiMain's background goroutine fills them once at startup through
// loadSigningLists, which writes them only under the frame lock; the platform
// screens read them while drawing, and the ready flags tell a picker whether
// its list has arrived.
var (
	teams               []Team
	teamsReady          bool
	identities          []string // codesigning (app)
	installerIdentities []string // productbuild / pkg
	// Cached Mac App Store profiles (decoded once; menu must not re-scan).
	macProvisionProfiles []ProvisioningProfile
	identsReady          bool
)

// signingLists is one read of the identities and profiles.
type signingLists struct {
	identities          []string
	installerIdentities []string
	profiles            []ProvisioningProfile
}

// signingSource reads the signing lists for loadSigningLists: teams first,
// since the team picker needs nothing else, then the identities and profiles.
type signingSource struct {
	teams func() []Team
	lists func() signingLists
}

// platformSigningSource reads Xcode's teams, the keychain and the profile
// folders on darwin. Elsewhere it lists nothing, and the load only marks the
// lists ready.
func platformSigningSource() signingSource {
	if runtime.GOOS != "darwin" {
		return signingSource{
			teams: func() []Team { return nil },
			lists: func() signingLists { return signingLists{} },
		}
	}
	return signingSource{
		teams: func() []Team {
			t, _ := listXcodeTeams()
			return t
		},
		lists: func() signingLists {
			return signingLists{
				identities:          listCodesignIdentities(),
				installerIdentities: listInstallerIdentities(),
				profiles:            listMacAppStoreProfiles(""),
			}
		},
	}
}

// loadSigningLists is the startup load: it reads src off the frame lock, then
// publishes each read under it. Frames read the lists and their ready flags
// while holding the frame lock, so a list and its flag change together in one
// critical section: a frame sees the loading state or the whole list, never
// the flag without the list. A frame is requested after each publish because
// an idle window draws nothing until asked, and the pickers would keep
// showing the loading state until the next input.
func loadSigningLists(src signingSource) {
	t := src.teams()
	native.WithFrameLock(func() {
		teams, teamsReady = t, true
	})
	native.RequestNextFrame()
	l := src.lists()
	native.WithFrameLock(func() {
		identities = l.identities
		installerIdentities = l.installerIdentities
		macProvisionProfiles = l.profiles
		identsReady = true
	})
	native.RequestNextFrame()
}

// identityLoadingLabel is an identity picker's label while the background load
// of identities has not ended and nothing is pinned.
const identityLoadingLabel = "Loading signing identities…"

// identityPick is one identity picker's fixed part: its access name (drive
// and tests find the picker by it), its label when nothing is pinned, which
// loaded identities it offers (nil offers all) and the last line its menu
// shows when the load found none of them ("" shows nothing).
type identityPick struct {
	name      string
	automatic string
	accept    func(string) bool
	none      string
}

// The identity pickers of the iOS and macOS packaging fields. The first three
// read the codesigning identities, the installer picker the installer ones.
var (
	iosIdentityPick = identityPick{name: "ios-identity", automatic: "Automatic"}

	developerIDIdentityPick = identityPick{
		name:      "developer-id-identity",
		automatic: "Automatic (first Developer ID Application)",
		accept:    func(id string) bool { return strings.Contains(id, "Developer ID Application") },
	}

	appStoreIdentityPick = identityPick{
		name:      "app-store-identity",
		automatic: "Automatic (Mac App Distribution)",
		accept: func(id string) bool {
			return strings.Contains(id, "3rd Party Mac Developer Application") ||
				strings.Contains(id, "Apple Distribution") ||
				strings.Contains(id, "Mac App Distribution")
		},
	}

	installerIdentityPick = identityPick{
		name:      "installer-identity",
		automatic: "Automatic (3rd Party Mac Developer Installer)",
		accept:    isMacAppStoreInstallerIdentity,
		none:      "(none found — create Mac Installer Distribution in Xcode)",
	}
)

// identityMenu is what an identity picker shows in one frame: the button's
// label, the identities its menu offers after "Automatic", whether the menu
// opens, and the last line saying none were found ("" for no line).
type identityMenu struct {
	label string
	offer []string
	open  bool
	none  string
}

// identityChoices decides what picker p shows. cur is the pinned identity,
// ready whether the background load has ended (identsReady), and ids the
// loaded list p reads. Until the load ends the picker says it is loading and
// stays closed, and it says none were found only after the load: an empty
// menu, or that line, before then would read as "this Mac has no such
// identity" when the list has only not arrived.
func identityChoices(cur string, p identityPick, ready bool, ids []string) identityMenu {
	m := identityMenu{label: cur}
	if !ready {
		if m.label == "" {
			m.label = identityLoadingLabel
		}
		return m
	}
	if m.label == "" {
		m.label = p.automatic
	}
	for _, id := range ids {
		if p.accept == nil || p.accept(id) {
			m.offer = append(m.offer, id)
		}
	}
	if len(m.offer) == 0 {
		m.none = p.none
	}
	m.open = true
	return m
}

// identityPicker draws picker p over ids, pinning the choice in *cur ("" is
// automatic); ready is identsReady. See identityChoices.
func identityPicker(cur *string, p identityPick, ready bool, ids []string) {
	m := identityChoices(*cur, p, ready, ids)
	native.NextAccessName(p.name)
	if !m.open {
		widgets.NextButtonDisabled(true)
	}
	widgets.MenuButton(widgets.MenuIcon, m.label, func() {
		if widgets.MenuItem(widgets.NoIcon, "Automatic") {
			*cur = ""
		}
		for _, id := range m.offer {
			if widgets.MenuItem(widgets.NoIcon, id) {
				*cur = id
			}
		}
		if m.none != "" {
			widgets.MenuItem(widgets.NoIcon, m.none)
		}
	})
}

// profileLoadingLabel is the Mac App Store provisioning profile menu's label
// while the background load has not ended and no profile is pinned.
const profileLoadingLabel = "Loading provisioning profiles…"

// profileNoneLine is that menu's last line when the load found no profile.
const profileNoneLine = "(none cached — Browse or restart after Download Manual Profiles)"

// profileMenu is what the provisioning profile menu shows in one frame: the
// button's label, the profiles it offers after "Automatic", whether it opens,
// and the last line saying none were found ("" for no line).
type profileMenu struct {
	label string
	offer []ProvisioningProfile
	open  bool
	none  string
}

// profileChoices decides what the provisioning profile menu shows. cur is the
// pinned profile's path, ready whether the background load has ended
// (identsReady: the profiles are published with the identities), found the
// loaded profiles the menu offers, and label the pinned or automatic label
// once they have loaded (provisionProfileMenuLabel). Until the load ends the
// menu shows the pin's file name or says it is loading, stays closed and says
// nothing about missing profiles. label is not called before then: it caches
// the label it returns, which would otherwise keep the file name and never
// show the pinned profile's name.
func profileChoices(cur string, ready bool, found []ProvisioningProfile, label func(string) string) profileMenu {
	if !ready {
		if cur == "" {
			return profileMenu{label: profileLoadingLabel}
		}
		return profileMenu{label: filepath.Base(cur)}
	}
	m := profileMenu{label: label(cur), offer: found, open: true}
	if len(found) == 0 {
		m.none = profileNoneLine
	}
	return m
}

// provisionProfilePicker draws the Mac App Store provisioning profile menu
// for c, offering the loaded profiles that match bundleID and pinning the
// choice in c.ProvisionProfile ("" is automatic). See profileChoices.
func provisionProfilePicker(c *MacOSConfig, bundleID string) {
	m := profileChoices(strings.TrimSpace(c.ProvisionProfile), identsReady, filterMacProfilesCached(bundleID), provisionProfileMenuLabel)
	native.NextAccessName("provisioning-profile")
	if !m.open {
		widgets.NextButtonDisabled(true)
	}
	widgets.MenuButton(widgets.MenuIcon, m.label, func() {
		if widgets.MenuItem(widgets.NoIcon, "Automatic (from Xcode / known folders)") {
			c.ProvisionProfile = ""
		}
		for _, p := range m.offer {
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
		if m.none != "" {
			widgets.MenuItem(widgets.NoIcon, m.none)
		}
	})
}
