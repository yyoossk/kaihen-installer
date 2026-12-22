# kaiHEN Installer

A no-install GUI — for **Windows and Android** — that sets up **kaiHEN**, the homebrew enabler by [ouncebrew](https://github.com/ouncebrew), on a Nintendo Switch 2, using **Civilization VII (Switch 1 version, v1.0.0)** as the entry point.

Switch 2 (ファームウェア **23.0.1 ちょうど**) で、シヴィライゼーション7(Switch 1 版 v1.0.0) を入口にして **kaiHEN** を導入するための、インストール不要の GUI です。

**Windows 版と Android 版**があります。

> [!WARNING]
> The console firmware must be **exactly 23.0.1**.
>
> Never accept a system update: newer firmware both overshoots the target and patches the exploit.
>
> kaiHEN is work-in-progress software that grants homebrew full access (including NAND); a malicious homebrew could brick the console.
>
> Use at your own risk.
>
> 本体のファームウェアは **23.0.1 ちょうど**である必要があります。
>
> 本体の更新は絶対にしないでください。
>
> kaiHEN は開発途中のソフトで、自作ソフトにNAND を含む全権限を与えるため、悪意のある自作ソフトを実行すると本体が起動しなくなる恐れがあります。
>
> すべて自己責任で使用してください。

> [!CAUTION]
> **Android version: starting kaiHEN from the phone has not been tested yet.**
>
> The GUI, downloads and homebrew installation from the Android app are verified on real hardware, but the kaiHEN launch itself (the phone runs the launch engine internally) is still unconfirmed.
>
> If it does not work, use the Windows version to start kaiHEN.
>
> **Android 版について: スマホからの kaiHEN 起動はまだ試せていません。**
>
> Android 版の画面表示、ダウンロード、自作ソフトのインストールは実機で確認済みですが、kaiHEN の起動そのもの (スマホ内部で起動エンジンが動きます) は未確認です。
>
> うまくいかない場合は Windows 版で kaiHEN を起動してください。

## What it does / できること

- **Installs kaiHEN in a few clicks** — install the loader save, then start kaiHEN with the bundled CivSwitch Kit engine (retries are automatic).

  On the kaiHEN page you can choose between the **stock** type, used exactly as published, and a **patched** type.

  The stock type is pinned to **20261201.1**, the newest kaiHEN release.

  To update kaiHEN, just update this app and start kaiHEN with the stock type: the new release is downloaded and prepared automatically.

  20261201.1 supports dynamically linked homebrew, and the shared libraries it needs (kaihen/lib) are copied to the SD card automatically when you install homebrew from the catalog.

  In 20261201.1, plugins can get the file-system process handle from kaiHEN (protocol 14), so a plugin can patch the file system through ro:dmnt without kaiHEN itself shipping the patch.

  If another kaiHEN has run since the console was last restarted, restart the console before the first start: LayeredFS is installed only once per boot.

  Known issue in 20261201.1: files with non-ASCII names (Japanese, accents, emoji) do not show in folder listings in OunceShell or over FTP; they can still be opened, downloaded and deleted by name.

  The patched type keeps its own base pin: it overlays switch2-modbridge's ro:dmnt binaries onto kaiHEN **20261117.1**, the release those patches are built against, so it does not follow the stock pin.

  The patched type is what patched-only homebrew such as KaiVesper needs.

  Switching types re-prepares kaiHEN the next time it starts.

  Starting through the autoloader is unchanged and does not use this choice.

  **数クリックで kaiHEN を導入** — ローダーのセーブを入れて、同梱のCivSwitch Kit エンジンで kaiHEN を起動します (リトライは自動)。

  「kaiHENを導入」のページで、公開ファイルをそのまま使う**純正版**と、**パッチ版**を選べます。

  純正版は、最新の kaiHEN **20261201.1** に固定しています。

  kaiHEN をアップデートするには、このアプリを更新して純正版のまま kaiHEN を起動するだけです。新しいリリースは自動でダウンロードして用意します。

  20261201.1 は動的リンクの自作ソフトに対応し、必要な共有ライブラリ (kaihen/lib) は、カタログから自作ソフトをインストールするときに SD カードへ自動でコピーします。

  20261201.1 では、プラグインが kaiHEN からファイルシステムのプロセスハンドルを取得できるようになりました (protocol 14)。プラグイン側から ro:dmnt 経由でファイルシステムにパッチを当てられます。

  前回の起動から別の kaiHEN が動いていた場合は、初回起動の前に本体を再起動してください。LayeredFS は起動ごとに1回だけ入ります。

  20261201.1 の既知の問題: 日本語などの非ASCII文字を含むファイル名は、OunceShell や FTP のフォルダ一覧に出ません。名前を指定すれば開く・ダウンロード・削除はできます。

  パッチ版の土台は別に固定しています。パッチが対応するリリースである kaiHEN **20261117.1** に switch2-modbridge の ro:dmnt バイナリを重ねたもので、純正版のピンには追従しません。

  パッチ版は、KaiVesper などパッチ版専用の自作ソフトに必要です。

  種類を変えると、次に kaiHEN を起動するときに用意し直します。

  オートローダーで起動する場合は従来どおりで、この選択は使いません。
- **Autoloader** — after a one-time setup, kaiHEN starts from **Load Game** alone: no PC, no phone, no Pico, no network.

  Includes the CivSwitchFS payload (stock-20261222) from the companion fork: the engine of upstream Civ-Autoloader v1.7.0-beta.

  The SD files follow upstream Civ-Autoloader v1.7.0-beta, whose bundled kaiHEN files are the 20261128.1 build.

  **オートローダー** — 初回だけ設定すれば、あとは**ゲームをロード**するだけで kaiHEN が起動します (PC・スマホ・Pico・ネットワーク不要)。

  CivSwitchFS のペイロード (stock-20261222) を同梱。上流 Civ-Autoloader v1.7.0-beta のエンジンです。

  SD ファイルは上流 Civ-Autoloader v1.7.0-beta に追随し、同梱の kaiHEN ファイルは 20261128.1 版になりました。
- **Homebrew catalog** — install compatible homebrew to the console over FTP (OunceShell), or send your own `.nro` files and folders.

  The newest release of each app is fetched automatically; if a release ships no files, the newest release that does is used.

  Recently added apps carry a NEW mark, each card links to its GitHub or GitLab page, and the home screen's catalog buttons show how many updates are available.

  A `.zip` file can also be picked or dropped and installs extracted, like a release zip.

  Installs skip any file the SD card already has at the same size, a large download that is interrupted resumes from where it stopped, and the installing dialog has a cancel button.

  **自作ソフトのカタログ** — 対応ソフトを FTP (OunceShell) で本体にインストールできます。

  自分の `.nro` ファイルやフォルダを送ることもできます。

  各ソフトは最新リリースを自動で取得します (ファイルの無いリリースしか無い場合は、ファイルのある一番新しいリリースを使います)。

  最近追加したソフトには NEW の印が付き、各カードから GitHub や GitLab のページへ飛べます。

  ホーム画面のカタログボタンには、更新がある件数が出ます。

  zip ファイルを選んだり落としたりすると、展開して自動でインストールします。

  SD カードに同じサイズのファイルがある場合はアップロードを省略し、大きなダウンロードが途中で切れた場合は取れたところから再開します。

  インストール中のダイアログには中止ボタンがあります。
- **Gallery** — an NXGallery-style album view over FTP (OunceShell or the FTPD plugin): the SD card album as a thumbnail grid; tap an item to view it full-size or play the video, see its details, and download it.

  You can also check multiple items and download them together as one zip file.

  Each item in the grid also has its own download button.

  The view can be filtered to photos only or videos only, and by year and month, and can switch to a list view with name, date and size.

  Captures in internal storage are not reachable over FTP, so only the SD card album is shown.

  There is intentionally no delete: removing an album file over FTP leaves an entry in the console's album that cannot be deleted even on the console itself (its screenshot service fails with error 2206-0023 when the file is missing).
- **Cache** — the home screen shows the total size of the downloaded files kept next to the app (kaiHEN and the homebrew caches) and can clear them.

  Anything cleared is downloaded again when it is next needed.

  **ギャラリー** — FTP (OunceShell または FTPD プラグイン) 経由でNXGallery 風にアルバムを表示します。

  SD カードのアルバムをサムネイル一覧で表示し、タップで拡大表示・動画再生・詳細表示・ダウンロードができます。

  複数にチェックを入れて、まとめて ZIP でダウンロードもできます。

  一覧の1件ずつにもダウンロードボタンがあります。

  写真だけ・動画だけの表示と、年月での絞り込みができます。

  名前・日時・サイズの行で見る一覧表示にも切り替えられます。

  内部ストレージのキャプチャは FTP では見られないため、SD カードのアルバムだけが対象です。

  削除機能はあえて付けていません。

  FTP でファイルを消すと本体のアルバムに項目だけが残り、その項目は本体側でも消せなくなるためです (ファイルが無いと本体の画面写真サービスがエラー 2206-0023 を出します)。
- **キャッシュ** — ホーム画面で、アプリの横に保存されたダウンロード済みファイル (kaiHEN・自作ソフトのキャッシュ) の合計サイズの表示と消去ができます。

  消したものは、必要になったときに自動で取り直します。
- **Update history** — a page in the app shows the update history of kaiHEN itself and of the catalog software and apps (their release history from the publisher), plus this app's own full changelog, newest first, in the display language (English or Japanese).

  **更新履歴** — アプリ内のページで、kaiHEN 本体とカタログのソフト・アプリの更新履歴 (公開元のリリース履歴) と、このアプリ自身の全ての更新履歴を、表示中の言語 (英語または日本語) で新しい順に確認できます。
- **Installed apps and settings** — an Installed page lists the homebrew on the console with its version and update state, and can reinstall everything that has an update in one go.

  A Settings page gathers the language, theme and auto-start settings in one place.

  **インストール済みと設定** — 「インストール済み」ページで、本体に入っている自作ソフトと版、更新の有無を1か所で確認でき、更新があるものをまとめて入れ直せます。

  「設定」ページに、言語・テーマ・自動起動の設定をまとめました。
- **Finding the console, and progress marks** — the prep block's Find the console button scans the local network and offers the addresses that answer like a console, so the IP does not have to be typed.

  The autoloader page's step headings have checkboxes that remember how far you got.

  When starting kaiHEN fails, the failure dialog also shows the end of the engine's log.

  **本体を探す・進み具合の記録** — 準備ブロックの「本体を探す」ボタンで、ネットワーク内を調べて、本体らしいアドレスを候補として出します (IP を手で入れる必要がありません)。

  オートローダーの手順の見出しにはチェックボックスがあり、どこまで終わったかを覚えます。

  kaiHEN の起動に失敗したときは、失敗のダイアログにエンジンのログの最後も表示します。
- **Self-update** — the app checks this repository's releases at startup.

  The update dialog shows the new version's release notes, and the download is split into parallel parts.

  On Windows it replaces itself and restarts (your settings and downloaded files are kept).

  On Android it downloads the new APK and opens the phone's standard installer.

  **自動更新** — 起動時にこのリポジトリの最新リリースを確認します。

  更新の案内には新しい版のリリースノートも表示され、ダウンロードは分割して並列に行われます。

  Windows ではプログラムを入れ替えて自動で再起動します (設定やダウンロード済みのファイルは保持)。

  Android では新しい APK をダウンロードして、スマホ標準のインストール画面を開きます。
- **Network safety helpers** — 90DNS guidance, SWFence router isolation, and an Offline WAN Emulator installer for Raspberry Pi.

  **ネットワークの安全策** — 90DNS の案内、SWFence によるルーター隔離、Raspberry Pi 用 Offline WAN Emulator の導入機能。
- **Pico UF2 included** — ipfix3 loader firmware for Pico 1 / Pico 2, JIS (Japanese) and US layouts.

  **Pico 用 UF2 同梱** — ipfix3 ローダーのファームウェアです(Pico 1 / Pico 2 用、JIS・US 配列)。
- **12 languages** — 日本語 / English / Français / Deutsch / Italiano / Español / Русский / Português / Polski / 한국어 / 简体中文 / 繁體中文.

  **12言語対応**です。

## Homebrew catalog / 自作ソフトカタログ

The catalog is split into two pages by kaiHEN type.

49 apps for stock kaiHEN, installed over FTP into `/switch` (or their own folders where the release requires it):

90DNS Tester / Blacklist Tool / BrewStore / Cemu NX2 / Checkpoint / Chiaki-ng/Akira / Chromium NX / CivSwitchFS-kaiHEN / Dekopon for SW2 / Dolphin NX2 / Eden for SW2 (POC) / Force Internal Speaker / FTPD Plugin / Game Vault / HPAK / KaiCheat / KaiClear / KaiDump / kaiHEN Updater / KaiPlayer / KaiRadio / KaiTube / KaiVideo / Kaizhar / Local Update Tool / melonDS-switch2 / mGBA / Moonlight / Moonlight-Switch / N Launcher / NS2xPCSX-Enhanced / NS2xN64-Enhanced / NS2xZilla / NX2 BreRun / NXGallery / OunceMTP / PKForge / PKForge (silver115) / PKSM / PPSSPP NX2 / Reset Launch Version / RetroArch / SW2NES / SW2PS2 / SW2SNES / SW2Transfer / VersionForge / Vita3K / WinampNX2

A separate page lists the apps for patched kaiHEN: KaiVesper.

カタログは kaiHEN の種類ごとに2ページに分かれています。

純正 kaiHEN 用の49本を、FTP で `/switch` (リリースの指定するフォルダ) にインストールできます。

パッチ版 kaiHEN 用のページには KaiVesper があります。

## Download / ダウンロード

Get the files from the [Releases](https://github.com/yyoossk/kaihen-installer/releases) page.

Releases ページからダウンロードしてください。

### Windows

Download `kaiHEN Installer.zip`, unzip, and run `kaiHEN Installer.exe`.

No installation, and no Python or Node is required.

`kaiHEN Installer.zip` をダウンロードして展開し、`kaiHEN Installer.exe`を実行するだけです。

Python や Node のインストールは不要です。

### Android

Download `kaiHEN-Installer-Android.apk` (Android 8.0 or later) and open it to install (sideload).

The Android app has the same screens and features as the Windows version, plus a dark theme.

Large files are not bundled: kaiHEN and homebrew are downloaded when you use them, exactly like on Windows.

`kaiHEN-Installer-Android.apk` (Android 8.0 以上) をダウンロードして開くとインストールできます (サイドロード)。

画面と機能は Windows 版と同じで、ダークテーマもあります。

大きなファイルは同梱されておらず、kaiHEN や自作ソフトは Windows 版と同じく使うときにダウンロードします。

## Screen guide / 画面紹介

Desktop screenshots are from build 20261117-0327, Japanese (left) and English (right) side by side.

Android screenshots are from build 20261117-2112.

PC 版のスクリーンショットは build 20261117-0327 のもので、日本語 (左)と英語 (右) を横並びにしています。

Android 版は build 20261117-2112 のものです。

### 1. Home / ホーム

The top page.

Pick what you want to do: install kaiHEN, set up the autoloader, or install homebrew.

The homebrew catalog (stock and patched) also opens from the Install kaiHEN page and the Autoloader page.

The build stamp at the top identifies the version (hidden in the Android app).

トップページです。

「kaiHEN を導入」「オートローダー」「自作ソフトをインストール」から選びます。

自作ソフトをインストール (純正用・パッチ版用) は、「kaiHENを導入」と「オートローダー」のページからも開けます。

上部の表示がバージョン (build) です(Android 版では非表示)。

| 日本語 | English |
| --- | --- |
| ![Home (Japanese)](docs/screenshots/02-home.png) | ![Home (English)](docs/screenshots/02-home-en.svg) |

### 2. Install kaiHEN / kaiHEN を導入

The main page, in order: the first-time steps (flash the Pico UF2), the console network settings (90DNS), the in-game autosave setting, the router isolation tools, the connection check, and the two big buttons —**install the loader save**, then **start kaiHEN**.

An optional auto-start watches for the loader and runs everything by itself.

Results are shown in a dialog, and failures say why.

中心のページです。

初回手順 (Pico への UF2 書き込み)、本体のネットワーク設定 (90DNS)、ゲーム内のオートセーブ設定、ルーター隔離ツール、接続確認、そして「ローダーのセーブを入れる」→「kaiHEN を起動」の順に進めます。

自動起動をオンにすると、ローダーを検知して全部自動で実行します。

結果はダイアログで表示され、失敗時は理由も出ます。

| 日本語 | English |
| --- | --- |
| ![Install kaiHEN (Japanese)](docs/screenshots/03-kaihen.png) | ![Install kaiHEN (English)](docs/screenshots/03-kaihen-en.svg) |

### 3. Autoloader / オートローダー

Sets up the autoloader save.

After this one-time setup, starting kaiHEN is just **Load Game** on the console — the save runs everything by itself.

The page explains what each on-screen message means and what to do when a run fails.

The current payload is stock-20261222: the CivSwitchFS engine of upstream Civ-Autoloader v1.7.0-beta, with no fork changes.

オートローダーのセーブを入れるページです。

初回だけ設定すれば、あとは本体で「ゲームをロード」するだけで kaiHEN が起動します (PC・スマホ・Pico・ネットワーク不要)。

画面に出る文言ごとの意味と、失敗したときの対処も書いてあります。

現在のペイロードは stock-20261222 です。
上流 Civ-Autoloader v1.7.0-beta の CivSwitchFS エンジンで、フォーク側の変更はありません。

The autoloader's payload comes from [yyoossk/CivSwitchFS](https://github.com/yyoossk/CivSwitchFS).

The current bootstrap is stock-20261222.

It carries no fork changes: the three fixes this fork used to add are all upstream now.
- **OperateRange packet size** — the cache-invalidate command declares the correct 0x0E words, matching the reference implementation.
- **Dirty file 7 MiB** — reduced from 8 MiB, leaving 1 MiB of headroom under the save-data cap.
- **Installer creates the save folders** — if the console's save data has no saves/Single folder, the autoloader-save installer creates it first instead of failing with `create : 0x202`.

Stage two is faster in this engine: on the upstream test console the successful path dropped from about 35 s to about 14 s.

See the [CivSwitchFS releases](https://github.com/yyoossk/CivSwitchFS/releases) for details.

The fork's earlier improvements (timing learning, the freeze fix, and the retry changes) are not in the current bootstrap.

The first boot of this bootstrap on the test console is still to be confirmed.

オートローダーのペイロードは [yyoossk/CivSwitchFS](https://github.com/yyoossk/CivSwitchFS) のものです。

現在のブートストラップは stock-20261222 です。

フォーク側の変更はありません。このフォークが足していた3点は、いずれも上流に入りました。
- **OperateRange のパケットサイズ** — キャッシュ無効化の命令が、参照実装と一致する正しい 0x0E 語を宣言します。
- **ダーティファイル 7MiB** — 8MiB から縮小し、セーブデータ上限に対して 1MiB の余裕を残します。
- **インストーラーがセーブフォルダを作成** — 本体のセーブデータに saves/Single フォルダが無い場合も、インストーラーが先に作るため「create : 0x202」で失敗しません。

このエンジンでは第2段階が速くなりました。上流のテスト機では成功まで約35秒から約14秒になっています。

詳しくは [CivSwitchFS のリリース](https://github.com/yyoossk/CivSwitchFS/releases) を見てください。

フォークの従来の改良 (タイミング学習、フリーズ修正、リトライ変更) は現在のブートストラップには入っていません。

このブートストラップのテスト機での初回起動は未確認です。

| 日本語 | English |
| --- | --- |
| ![Autoloader (Japanese)](docs/screenshots/04-autoloader.png) | ![Autoloader (English)](docs/screenshots/04-autoloader-en.svg) |

### 4. Install homebrew / 自作ソフトをインストール

Two ways to put homebrew on the console: pick from the catalog list —the app downloads the latest release and sends it to the console over FTP (OunceShell) — or send your own `.nro` files and folders (drag & drop on Windows).

The page's connection check also reports whether OunceShell's FTP server is answering.

自作ソフトを本体に入れるページです。

カタログの一覧から選ぶと、最新版をダウンロードして FTP (OunceShell) で本体へ送ります。

自分の `.nro`ファイルやフォルダを送ることもできます (Windows 版はドラッグ&ドロップ可)。

接続確認では OunceShell の FTP の応答も表示します。

| 日本語 | English |
| --- | --- |
| ![Install homebrew (Japanese)](docs/screenshots/05-homebrew.png) | ![Install homebrew (English)](docs/screenshots/05-homebrew-en.svg) |

### 5. Switch from the IZ launcher / IZランチャーから乗り換え

For consoles that used the older IZ launcher: this page replaces the loader save with the plain one and starts kaiHEN, all on one page.

以前 IZ ランチャーを使っていた本体向けのページです。

ローダーのセーブを素の状態に入れ直して kaiHEN を起動するところまで、このページだけで完結します。

| 日本語 | English |
| --- | --- |
| ![Switch from IZ (Japanese)](docs/screenshots/06-iz-switch.png) | ![Switch from IZ (English)](docs/screenshots/06-iz-switch-en.svg) |

### 6. SWFence (router isolation) / SWFence (ルーターで隔離)

Installs SWFence on an OpenWrt router so the console can talk to your LAN (this tool) but never to the internet — stronger than DNS-based blocking.

OpenWrt ルーターに SWFence を入れ、本体を LAN 内だけに隔離するページです。

DNS で止める方式より確実にインターネットを遮断できます。

| 日本語 | English |
| --- | --- |
| ![SWFence (Japanese)](docs/screenshots/07-swfence.png) | ![SWFence (English)](docs/screenshots/07-swfence-en.svg) |

### 7. Android app / Android 版

The same screens on the phone.

Left: the home page (light theme).

Right: the homebrew page in the dark theme.

The language and theme selectors sit in one row, and the app follows the phone's language on first launch.

スマホでも同じ画面です。

左はホーム (ライトテーマ)、右はダークテーマの自作ソフトのページです。

言語とテーマの選択は横並びで、初回起動時はスマホの言語に合わせます。

| 日本語 | English |
| --- | --- |
| ![Android home (Japanese)](docs/screenshots/09-android-home.svg) | ![Android home (English)](docs/screenshots/09-android-home-en.svg) |
| ![Android homebrew, dark (Japanese)](docs/screenshots/10-android-homebrew.svg) | ![Android homebrew, dark (English)](docs/screenshots/10-android-homebrew-en.svg) |

## Updates / 更新

See [CHANGELOG.md](CHANGELOG.md) for the full update history.

変更履歴は [CHANGELOG.md](CHANGELOG.md) をご覧ください。

At startup the app checks the latest release of this repository.

If a newer build exists, a dialog offers the update:

- **Windows** — the new zip is downloaded, the program and its bundled files are replaced, and the app restarts by itself.

  Files you created (settings, downloaded homebrew, the kaiHEN folder, staged SD files) are **not** deleted.

  The previous program is kept as `kaiHEN Installer.exe.old` until the next launch, so you can undo an update by renaming it back.
- **Android** — the new APK is downloaded inside the app; when the download finishes, the phone's standard install screen opens and you install it there.

  App data is kept, as with any APK update.

  On its first launch, the app asks you to allow installs from this app in the system settings, which Android requires for the in-app update to work.

起動時に、このリポジトリの最新リリースを確認します。

新しい版があるとダイアログが出ます。

- **Windows** — 新しい zip をダウンロードしてプログラムと同梱ファイルを入れ替え、自動で再起動します。

  設定やダウンロード済みのファイル(自作ソフト、kaiHEN フォルダ、用意した SD ファイル) は**消えません**。

  前のプログラムは次回起動まで `kaiHEN Installer.exe.old` として残るので、名前を戻せば更新を取り消せます。
- **Android** — 新しい APK をアプリ内でダウンロードし、完了するとスマホ標準のインストール画面が開くので、そこでインストールします。

  アプリのデータは通常の APK 更新と同じく保持されます。

  初回起動時に、システムの設定でこのアプリからのインストールを許可するよう案内します。アプリ内更新には Android の仕様でこの許可が必要です。

## Requirements / 前提

- Nintendo Switch 2 on firmware **exactly 23.0.1** (never update)
- Civilization VII **Switch 1 version, cartridge v1.0.0** (no game updates)
- A Windows PC, or an Android phone (8.0+), on the same network as the console
- For the first setup: a Raspberry Pi Pico or Pico 2 (not needed afterwards when using the autoloader)
- Recommended: wired LAN (dock) + 90DNS on the console

- Nintendo Switch 2、本体のファームウェアは **23.0.1 ちょうど** (更新禁止)
- シヴィライゼーション7 **Switch 1 版、カード v1.0.0** (ゲームの更新なし)
- 本体と同じネットワークにある Windows PC、または Android スマホ (8.0 以上)
- 初回設定用に Raspberry Pi Pico / Pico 2 (オートローダー使用後は不要)
- 推奨: 有線 LAN (ドック) + 本体に 90DNS

## Build from source / ビルド

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
  -ldflags "-H=windowsgui -X main.buildStamp=$(date +%Y%m%d-%H%M)"
```

The executable expects its runtime files beside it (`loader/`, `assets/`, `pico/`, `apps.json`); the release package contains the full layout.

Most payloads are downloaded at runtime from their original releases with hash verification.

The Android APK packages the same Go server (built for android/arm64) in a thin WebView shell with the launch engine's Node.js runtime bundled.

See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Related projects / 関連プロジェクト

- [yyoossk/CivSwitchFS](https://github.com/yyoossk/CivSwitchFS) — the autoloader payload
- [yyoossk/civ-autoloader](https://github.com/yyoossk/civ-autoloader) —the autoloader set using that payload
- [yyoossk/CivSwitch](https://github.com/yyoossk/CivSwitch) — Pico UF2 with the ipfix3 loader payload and JIS + per-line IME builds
- Upstream: [ouncebrew (kaiHEN)](https://github.com/ouncebrew), [Gezine (CivSwitch)](https://github.com/Gezine/CivSwitch), [SeanHeuc (civ-autoloader)](https://github.com/SeanHeuc/civ-autoloader)

## License / ライセンス

The app code in this repository is MIT (see [LICENSE](LICENSE)).

Third-party components are under their own licenses — see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Credits / クレジット

This software is built on the work of the following people.

このソフトは、次の方々の成果物を使って作られています。

- **ouncebrew** — kaiHEN
- **Gezine** — CivSwitch Remote JS Loader (core.js)
- **YotsuhaMeru** — CivSwitch-JPN fork (JIS keyboard and IME support / 日本語キーボードと IME 対応)
- **mza1010** — CivSwitch Kit (the kaiHEN launch engine / kaiHEN の起動エンジン)
- **SeanHeuc** — CivSwitchFS and civ-autoloader (the autoloader / オートローダー)
- **kurumuz** — ns2jb
- **byizmysh** — SWFence
- **TheNxtBigThing8** — Offline WAN Emulator
- **Node.js** (OpenJS Foundation) — engine runtime (downloaded on first use on Windows; bundled in the Android app) / エンジン用ランタイム (Windows 版は初回起動時にダウンロード、Android 版は同梱)

The homebrew apps in the catalog are the work of their respective authors; see the in-app credits page and each app's release page.

カタログの自作ソフトは各作者の成果物です。

アプリ内のクレジットと各ソフトの配布ページをご覧ください。
