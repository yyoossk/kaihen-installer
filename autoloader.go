package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// --- Autoloader save (SeanHeuc/civ-autoloader) -------------------------------
//
// The autoloader save carries the CivSwitchFS + kaiHEN autoloader payload:
// once it is installed as XSTRIG.Civ7Save, every "Load Game" runs the FS
// acquisition and the kaiHEN boot on the console itself, with no PC and no
// network. The save is installed through the already-running loader on
// :9026, using the exact protocol of the fork's tools/persist-install.mjs:
//
//   1. send the persist bootstrap (the stock-20261222 build: the
//      CivSwitchFS engine of SeanHeuc/Civ-Autoloader v1.7.0-beta —
//      CivSwitchFS @b14513e, the upstream "Last dance" merge plus the
//      autoloader overlay — built with that tree's own persist build
//      and carrying no fork changes; published as a release asset of
//      the yyoossk/CivSwitchFS fork; downloaded on use, with the zip
//      and the bootstrap inside it both pinned by SHA-256),
//   2. send the pristine save template (downloaded from upstream
//      CivSwitchFS, pinned by size + SHA-256) as base64 chunks of
//      400,000 chars,
//   3. call installFromTemplate() and wait for the completion marker.
//
// The ESP32 firmware of civ-autoloader ships byte-identical artifacts
// (its make_persist_blobs.py reads the same dist/persist outputs), so this
// network install produces the same save the board would.
//
// The SD card files come from SeanHeuc/Civ-Autoloader @c458797e
// (the v1.7.0-beta tag, packages/sdcard/vendor), each pinned by
// SHA-256 and used exactly as published, in the layout its stage.py
// stages. They are the kaiHEN 20261128.1 files, which satisfy the
// v1.7.0-beta minimum (kaiHEN 20261127.1); the engine reads
// /kaihen/bin/bootstrap.bin first and falls back to
// /kaihen/bootstrap.bin, where the staged copy sits.

const (
	autoloaderBootstrapSHA = "73acc7da12959c56d3be372f1c48b3c176d11edcede971414a1ed4e1a0c1d3cc"

	// The persist bundle (persist-bootstrap.js + save template)
	// as published on the yyoossk/CivSwitchFS fork's release page. The
	// whole zip is hash-pinned, and the bootstrap extracted from it is
	// hash-pinned again before use.
	autoloaderImprovedZipURL = "https://github.com/yyoossk/CivSwitchFS/releases/download/stock-20261222/civswitchfs-persist-stock-20261222.zip"
	autoloaderImprovedZipSHA = "00f5bd4d33d43f901a9315fb8ea0597b85f0354de092b4238256115ca792fd63"

	autoloaderTplURL  = "https://raw.githubusercontent.com/SeanHeuc/CivSwitchFS/59a1ea6667944583b2305412472ec319deeee009/persist/save_template.bin"
	autoloaderTplSize = 1159730
	autoloaderTplSHA  = "32fa8a0d6dd0a480d8e541e63ea44c4619bc6f7be4282cfc3cb6a4f6d305dfae"

	autoloaderVendorBase = "https://raw.githubusercontent.com/SeanHeuc/Civ-Autoloader/c458797efe8cae47adf67d494347136dd8b56132/packages/sdcard/vendor/"

	hbmenuSHA = "4217fb0ba9d9f6e742c398f48ab870d8c315ed11f61526b419c2c0fb94234370"
)

// autoloaderSDFile is one SD card file: repo path under vendor/, destination
// path inside the autoloader-sd folder, and the SHA-256 of the file as it
// must finally sit on disk.
type autoloaderSDFile struct {
	src string
	dst string
	sha string
}

var autoloaderSDFiles = []autoloaderSDFile{
	{src: "hbmenu.nro", dst: "hbmenu.nro", sha: hbmenuSHA},
	{src: "bootstrap.bin", dst: filepath.Join("kaihen", "bootstrap.bin"), sha: "5cc07ff55890d0653a826e9038bbedfb28ec9e7213f62380f5eeb3c543c79753"},
	{src: "hen/main", dst: filepath.Join("kaihen", "bin", "hen", "main"), sha: "927d9295eab3274abe6afd23c77ae012babb27331b980483a14a56589fe7e27f"},
	{src: "ro/main", dst: filepath.Join("kaihen", "bin", "ro", "main"), sha: "c364bcfd52a5b0f30aae38d0b7d0cbbe97f3e61eb36a3787ccc29511f7fd2abb"},
	{src: "game/main", dst: filepath.Join("kaihen", "bin", "game", "main"), sha: "b988d45167ac52e1fa777fe71fcde1a21c92d29512f0540c1f7402a3462e161e"},
	{src: "system.json", dst: filepath.Join("kaihen", "system.json"), sha: "5fc4a4963198edd0fadd32a6bbf8185a60bdc2808084723ad1718e3d0dfa77b7"},
	{src: "lib/libEGL.so.1", dst: filepath.Join("kaihen", "lib", "libEGL.so.1"), sha: "02df70d8d7d7a5d150de2fb72455fe04fab0bb2f7451e6606f4da2c31e1e3120"},
	{src: "lib/libGL.so.1", dst: filepath.Join("kaihen", "lib", "libGL.so.1"), sha: "66d8131cdbea276cfd1147a6a9ee7cc6f918bda7249c2b43b5beb3f63b3856ae"},
	{src: "lib/libGLESv2.so.2", dst: filepath.Join("kaihen", "lib", "libGLESv2.so.2"), sha: "a55d9de52f315899143cd5d8c8ff785ac16a31aef68ccc6942c4065264d2bdc2"},
	{src: "lib/libounce.so.1", dst: filepath.Join("kaihen", "lib", "libounce.so.1"), sha: "8b69349df178a1861d782a47aabfc7668cbc32e2f7a0061783e1fe641b94e881"},
	{src: "lib/libouncevk-gl.so.1", dst: filepath.Join("kaihen", "lib", "libouncevk-gl.so.1"), sha: "65b927e5f5117450690f7d7c09ceafa939486ac935a22d79e349028098168f4b"},
	{src: "lib/libouncevk.so.1", dst: filepath.Join("kaihen", "lib", "libouncevk.so.1"), sha: "9bc713564fbcf8b26cb0ff3733996d989b864d519e1c9ac05a3256fc0af664fb"},
	{src: "lib/libstdc++.so.6", dst: filepath.Join("kaihen", "lib", "libstdc++.so.6"), sha: "559276ade71fcec0a6f72304871d8774843448aec1154465132efb3318117c8c"},
	{src: "lib/libvulkan.so.1", dst: filepath.Join("kaihen", "lib", "libvulkan.so.1"), sha: "93f7b556817df5f7b0aa0a32a75aabd923a907714d82b3ae85a12c4f70ca67c0"},
	{src: "ounceshell/ounceshell.nro", dst: filepath.Join("switch", "ounceshell", "ounceshell.nro"), sha: "c757a44dab13e4a4b9fdfa54b9bdae749bd0e62a962ee675e2c379ecc305f01f"},
	{src: "plugins/ftpd.nso", dst: filepath.Join("kaihen", "plugins", "ftpd.nso"), sha: "17e50a96491f4ec49dfc5be3ea05141a106aee6e401c7c6d468da932a3490cee"},
}

func autoloaderSDDir() string { return pathOf("autoloader-sd") }

func fileSHA(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return sha256Hex(raw)
}

// ensureAutoloaderBootstrap returns the improved persist bootstrap,
// downloading it (once, hash-pinned) from the yyoossk/CivSwitchFS fork
// release when no verified copy is cached yet:
// autoloader/persist-bootstrap.js beside the exe.
func ensureAutoloaderBootstrap(log logFn, lang string) ([]byte, error) {
	bsPath := pathOf("autoloader", "persist-bootstrap.js")
	if raw, err := os.ReadFile(bsPath); err == nil && sha256Hex(raw) == autoloaderBootstrapSHA {
		return raw, nil
	}
	log(tr(lang, "alDl"))
	zipRaw, err := httpGet(autoloaderImprovedZipURL)
	if err != nil {
		return nil, errors.New(tr(lang, "dlErr"))
	}
	if sha256Hex(zipRaw) != autoloaderImprovedZipSHA {
		return nil, errors.New(tr(lang, "badContent"))
	}
	zr, err := zip.NewReader(bytes.NewReader(zipRaw), int64(len(zipRaw)))
	if err != nil {
		return nil, errors.New(tr(lang, "badContent"))
	}
	var bs []byte
	for _, f := range zr.File {
		if f.Name != "persist-bootstrap.js" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, errors.New(tr(lang, "badContent"))
		}
		bs, err = io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, errors.New(tr(lang, "badContent"))
		}
	}
	if sha256Hex(bs) != autoloaderBootstrapSHA {
		return nil, errors.New(tr(lang, "alBadHb"))
	}
	if err := os.MkdirAll(filepath.Dir(bsPath), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(bsPath, bs, 0o644); err != nil {
		return nil, err
	}
	return bs, nil
}

// ensureAutoloaderTemplate downloads (once, hash-pinned) the save template
// used by the install protocol: autoloader/save_template.bin beside the exe.
func ensureAutoloaderTemplate(log logFn, lang string) error {
	tplPath := pathOf("autoloader", "save_template.bin")
	if fileSHA(tplPath) == autoloaderTplSHA {
		return nil
	}
	log(tr(lang, "alDl"))
	raw, err := httpGet(autoloaderTplURL)
	if err != nil {
		return errors.New(tr(lang, "dlErr"))
	}
	if len(raw) != autoloaderTplSize || sha256Hex(raw) != autoloaderTplSHA {
		return errors.New(tr(lang, "badContent"))
	}
	if err := os.MkdirAll(filepath.Dir(tplPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tplPath, raw, 0o644); err != nil {
		return err
	}
	return nil
}

// ensureAutoloaderSD downloads (once, hash-pinned) the SD card files
// and stages everything beside the exe in autoloader-sd/<SD layout>.
func ensureAutoloaderSD(log logFn, lang string) error {
	need := false
	for _, f := range autoloaderSDFiles {
		if fileSHA(filepath.Join(autoloaderSDDir(), f.dst)) != f.sha {
			need = true
		}
	}
	if need {
		log(tr(lang, "alDl"))
	}
	for _, f := range autoloaderSDFiles {
		dst := filepath.Join(autoloaderSDDir(), f.dst)
		if fileSHA(dst) == f.sha {
			continue
		}
		raw, err := httpGet(autoloaderVendorBase + f.src)
		if err != nil {
			return errors.New(tr(lang, "dlErr"))
		}
		if sha256Hex(raw) != f.sha {
			return errors.New(tr(lang, "badContent"))
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return err
		}
	}
	log(tr(lang, "alSdReady", autoloaderSDDir()))
	return nil
}

// autoloaderSdPrepare is the /api/autoloaderSd job: prepare the SD card
// files only. No console is involved; the page opens the folder on success.
func autoloaderSdPrepare(ip, lang string, log logFn) error {
	return ensureAutoloaderSD(log, lang)
}

func installFailedLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Installation failed: ") {
			return strings.TrimPrefix(line, "Installation failed: ")
		}
	}
	return ""
}

// autoloaderInstall is the /api/autoloader job: prepare the save template,
// then run the persist-install protocol against the loader on the console.
func autoloaderInstall(ip, lang string, log logFn) error {
	bootstrap, err := ensureAutoloaderBootstrap(log, lang)
	if err != nil {
		return err
	}
	if err := ensureAutoloaderTemplate(log, lang); err != nil {
		return err
	}
	tpl, err := os.ReadFile(pathOf("autoloader", "save_template.bin"))
	if err != nil || sha256Hex(tpl) != autoloaderTplSHA {
		return errors.New(tr(lang, "badContent"))
	}

	out, err := sendCode(ip, string(bootstrap)+"\nlog(\"Installer ready.\");", 120*time.Second)
	if err != nil {
		return errors.New(tr(lang, "connErr"))
	}
	if msg := installFailedLine(out); msg != "" {
		return errors.New(msg)
	}
	if !strings.Contains(out, "Installer ready.") {
		return errors.New(tr(lang, "alNoReady"))
	}

	var rb [16]byte
	if _, err := rand.Read(rb[:]); err != nil {
		return err
	}
	token := hex.EncodeToString(rb[:])
	tokenJSON, _ := json.Marshal(token)

	tplB64 := base64.StdEncoding.EncodeToString(tpl)
	const chunkChars = 400000
	n := (len(tplB64) + chunkChars - 1) / chunkChars
	for i := 0; i < n; i++ {
		part := tplB64[i*chunkChars : min((i+1)*chunkChars, len(tplB64))]
		partJSON, _ := json.Marshal(part)
		marker := fmt.Sprintf("Template %d/%d received.", i+1, n)
		code := fmt.Sprintf("window.__cfsPersistInstaller.stageChunk(%s,%d,%d,%s);log(%q);",
			tokenJSON, i+1, i*chunkChars, partJSON, marker)
		ok := false
		for attempt := 0; attempt < 3 && !ok; attempt++ {
			out, err := sendCode(ip, code, 180*time.Second)
			if err == nil && strings.Contains(out, marker) {
				ok = true
			}
		}
		if !ok {
			return errors.New(tr(lang, "chunkSendErr", i+1, n))
		}
		log(fmt.Sprintf("chunk %d/%d", i+1, n))
	}

	const doneMarker = "Installed. Restart the game, then Load a game."
	final := "(async function(){try{await window.__cfsPersistInstaller.installFromTemplate();" +
		"await log(\"" + doneMarker + "\");}" +
		"catch(error){await log('Installation failed: '+error.message);}" +
		"finally{window.__cfsPersistInstaller.dispose();delete window.__cfsPersistInstaller;}})()"
	out, err = sendCode(ip, final, 300*time.Second)
	if err != nil {
		return errors.New(tr(lang, "applyErr"))
	}
	log(strings.TrimSpace(out))
	if msg := installFailedLine(out); msg != "" {
		return errors.New(msg)
	}
	if !strings.Contains(out, doneMarker) {
		return errors.New(tr(lang, "alNoDone"))
	}
	return nil
}
