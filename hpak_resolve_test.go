package main

import "testing"

// Live resolution check for the HPAK catalog entry (ouncebrew's
// package manager for kaiHEN / Horizon OS, added 2026-11-30 at the
// user's request): the release carries a bare hpak.nro next to an
// icon and a package.json; the picker must take the bare nro.
func TestHPAKResolves(t *testing.T) {
	a := &appEntry{ID: "ouncebrew/hpak", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "1.0.0" {
		t.Fatalf("tag = %q, want %q", tag, "1.0.0")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "hpak.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "hpak.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}
