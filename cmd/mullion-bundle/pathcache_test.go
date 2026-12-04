package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The views ask the path cache whether a build's files exist, and the cache
// answers for pathCacheTTL. After the tool's own writes and deletes the next
// answer must be the new state: these tests ask again at once, well inside the
// TTL, so only a dropped cache passes.

func TestDeletingABuildRefreshesThePathCache(t *testing.T) {
	cfg := t.TempDir()
	// saveReleaseLog writes under the user config directory.
	t.Setenv("HOME", cfg)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	saved := releaseLog
	t.Cleanup(func() { releaseLog = saved })

	art := filepath.Join(t.TempDir(), "a.ipa")
	if err := os.WriteFile(art, []byte("ipa"), 0o644); err != nil {
		t.Fatal(err)
	}
	releaseLog = ReleaseLog{Apps: map[string]*AppReleaseRecord{"app1": {History: []ReleaseEntry{
		{Platform: platformIOS, Version: "1.0.0", Build: "1", Path: art, At: "2026-07-02T12:00:00Z"},
	}}}}
	if !fileExists(art) {
		t.Fatal("fixture: the build's file reads as missing before the delete")
	}
	doDeletePlatformBuild("app1", "1.0.0", platformIOS)
	if _, err := os.Stat(art); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture: the build's file was not deleted: %v", err)
	}
	if fileExists(art) {
		t.Error("the path cache still reports a build the tool has just deleted")
	}
}

func TestAFinishedJobRefreshesThePathCache(t *testing.T) {
	out := filepath.Join(t.TempDir(), "App.zip")
	if fileExists(out) {
		t.Fatal("fixture: the artifact exists before the job")
	}
	if err := os.WriteFile(out, []byte("zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	var p Progress
	p.finishOK(out)
	if !fileExists(out) {
		t.Error("the path cache still reports a finished job's artifact as missing")
	}
}

func TestAFailedJobRefreshesThePathCache(t *testing.T) {
	part := filepath.Join(t.TempDir(), "App-partial.zip")
	if fileExists(part) {
		t.Fatal("fixture: the file exists before the job")
	}
	if err := os.WriteFile(part, []byte("zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	var p Progress
	p.failStep(0, errors.New("the build failed"))
	if !fileExists(part) {
		t.Error("the path cache still answers from before a failed job that wrote a file")
	}
}
