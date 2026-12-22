package main

import (
	"testing"
)

// Live resolution check for the NS2xZilla catalog entry.
// v1.0.2-Stable carried a bare NS2xZilla.nro; v1.0.3-RC1 dropped it
// and shipped only zips; v1.0.5 carries the bare nro again (byte-
// identical to the one inside its install zip, verified 2026-12-22),
// so the picker takes the bare nro and the entry's InstallPath
// places it in switch/NS2xZilla/.
func TestNS2xZillaResolves(t *testing.T) {
	a := &appEntry{ID: "blueshockz47/NS2xZilla", Kind: "nro", Source: "release", InstallPath: "NS2xZilla/NS2xZilla.nro"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v1.0.5" {
		t.Fatalf("tag = %q, want %q", tag, "v1.0.5")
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

// Unit check: with both an install zip and a source zip on offer, the
// zip fallback skips the source archive regardless of order; a lone
// source-named zip is still taken (previous behavior).
func TestPickNroAssetSkipsSourceZip(t *testing.T) {
	install := relAsset{Name: "app-v1.zip", URL: "https://example.invalid/app-v1.zip"}
	source := relAsset{Name: "app-v1-SOURCE.zip", URL: "https://example.invalid/app-v1-SOURCE.zip"}
	for _, assets := range [][]relAsset{{source, install}, {install, source}} {
		a := &appEntry{ID: "x/y", Kind: "nro", Source: "release"}
		if !pickNroAsset(a, assets) {
			t.Fatalf("no asset picked among: %v", assets)
		}
		if a.AssetURL != install.URL {
			t.Fatalf("picked %q, want the install zip %q", a.AssetURL, install.URL)
		}
	}
	a := &appEntry{ID: "x/y", Kind: "nro", Source: "release"}
	if !pickNroAsset(a, []relAsset{source}) {
		t.Fatalf("lone source zip not picked")
	}
	if a.AssetURL != source.URL {
		t.Fatalf("picked %q, want the lone zip %q", a.AssetURL, source.URL)
	}
}
