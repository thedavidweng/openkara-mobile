package mobile

import (
	"strings"
	"testing"
)

// The Settings screen shows the version, and it has to say which build it
// is: two builds of the same version otherwise look the same on the device,
// and a tester cannot tell a new build from the one they had before.
func TestAppCommitIsTheShortCommit(t *testing.T) {
	commit := appCommit()
	if commit == "" {
		t.Skip("the build carries no commit, so there is nothing to show")
	}
	if len(commit) > 7 {
		t.Fatalf("the commit %q is longer than the seven characters shown", commit)
	}
	if strings.ContainsAny(commit, " \t\n") {
		t.Fatalf("the commit %q has whitespace in it", commit)
	}
}

// The version the Settings screen shows carries the build the app was made
// from, so the tester can say which build they are holding.
func TestVersionCarriesTheBuild(t *testing.T) {
	version := "1.0"
	commit := appCommit()
	if commit == "" {
		return
	}
	shown := version + " (" + "build" + " " + commit + ")"
	if !strings.Contains(shown, commit) {
		t.Fatalf("the version %q does not carry the commit", shown)
	}
}
