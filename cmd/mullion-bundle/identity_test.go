package main

import (
	"slices"
	"testing"
	"time"

	"github.com/bbmumford/mullion/native"
)

// The identity pickers read lists a background goroutine fills at startup.
// Until it ends, a picker must say it is loading and stay closed rather than
// offer "Automatic" over a list that has not arrived.
func TestIdentityPickersWaitForTheBackgroundLoad(t *testing.T) {
	ids := []string{"Apple Development: A (1)", "Developer ID Application: B (2)"}

	m := identityChoices("", developerIDIdentityPick, false, nil)
	if m.label != identityLoadingLabel || m.open || m.offer != nil || m.none != "" {
		t.Errorf("before the load: %+v; want label %q, nothing offered, no none line, closed", m, identityLoadingLabel)
	}
	if m := identityChoices(ids[1], developerIDIdentityPick, false, nil); m.label != ids[1] || m.open {
		t.Errorf("a pin before the load: %+v; want the pin, closed", m)
	}

	m = identityChoices("", developerIDIdentityPick, true, ids)
	if m.label != "Automatic (first Developer ID Application)" || !m.open || !slices.Equal(m.offer, ids[1:]) {
		t.Errorf("after the load: %+v; want the automatic label, %v, open", m, ids[1:])
	}
	if m := identityChoices("", iosIdentityPick, true, ids); !slices.Equal(m.offer, ids) {
		t.Errorf("a picker that accepts every identity offers %v, want %v", m.offer, ids)
	}
}

// The installer picker reads the installer identities and offers only Mac App
// Store ones. Like the others it waits for the load, and only after the load
// does an empty offer say none were found.
func TestInstallerIdentityPickerWaitsForTheLoad(t *testing.T) {
	mas := "3rd Party Mac Developer Installer: D (4)"
	devID := "Developer ID Installer: E (5)"
	none := installerIdentityPick.none

	m := identityChoices("", installerIdentityPick, false, nil)
	if m.label != identityLoadingLabel || m.open || m.offer != nil || m.none != "" {
		t.Errorf("before the load: %+v; want label %q, nothing offered, no none line, closed", m, identityLoadingLabel)
	}
	if m := identityChoices(mas, installerIdentityPick, false, nil); m.label != mas || m.open {
		t.Errorf("a pin before the load: %+v; want the pin, closed", m)
	}
	m = identityChoices("", installerIdentityPick, true, []string{mas, devID})
	if m.label != "Automatic (3rd Party Mac Developer Installer)" || !m.open || !slices.Equal(m.offer, []string{mas}) || m.none != "" {
		t.Errorf("after the load: %+v; want the automatic label, [%s], open, no none line", m, mas)
	}
	if m := identityChoices("", installerIdentityPick, true, nil); !m.open || m.offer != nil || m.none != none {
		t.Errorf("after a load that found no installer identity: %+v; want open with the none line %q", m, none)
	}
	if m := identityChoices("", installerIdentityPick, true, []string{devID}); !m.open || m.offer != nil || m.none != none {
		t.Errorf("after a load that found only %q: %+v; want open with the none line", devID, m)
	}
}

var (
	testTeams = []Team{{ID: "TEAM000001", Name: "Team One"}}
	testLists = signingLists{
		identities: []string{"Apple Development: A (1)", "Developer ID Application: B (2)",
			"3rd Party Mac Developer Application: C (3)"},
		installerIdentities: []string{"3rd Party Mac Developer Installer: D (4)", "Developer ID Installer: E (5)"},
		profiles:            []ProvisioningProfile{{Path: "/nonexistent/one.provisionprofile", Name: "One", BundleID: "com.example.one"}},
	}
)

// resetSigningLists empties the signing lists for a test and puts the
// previous ones back after it.
func resetSigningLists(t *testing.T) {
	t.Helper()
	tm, tr, id, in, pr, ir := teams, teamsReady, identities, installerIdentities, macProvisionProfiles, identsReady
	native.WithFrameLock(func() {
		teams, teamsReady, identities, installerIdentities, macProvisionProfiles, identsReady = nil, false, nil, nil, nil, false
	})
	t.Cleanup(func() {
		native.WithFrameLock(func() {
			teams, teamsReady, identities, installerIdentities, macProvisionProfiles, identsReady = tm, tr, id, in, pr, ir
		})
	})
}

// guiMain runs loadSigningLists on a goroutine while frames draw the platform
// screens that read the lists. The frames here draw the iOS and macOS fields
// (every identity picker, the team picker) while the load publishes, so under
// the race detector, which the release workflow and the gates run, any write
// the load makes off the frame lock is reported.
func TestSigningListsLoadWhileTheFieldsDraw(t *testing.T) {
	resetSigningLists(t)
	ios := IOSConfig{}
	mac := MacOSConfig{ArchARM64: true, SelfDist: true, AppStore: true}
	view := func() {
		iosPackagingFields(&ios)
		macosPackagingFields(&mac)
	}
	release, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		loadSigningLists(signingSource{
			teams: func() []Team { return testTeams },
			lists: func() signingLists { <-release; return testLists },
		})
	}()
	native.RunFrameFn(view)
	close(release)
	// The first frame after the release always draws while the load may be
	// publishing; later ones keep drawing until it ends.
	for loaded := false; !loaded; {
		native.RunFrameFn(view)
		select {
		case <-done:
			loaded = true
		default:
		}
	}
	native.RunFrameFn(view)
	if !teamsReady || !slices.Equal(teams, testTeams) {
		t.Errorf("teams after the load: ready %v, %v; want ready, %v", teamsReady, teams, testTeams)
	}
	if !identsReady || !slices.Equal(identities, testLists.identities) ||
		!slices.Equal(installerIdentities, testLists.installerIdentities) || len(macProvisionProfiles) != 1 {
		t.Errorf("signing lists after the load: ready %v, identities %v, installer %v, %d profiles; want ready and %v, %v, 1",
			identsReady, identities, installerIdentities, len(macProvisionProfiles), testLists.identities, testLists.installerIdentities)
	}
}

// A frame holds the frame lock while it draws, and the signing lists must not
// change under it: the load waits for the lock to publish them. The test takes
// the lock itself once the teams are out, lets the load go on, and watches the
// lists while it holds the lock; a publish that skips the lock shows here
// whether or not the race detector runs.
func TestSigningListsPublishWaitsForTheFrameLock(t *testing.T) {
	resetSigningLists(t)
	release, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		loadSigningLists(signingSource{
			teams: func() []Team { return testTeams },
			lists: func() signingLists { <-release; return testLists },
		})
	}()
	for seen, end := false, time.Now().Add(10*time.Second); !seen; {
		if time.Now().After(end) {
			t.Fatal("the teams were not published within 10s")
		}
		native.RunFrameFn(func() { seen = teamsReady })
	}
	native.WithFrameLock(func() {
		close(release)
		for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
			if identsReady || identities != nil || installerIdentities != nil || macProvisionProfiles != nil {
				t.Error("the load published the signing lists while the frame lock was held")
				return
			}
		}
	})
	<-done
	if !identsReady || !slices.Equal(identities, testLists.identities) {
		t.Errorf("after the lock was let go: ready %v, identities %v; want ready, %v", identsReady, identities, testLists.identities)
	}
}

// The load usually ends while the window sits idle, and an idle window draws
// only when a frame is requested: each publish must request one, or the
// pickers keep showing the loading state until the next input.
func TestSigningListsLoadRequestsAFrameAfterEachPublish(t *testing.T) {
	resetSigningLists(t)
	settle := func() {
		for i := 0; native.FrameRequested(); i++ {
			if i == 50 {
				t.Fatal("empty frames keep requesting frames")
			}
			native.RunFrameFn(func() {})
		}
	}
	settle()
	loadSigningLists(signingSource{
		teams: func() []Team { return testTeams },
		lists: func() signingLists {
			if !native.FrameRequested() {
				t.Error("no frame was requested after the teams were published")
			}
			settle()
			return testLists
		},
	})
	if !native.FrameRequested() {
		t.Error("no frame was requested after the identities were published")
	}
}

// identityPickerNames are the access names of the four identity pickers the
// iOS and macOS fields draw.
var identityPickerNames = []string{"ios-identity", "developer-id-identity", "app-store-identity", "installer-identity"}

// Every identity picker the platform fields draw, the installer's included,
// is closed until the load ends and opens once it has.
func TestIdentityPickersStayClosedUntilTheLoad(t *testing.T) {
	resetSigningLists(t)
	ios := IOSConfig{}
	mac := MacOSConfig{ArchARM64: true, SelfDist: true, AppStore: true}
	view := func() {
		iosPackagingFields(&ios)
		macosPackagingFields(&mac)
	}
	check := func(when string, disabled bool) {
		t.Helper()
		native.RunFrameFn(view)
		for _, name := range identityPickerNames {
			n, ok := native.QueryContainer(name)
			if !ok || n.Role != "menu" {
				t.Errorf("%s: picker %q not drawn as a menu (%+v, found %v)", when, name, n, ok)
				continue
			}
			if n.Disabled != disabled {
				t.Errorf("%s: picker %q disabled %v, want %v", when, name, n.Disabled, disabled)
			}
		}
	}
	check("before the load", true)
	loadSigningLists(signingSource{
		teams: func() []Team { return testTeams },
		lists: func() signingLists { return testLists },
	})
	check("after the load", false)
}

// The provisioning profile menu reads the profiles the same background load
// publishes with the identities. Until it ends the menu must say it is loading
// (or show the pinned file's name), stay closed and not say none were found;
// and it must not ask for the pinned profile's label, which is cached.
func TestProvisioningProfileMenuWaitsForTheLoad(t *testing.T) {
	early := func(string) string {
		t.Error("the label was asked for before the load")
		return ""
	}
	if m := profileChoices("", false, nil, early); m.label != profileLoadingLabel || m.open || m.offer != nil || m.none != "" {
		t.Errorf("before the load: %+v; want label %q, nothing offered, no none line, closed", m, profileLoadingLabel)
	}
	if m := profileChoices("/p/one.provisionprofile", false, nil, early); m.label != "one.provisionprofile" || m.open || m.none != "" {
		t.Errorf("a pin before the load: %+v; want its file name, closed, no none line", m)
	}
	label := func(cur string) string { return "label of " + cur }
	if m := profileChoices("", true, nil, label); m.label != "label of " || !m.open || m.none != profileNoneLine {
		t.Errorf("after a load that found no profile: %+v; want the label, open, the none line", m)
	}
	m := profileChoices("/p/one.provisionprofile", true, testLists.profiles, label)
	if m.label != "label of /p/one.provisionprofile" || !m.open || len(m.offer) != 1 || m.offer[0].Path != testLists.profiles[0].Path || m.none != "" {
		t.Errorf("after the load: %+v; want the pin's label, open, %v offered, no none line", m, testLists.profiles)
	}
}

// A profile pinned before the load is drawn closed until the load ends, and
// once it has, the menu opens and names the profile from the loaded list
// rather than keeping the file name a frame before the load would have cached.
func TestProvisioningProfileMenuNamesAPinLoadedLater(t *testing.T) {
	resetSigningLists(t)
	lp, lc := provisionLabelPath, provisionLabelCache
	provisionLabelPath, provisionLabelCache = "", ""
	t.Cleanup(func() { provisionLabelPath, provisionLabelCache = lp, lc })
	pin := testLists.profiles[0].Path
	mac := MacOSConfig{ArchARM64: true, AppStore: true, ProvisionProfile: pin}
	draw := func(when string, disabled bool) {
		t.Helper()
		native.RunFrameFn(func() { macosPackagingFields(&mac) })
		n, ok := native.QueryContainer("provisioning-profile")
		if !ok || n.Role != "menu" || n.Disabled != disabled {
			t.Errorf("%s: profile menu %+v (found %v); want a menu, disabled %v", when, n, ok, disabled)
		}
	}
	draw("before the load", true)
	loadSigningLists(signingSource{
		teams: func() []Team { return testTeams },
		lists: func() signingLists { return testLists },
	})
	draw("after the load", false)
	if got, want := provisionProfileMenuLabel(pin), "One · one.provisionprofile"; got != want {
		t.Errorf("the pinned profile's label after the load is %q, want %q", got, want)
	}
}
