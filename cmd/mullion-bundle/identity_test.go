package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bbmumford/mullion/native"
)

// The identity pickers read identities, which a background goroutine fills at
// startup. Until it ends, a picker must say it is loading and stay closed
// rather than offer "Automatic" over a list that has not arrived.
func TestIdentityPickersWaitForTheBackgroundLoad(t *testing.T) {
	devID := func(id string) bool { return strings.Contains(id, "Developer ID Application") }
	ids := []string{"Apple Development: A (1)", "Developer ID Application: B (2)"}

	label, offer, open := identityChoices("", "Automatic", false, nil, devID)
	if label != identityLoadingLabel || open || offer != nil {
		t.Errorf("before the load: label %q, offer %v, open %v; want %q, nothing offered, closed",
			label, offer, open, identityLoadingLabel)
	}
	if label, _, open := identityChoices(ids[1], "Automatic", false, nil, devID); label != ids[1] || open {
		t.Errorf("a pin before the load: label %q, open %v; want the pin, closed", label, open)
	}

	label, offer, open = identityChoices("", "Automatic (first Developer ID Application)", true, ids, devID)
	if label != "Automatic (first Developer ID Application)" || !open || !slices.Equal(offer, ids[1:]) {
		t.Errorf("after the load: label %q, offer %v, open %v; want the automatic label, %v, open",
			label, offer, open, ids[1:])
	}
	if _, offer, _ := identityChoices("", "Automatic", true, ids, nil); !slices.Equal(offer, ids) {
		t.Errorf("a picker that accepts every identity offers %v, want %v", offer, ids)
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
