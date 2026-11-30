package main

import "testing"

// Live resolution check for the CivSwitchFS-kaiHEN catalog entry
// (s8n's kaiHEN package re-ordered for CivSwitchFS, added 2026-11-30
// at the user's request): the release carries a single zip (an
// SD-card image), so the picker must take the zip. The sdcard/
// layout mapping itself is covered by TestDownloadNroZipSdcardImage.
func TestCivSwitchFSKaihenResolves(t *testing.T) {
	a := &appEntry{ID: "s8n/CivSwitchFS-kaiHEN", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "20261128.1" {
		t.Fatalf("tag = %q, want %q", tag, "20261128.1")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.Source != "zip" {
		t.Fatalf("Source = %q, want %q", a.Source, "zip")
	}
}
