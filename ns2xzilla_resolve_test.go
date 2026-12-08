package main

import (
	"strings"
	"testing"
)

// Live resolution check for the NS2xZilla catalog entry.
// v1.0.2-Stable carried a bare NS2xZilla.nro; v1.0.3-RC1 dropped it
// and ships only an install zip (switch/NS2xZilla-USBRC1/ tree) and a
// -SOURCE zip. The picker must take the install zip (tree install),
// never the source archive; the entry's InstallPath applies only if
// a bare nro returns in a later release.
func TestNS2xZillaResolves(t *testing.T) {
	a := &appEntry{ID: "blueshockz47/NS2xZilla", Kind: "nro", Source: "release", InstallPath: "NS2xZilla/NS2xZilla.nro"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v1.0.3-RC1" {
		t.Fatalf("tag = %q, want %q", tag, "v1.0.3-RC1")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.Source != "zip" {
		t.Fatalf("source = %q, want %q (no bare nro in this release)", a.Source, "zip")
	}
	if strings.Contains(strings.ToLower(a.AssetURL), "source") {
		t.Fatalf("picked the source archive: %q", a.AssetURL)
	}
	if !strings.Contains(a.AssetURL, "NS2xZilla-v1.0.3-USBRC1.zip") {
		t.Fatalf("picked asset URL = %q, want the install zip", a.AssetURL)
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
