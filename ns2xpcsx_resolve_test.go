package main

import "testing"

// Live resolution check for the NS2xPCSX-Enhanced catalog entry
// (added 2026-12-11 at the user's request): the release carries an
// install zip and a -SOURCE zip; the picker must take the install
// zip (zip tree: switch/NS2xPCSX/...), never the source archive.
func TestNS2xPCSXResolves(t *testing.T) {
	a := &appEntry{ID: "blueshockz47/NS2xPCSX-Enhanced", Kind: "nro", Source: "release"}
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
	if a.AssetURL == "" || a.AssetName == "NS2xPCSX-v1.0.0-Stable-SOURCE.zip" {
		t.Fatalf("picked the source archive: %q", a.AssetName)
	}
}
