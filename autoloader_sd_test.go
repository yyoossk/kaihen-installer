package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Live check of the autoloader SD staging: ensureAutoloaderSD must
// download the pinned kaiHEN 1.0.0 dist zip, stage its sdcard/
// contents (plus the zip-root bootstrap.bin at
// kaihen/bin/bootstrap.bin) into autoloader-sd/, verify every file
// against its pin, and drop the pre-1.0.0 staged leftovers (the
// legacy kaihen/bootstrap.bin fallback copy and the ftpd plugin the
// 1.0.0 set no longer contains).
func TestEnsureAutoloaderSD(t *testing.T) {
	old := exeDir
	exeDir = t.TempDir()
	defer func() { exeDir = old }()

	sd := autoloaderSDDir()
	for _, stale := range autoloaderSDStale {
		p := filepath.Join(sd, stale)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := ensureAutoloaderSD(func(string) {}, "en"); err != nil {
		t.Fatalf("ensureAutoloaderSD: %v", err)
	}
	for _, f := range autoloaderSDFiles {
		if got := fileSHA(filepath.Join(sd, f.dst)); got != f.sha {
			t.Fatalf("staged %s sha = %s, want %s", f.dst, got, f.sha)
		}
	}
	for _, stale := range autoloaderSDStale {
		if _, err := os.Stat(filepath.Join(sd, stale)); !os.IsNotExist(err) {
			t.Fatalf("stale staged file still present: %s", stale)
		}
	}
}
