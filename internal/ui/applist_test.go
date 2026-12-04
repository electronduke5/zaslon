package ui

import "testing"

func TestSeenAppsRemembered(t *testing.T) {
	t.Setenv("ZASLON_DIR", t.TempDir())
	l := newAppList()
	if _, seen := l.marks(map[string]bool{"cursor": true, "my custom app": true}); !seen["cursor"] || seen["my custom app"] {
		t.Fatalf("seen = %v", seen)
	}
	// A new process (Zaslon restarted) still knows Cursor was here.
	if _, seen := newAppList().marks(nil); !seen["cursor"] {
		t.Fatal("seen apps not kept across restarts")
	}
}
