package main

import "testing"

// Live resolution check for the NS2xN64-Enhanced catalog entry
// (added 2026-12-12 at the user's request): the release carries an
// install zip and a -Source zip; the picker must take the install
// zip (zip tree: switch/NS2xN64/...), never the source archive.
func TestNS2xN64Resolves(t *testing.T) {
	a := &appEntry{ID: "blueshockz47/NS2xN64-Enhanced", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v1.0.0-Stable" {
		t.Fatalf("tag = %q, want %q", tag, "v1.0.0-Stable")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.Source != "zip" {
		t.Fatalf("picked asset = %q (source %q), want the install zip", a.AssetName, a.Source)
	}
	if a.AssetURL == "" || a.AssetName == "NS2xN64-v1.0.0-Stable-Source.zip" {
		t.Fatalf("picked the source archive: %q", a.AssetName)
	}
}
