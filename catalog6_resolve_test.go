package main

import "testing"

// Live resolution checks for the six catalog entries added 2026-12-08
// at the user's request (that day's watch reports: KaiTube, NX2 BreRun,
// KaiClear, kaiHEN Updater, KaiCheat, PKForge (silver115)).

// KaiTube (Sank-kab): the release carries a bare versioned nro next to
// a SHA256SUMS file; the picker must take the bare nro.
func TestKaiTubeResolves(t *testing.T) {
	a := &appEntry{ID: "Sank-kab/KaiTube", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v1.1.0" {
		t.Fatalf("tag = %q, want %q", tag, "v1.1.0")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "KaiTube-1.1.0.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "KaiTube-1.1.0.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}

// NX2 BreRun (byizmysh): the release carries a bare nro, an SD-tree zip
// and a PC-server zip; the picker must take the bare nro, which the
// entry's InstallPath then places in switch/nx2-brerun/.
func TestNX2BreRunResolves(t *testing.T) {
	a := &appEntry{ID: "byizmysh/nx2-brerun", Kind: "nro", Source: "release", InstallPath: "nx2-brerun/nx2-brerun.nro"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v0.99" {
		t.Fatalf("tag = %q, want %q", tag, "v0.99")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "nx2-brerun-v0.99.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "nx2-brerun-v0.99.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
	if got := appInstallRel(a); got != "nx2-brerun/nx2-brerun.nro" {
		t.Fatalf("install rel = %q, want %q", got, "nx2-brerun/nx2-brerun.nro")
	}
}

// KaiClear (Sank-kab): prerelease-only repo; the entry must resolve the
// newest release including prereleases and take the bare nro.
func TestKaiClearResolves(t *testing.T) {
	a := &appEntry{ID: "Sank-kab/KaiClear", Kind: "nro", Source: "release", PreRelease: true}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v0.1.0-beta" {
		t.Fatalf("tag = %q, want %q", tag, "v0.1.0-beta")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "kaiclear.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "kaiclear.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}

// kaiHEN Updater (ouncebrew): the release carries a single bare nro.
func TestKaihenUpdaterResolves(t *testing.T) {
	a := &appEntry{ID: "ouncebrew/kaihen-updater", Kind: "nro", Source: "release"}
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
	if a.AssetName != "kaihen-updater.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "kaihen-updater.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}

// KaiCheat (Bryce4643): the release carries only the manager nro (the
// in-game module is embedded in it); the entry's InstallPath places it
// in switch/kaicheat-manager/, as the README's quick start specifies.
func TestKaiCheatResolves(t *testing.T) {
	a := &appEntry{ID: "Bryce4643/KaiCheat", Kind: "nro", Source: "release", InstallPath: "kaicheat-manager/kaicheat-manager.nro"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v0.6.1" {
		t.Fatalf("tag = %q, want %q", tag, "v0.6.1")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "kaicheat-manager.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "kaicheat-manager.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
	if got := appInstallRel(a); got != "kaicheat-manager/kaicheat-manager.nro" {
		t.Fatalf("install rel = %q, want %q", got, "kaicheat-manager/kaicheat-manager.nro")
	}
}

// PKForge (silver115): a separate implementation from the catalog's
// PKForge (sh00kapic); the release carries a bare PKForge.nro next to a
// demo video; the picker must take the bare nro, installed at the SD
// switch/ root as its README specifies.
func TestPKForgeSilverResolves(t *testing.T) {
	a := &appEntry{ID: "silver115/PKForge-Switch2", Kind: "nro", Source: "release"}
	tag, assets, err := fetchRelease(a)
	if err != nil {
		t.Fatalf("fetchRelease: %v", err)
	}
	if tag != "v0.5.2" {
		t.Fatalf("tag = %q, want %q", tag, "v0.5.2")
	}
	if !pickNroAsset(a, assets) {
		t.Fatalf("no downloadable asset among: %v", assets)
	}
	if a.AssetName != "PKForge.nro" {
		t.Fatalf("picked asset = %q, want %q", a.AssetName, "PKForge.nro")
	}
	if a.Source == "zip" {
		t.Fatalf("picked a zip; want the bare nro")
	}
}
