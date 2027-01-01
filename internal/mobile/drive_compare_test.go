package mobile

import (
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

func TestRememberedCopyByStableID(t *testing.T) {
	r := filepath.Join(t.TempDir(), "account", "folder")
	a := drive.Candidate{ID: "a", Count: 128, Unique: []string{"One"}}
	b := drive.Candidate{ID: "b", Count: 128, Unique: []string{"Two"}}
	c := comparison{record: r, items: []drive.Candidate{a, b}}
	if c.autoIndex(false) != -1 {
		t.Fatal("preselected")
	}
	c.save(1)
	for _, tc := range []struct {
		items []drive.Candidate
		force bool
		want  int
	}{{[]drive.Candidate{b, a}, false, 0}, {[]drive.Candidate{a, b}, false, 1}, {[]drive.Candidate{a, b}, true, -1}, {[]drive.Candidate{a}, false, -1}, {[]drive.Candidate{b}, false, -1}, {[]drive.Candidate{a, b, {ID: "c"}}, false, -1}, {[]drive.Candidate{a, {ID: "b", Err: drive.ErrUnreadable}}, false, -1}} {
		restart := comparison{record: r, items: tc.items}
		if got := restart.autoIndex(tc.force); got != tc.want {
			t.Fatalf("got %d want %d", got, tc.want)
		}
	}
}
