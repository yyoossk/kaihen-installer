package main

import "testing"

// Live resolution check for the VersionForge catalog entry (added
// 2026-12-10 at the user's request): the release carries a bare
// VersionForge.nro next to an icon; the picker must take the bare
// nro, installed at the SD switch/ root as its README specifies.
func TestVersionForgeResolves(t *testing.T) {
	a := &appEntry{ID: "MaxLiebe/VersionForge", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v2.3.0" {
		t.Fatalf("tag = %q, want %q", tag, "v2.3.0")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "VersionForge.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "VersionForge.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}
