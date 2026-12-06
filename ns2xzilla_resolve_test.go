package main

import (
	"testing"
)

// Live resolution check for the NS2xZilla catalog entry: the
// release carries a bare NS2xZilla.nro, an install zip whose only
// runtime file is the same nro (byte-identical, sha256 verified
// 2026-12-06), a source zip and a checksums file; the picker must
// take the bare nro, and the entry installs it into its own
// folder via InstallPath (switch/NS2xZilla/NS2xZilla.nro).
func TestNS2xZillaResolves(t *testing.T) {
	a := &appEntry{ID: "blueshockz47/NS2xZilla", Kind: "nro", Source: "release", InstallPath: "NS2xZilla/NS2xZilla.nro"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v1.0.2-Stable" {
		t.Fatalf("tag = %q, want %q", tag, "v1.0.2-Stable")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "NS2xZilla.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "NS2xZilla.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
	if got := appInstallRel(a); got != "NS2xZilla/NS2xZilla.nro" {
		t.Fatalf("install rel = %q, want %q", got, "NS2xZilla/NS2xZilla.nro")
	}
}
