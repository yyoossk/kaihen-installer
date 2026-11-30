package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The RetroArch release zip keeps its data in a top-level retroarch/
// folder (assets, cores, info) next to switch/. The tree classifier
// must keep that folder whole: without it the menu has no fonts
// (Japanese garbles) and no cores load. Regression test for the
// 2026-11-18 report.
func TestDownloadNroZipKeepsRetroarchTree(t *testing.T) {
	exeDir = t.TempDir()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"switch/retroarch/retroarch_switch.nro":        "frontend",
		"retroarch/assets/ozone/regular.ttf":           "font-regular",
		"retroarch/assets/ozone/bold.ttf":              "font-bold",
		"retroarch/cores/picodrive_libretro_libnx.nro": "core",
		"retroarch/info/picodrive_libretro.info":       "info",
		"kaihen/plugins/ftpd.nso":                      "plugin",
		"README.txt":                                   "junk",
	}
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	a := &appEntry{ID: "test/ra", Kind: "nro", LatestTag: "v1"}
	if err := downloadNroZipLocked(a, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(appCacheDir(a.ID), "root")
	for rel, want := range map[string]string{
		"switch/retroarch/retroarch_switch.nro":        "frontend",
		"retroarch/assets/ozone/regular.ttf":           "font-regular",
		"retroarch/assets/ozone/bold.ttf":              "font-bold",
		"retroarch/cores/picodrive_libretro_libnx.nro": "core",
		"retroarch/info/picodrive_libretro.info":       "info",
		"kaihen/plugins/ftpd.nso":                      "plugin",
	} {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("missing tree file %s: %v", rel, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s: content %q, want %q", rel, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "README.txt")); !os.IsNotExist(err) {
		t.Errorf("README.txt should have been dropped, stat err = %v", err)
	}
}

// The CivSwitchFS-kaiHEN release zip is an SD-card image: the kaiHEN
// tree sits under sdcard/ and hbmenu.nro sits directly under sdcard/,
// i.e. at the SD root. The classifier must map the sdcard/ paths onto
// the SD root (hbmenu.nro included) and drop the parts that do not
// belong on the card (licenses/, the loose root bootstrap.bin).
func TestDownloadNroZipSdcardImage(t *testing.T) {
	exeDir = t.TempDir()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := []struct{ name, body string }{
		{"licenses/kaiHEN-GPL-2.0.txt", "junk"},
		{"bootstrap.bin", "junk"},
		{"sdcard/kaihen/kaihen-civswitch.json", "json"},
		{"sdcard/kaihen/payload.js", "payload"},
		{"sdcard/kaihen/lib/libounce.so.1", "lib"},
		{"sdcard/kaihen/bin/hen/main", "hen"},
		{"sdcard/hbmenu.nro", "hbmenu"},
		{"sdcard/switch/ounceshell/ounceshell.nro", "shell"},
	}
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	a := &appEntry{ID: "test/fskaihen", Kind: "nro", LatestTag: "v1"}
	if err := downloadNroZipLocked(a, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(appCacheDir(a.ID), "root")
	for rel, want := range map[string]string{
		"hbmenu.nro":                       "hbmenu",
		"kaihen/kaihen-civswitch.json":     "json",
		"kaihen/payload.js":                "payload",
		"kaihen/lib/libounce.so.1":         "lib",
		"kaihen/bin/hen/main":              "hen",
		"switch/ounceshell/ounceshell.nro": "shell",
	} {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("missing tree file %s: %v", rel, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s: content %q, want %q", rel, got, want)
		}
	}
	for _, rel := range []string{"licenses/kaiHEN-GPL-2.0.txt", "bootstrap.bin", "sdcard/hbmenu.nro"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s should not be in the tree, stat err = %v", rel, err)
		}
	}
	if a.AssetName != "hbmenu.nro" {
		t.Errorf("AssetName = %q, want %q", a.AssetName, "hbmenu.nro")
	}
}
