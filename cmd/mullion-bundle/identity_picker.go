package main

import (
	"runtime"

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
// of codesigning identities has not ended and nothing is pinned.
const identityLoadingLabel = "Loading signing identities…"

// identityChoices decides what an identity picker shows. cur is the pinned
// identity, automatic the label when nothing is pinned, ready whether the
// background load of identities has ended (identsReady), ids every loaded
// identity, and accept which of them this picker offers (nil offers all). It
// returns the button's label, the identities its menu offers after
// "Automatic", and whether the menu can open. Until the load ends the picker
// says it is loading and stays closed: an empty menu then would read as "this
// Mac has no such identity" when the list has only not arrived.
func identityChoices(cur, automatic string, ready bool, ids []string, accept func(string) bool) (label string, offer []string, open bool) {
	label = cur
	if !ready {
		if label == "" {
			label = identityLoadingLabel
		}
		return label, nil, false
	}
	if label == "" {
		label = automatic
	}
	for _, id := range ids {
		if accept == nil || accept(id) {
			offer = append(offer, id)
		}
	}
	return label, offer, true
}

// identityPicker is a codesigning identity menu over identities, pinning the
// choice in *cur ("" is automatic). See identityChoices.
func identityPicker(cur *string, automatic string, accept func(string) bool) {
	label, offer, open := identityChoices(*cur, automatic, identsReady, identities, accept)
	if !open {
		widgets.NextButtonDisabled(true)
	}
	widgets.MenuButton(widgets.MenuIcon, label, func() {
		if widgets.MenuItem(widgets.NoIcon, "Automatic") {
			*cur = ""
		}
		for _, id := range offer {
			if widgets.MenuItem(widgets.NoIcon, id) {
				*cur = id
			}
		}
	})
}
