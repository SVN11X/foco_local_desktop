package limit

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDiscreetModeIsOffByDefaultAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, _ := store.Snapshot(time.Now()); cfg.Discreet {
		t.Fatal("discreet mode must be opt-in")
	}
	for _, want := range []bool{true, false} {
		store.SetDiscreet(want)
		if err := store.Save(); err != nil {
			t.Fatal(err)
		}
		if store, err = Open(path); err != nil {
			t.Fatal(err)
		}
		if cfg, _ := store.Snapshot(time.Now()); cfg.Discreet != want {
			t.Fatalf("Discreet = %v after reload, want %v", cfg.Discreet, want)
		}
	}
}
