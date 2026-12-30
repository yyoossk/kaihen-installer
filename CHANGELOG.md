# Changelog / 更新履歴

All notable changes to kaiHEN Installer, newest first.
Each entry is the GitHub release tag.
kaiHEN Installer の主な変更履歴です (新しい順)。
見出しは GitHub リリースのタグです。

## 20261231-0010

- The autoloader now uses the CivSwitchFS engine of upstream Civ-Autoloader v1.7.8-beta (bootstrap stock-20261230, no fork changes).

- The upstream dirty-file size was retuned to 3 MiB by upstream measurement.

- The autoloader SD files are now the official kaiHEN 1.0.0 files, with bootstrap.bin at /kaihen/bin/bootstrap.bin.

- The stock kaiHEN pin for the normal launch route is now the official kaiHEN 1.0.0 (was 20261201.1).

- The patched type is unchanged: its base stays on kaiHEN 20261117.1 with the switch2-modbridge binaries.

- オートローダーが上流 Civ-Autoloader v1.7.8-beta の CivSwitchFS エンジンを使うようになりました (ブートストラップ stock-20261230、フォーク側の変更はありません)。

- ダーティファイルのサイズは、上流の実測により 3MiB に調整されました。

- オートローダーの SD ファイルが公式 kaiHEN 1.0.0 のファイルになりました。bootstrap.bin は /kaihen/bin/bootstrap.bin に置きます。

- 通常の起動経路の純正 kaiHEN ピンを、公式 kaiHEN 1.0.0 にしました (これまでは 20261201.1)。

- パッチ版は変更ありません。土台は kaiHEN 20261117.1 に switch2-modbridge のバイナリを重ねたままです。

## 20261222-2243

- The autoloader now uses the CivSwitchFS engine of upstream Civ-Autoloader v1.7.0-beta (bootstrap stock-20261222).

- Stage two is faster: on the upstream test console the successful path dropped from about 35 s to about 14 s.

- Boot reliability and cleanup are fixed upstream: the shared Loader session no longer stays Busy after the CodeFS swap, and the save capture uses a dedicated clone of the save filesystem, so the cleanup completes on the primary path.

- The three fixes the fork used to add (OperateRange 0x0E, the 7 MiB dirty file, and the save-folder creation in the installer) are all upstream now, so the bootstrap carries no fork changes.

- The autoloader SD files were updated to the v1.7.0-beta set: the kaiHEN files are now the 20261128.1 build, with the shared libraries, system.json and OunceShell included, and the engine reads /kaihen/bootstrap.bin as the fallback path.

- The kaiHEN pins for the normal launch route are unchanged (stock 20261201.1, patched base 20261117.1).

- オートローダーが上流 Civ-Autoloader v1.7.0-beta の CivSwitchFS エンジンを使うようになりました (ブートストラップ stock-20261222)。

- 第2段階が速くなりました。上流のテスト機では成功まで約35秒から約14秒になっています。

- 起動の信頼性と後片付けも上流で直りました。CodeFS 入れ替え後に共有ローダーセッションが Busy のまま残らなくなり、セーブの取り込みは専用の複製を使うため、後片付けが本筋で完了します。

- フォークが足していた3点 (OperateRange の 0x0E、ダーティファイル 7MiB、インストーラーのセーブフォルダ作成) はいずれも上流に入ったため、ブートストラップにフォーク側の変更はありません。

- オートローダーの SD ファイルを v1.7.0-beta の一式に更新しました。kaiHEN ファイルは 20261128.1 版になり、共有ライブラリ・system.json・OunceShell が加わりました。bootstrap.bin は /kaihen/bootstrap.bin の予備経路で読み込まれます。

- 通常の起動経路の kaiHEN ピンは変更ありません (純正 20261201.1、パッチ版の土台 20261117.1)。

## 20261212-1202

- Added NS2xN64-Enhanced to the homebrew catalog (for stock kaiHEN).

- NS2xN64-Enhanced is a Nintendo 64 emulator for Switch 2.

- The stock catalog now has 49 apps.

- 自作ソフトのカタログに NS2xN64-Enhanced を追加しました (純正 kaiHEN 用)。

- NS2xN64-Enhanced は Switch 2 用の Nintendo 64 エミュレーターです。

- 純正用カタログは49本になりました。

## 20261211-1035

- Added NS2xPCSX-Enhanced to the homebrew catalog (for stock kaiHEN).

- NS2xPCSX-Enhanced is a PlayStation emulator for Switch 2. It needs your own PS1 BIOS dump in /switch/NS2xPCSX/bios/.

- The stock catalog now has 48 apps.

- 自作ソフトのカタログに NS2xPCSX-Enhanced を追加しました (純正 kaiHEN 用)。

- NS2xPCSX-Enhanced は Switch 2 用の PlayStation エミュレーターです。自分の PS1 の BIOS ダンプが /switch/NS2xPCSX/bios/ に必要です。

- 純正用カタログは48本になりました。

## 20261210-1208

- Added VersionForge to the homebrew catalog (for stock kaiHEN).

- VersionForge downgrades an installed game to version 1.0.0: it saves the installed update to the SD card first, and can put the update back later.

- It also clears the "update required" prompt for a game that was downgraded another way.

- The stock catalog now has 47 apps.

- 自作ソフトのカタログに VersionForge を追加しました (純正 kaiHEN 用)。

- VersionForge は、インストール済みのゲームをバージョン 1.0.0 に戻すソフトです。適用中の更新は先に SD カードへ保存され、後で元に戻せます。

- 別の方法で戻したゲームの「更新が必要です」の表示を消すこともできます。

- 純正用カタログは47本になりました。

## 20261208-1116

- Added six apps to the homebrew catalog (for stock kaiHEN): KaiTube, NX2 BreRun, KaiClear, kaiHEN Updater, KaiCheat and PKForge (silver115).

- KaiTube is a YouTube player for Switch 2.

- NX2 BreRun is a launcher that starts Switch 2 NUP backups, and Switch 1 games through LayeredFS, straight from the SD card.

- It is installed to switch/nx2-brerun/nx2-brerun.nro, as its release specifies.

- KaiClear inspects, backs up and clears the console's error reports (erpt).

- kaiHEN Updater updates or reloads kaiHEN without restarting the console.

- KaiCheat applies Atmosphère-format cheats to Switch 1 games, with an in-game menu.

- Its manager app is installed to switch/kaicheat-manager/kaicheat-manager.nro, as its release specifies.

- PKForge (silver115) is a Pokémon save editor, a separate implementation from the catalog's PKForge.

- The stock catalog now has 46 apps.

- Fix: when a release ships both an install zip and a source-code zip, the installer now picks the install zip (NS2xZilla v1.0.3-RC1 ships no bare .nro, so it is installed from its zip).

- 自作ソフトのカタログに6本追加しました (純正 kaiHEN 用)。KaiTube、NX2 BreRun、KaiClear、kaiHEN Updater、KaiCheat、PKForge (silver115) です。

- KaiTube は Switch 2 用の YouTube プレイヤーです。

- NX2 BreRun は、Switch 2 の NUP バックアップと、LayeredFS 経由で Switch 1 のゲームを SD カードから直接起動するランチャーです。

- リリースの指定どおり、switch/nx2-brerun/nx2-brerun.nro にインストールされます。

- KaiClear は、本体のエラーレポート (erpt) の確認・バックアップ・削除ができます。

- kaiHEN Updater は、本体を再起動せずに kaiHEN を更新・再読み込みできます。

- KaiCheat は、Switch 1 のゲームに Atmosphère 形式のチートを適用でき、ゲーム内メニューがあります。

- その管理アプリは、リリースの指定どおり switch/kaicheat-manager/kaicheat-manager.nro にインストールされます。

- PKForge (silver115) はポケモンのセーブエディタで、カタログの PKForge とは別の実装です。

- 純正用カタログは46本になりました。

- 修正: リリースにインストール用 zip とソースコード用 zip の両方がある場合、インストール用 zip を選ぶようになりました (NS2xZilla v1.0.3-RC1 は単体の .nro が無いため、zip からインストールされます)。

## 20261206-2131

- Added NS2xZilla to the homebrew catalog (for stock kaiHEN).

- NS2xZilla is a file manager for Switch 2, forked from OunceShell, with an integrated FTP server and USB file transfers.

- It is installed to switch/NS2xZilla/NS2xZilla.nro, as its release specifies.

- The stock catalog now has 40 apps.

- 自作ソフトのカタログに NS2xZilla を追加しました (純正 kaiHEN 用)。

- NS2xZilla は OunceShell から分かれた Switch 2 用のファイルマネージャーで、FTP サーバーと USB 転送を内蔵しています。

- リリースの指定どおり、switch/NS2xZilla/NS2xZilla.nro にインストールされます。

- 純正用カタログは40本になりました。

## 20261203-0811

- The stock kaiHEN is now 20261201.1, the newest release.

- To update kaiHEN, just update this app and start kaiHEN with the stock type: the new release is downloaded and prepared automatically.

- In 20261201.1, plugins can now get the file-system process handle from kaiHEN (protocol 14), so a plugin can patch the file system through ro:dmnt without kaiHEN itself shipping the patch.

- If another kaiHEN has run since the console was last restarted, restart the console before the first start of 20261201.1: LayeredFS is installed only once per boot.

- The known issue from 20261128.1 remains: files with non-ASCII names do not show in folder listings in OunceShell or over FTP; they can still be opened, downloaded and deleted by name.

- The patched type is unchanged: its base stays on kaiHEN 20261117.1.

- 純正版の kaiHEN を最新の 20261201.1 にしました。

- kaiHEN をアップデートするには、このアプリを更新して純正版のまま kaiHEN を起動するだけです。新しいリリースは自動でダウンロードして用意します。

- 20261201.1 では、プラグインが kaiHEN からファイルシステムのプロセスハンドルを取得できるようになりました (protocol 14)。プラグイン側から ro:dmnt 経由でファイルシステムにパッチを当てられます。

- 前回の起動から別の kaiHEN が動いていた場合は、20261201.1 の初回起動の前に本体を再起動してください。LayeredFS は起動ごとに1回だけ入ります。

- 20261128.1 からの既知の問題はそのままです。日本語などの非ASCII文字を含むファイル名は、OunceShell や FTP のフォルダ一覧に出ません。名前を指定すれば開く・ダウンロード・削除はできます。

- パッチ版は変更ありません。土台は kaiHEN 20261117.1 のままです。

## 20261130-1132

- Two new apps in the homebrew catalog for stock kaiHEN: HPAK and CivSwitchFS-kaiHEN.

- HPAK (by ouncebrew) is a package manager for kaiHEN / Horizon OS.

- It resolves dependencies, reads package repositories and downloads homebrew directly on the console.

- CivSwitchFS-kaiHEN (by s8n) is the official kaiHEN 20261128.1 package re-ordered for CivSwitchFS, payload files included.

- Installing it writes the package's SD card image to the card as-is.

- 純正 kaiHEN 用のカタログに、自作ソフトを2件追加しました (HPAK と CivSwitchFS-kaiHEN)。

- HPAK (ouncebrew 作) は、kaiHEN / Horizon OS 向けのパッケージマネージャーです。

- 依存関係の解決やリポジトリの読み込みができて、本体で直接ダウンロードもできます。

- CivSwitchFS-kaiHEN (s8n 作) は、公式 kaiHEN 20261128.1 を CivSwitchFS 向けに並べ替えたパッケージで、ペイロードのファイルも入っています。

- インストールすると、パッケージの SD カードイメージがそのまま SD に入ります。

## 20261129-1042

- The stock kaiHEN is now 20261128.1, the newest release.

- To update kaiHEN, just update this app and start kaiHEN with the stock type: the new release is downloaded and prepared automatically.

- 20261128.1 fixes a hang when launching a Switch 1 game with R held.

- 20261128.1 adds LayeredFS support for Switch 1 games; their mods go in sdmc:/kaihen/contents/<title ID>/.

- Known issue in 20261128.1: files with non-ASCII names (Japanese, accents, emoji) do not show in folder listings in OunceShell or over FTP; they can still be opened, downloaded and deleted by name.

- The patched type is unchanged: its base stays on kaiHEN 20261117.1.

- 純正版の kaiHEN を最新の 20261128.1 にしました。

- kaiHEN をアップデートするには、このアプリを更新して純正版のまま kaiHEN を起動するだけです。新しいリリースは自動でダウンロードして用意します。

- 20261128.1 では、R を押しながら Switch 1 のゲームを起動したときのハングが直っています。

- 20261128.1 で Switch 1 のゲーム向け LayeredFS に対応しました。Mod は sdmc:/kaihen/contents/<タイトルID>/ に置きます。

- 20261128.1 の既知の問題: 日本語などの非ASCII文字を含むファイル名は、OunceShell や FTP のフォルダ一覧に出ません。名前を指定すれば開く・ダウンロード・削除はできます。

- パッチ版は変更ありません。土台は kaiHEN 20261117.1 のままです。

## 20261128-0420

- All the improvements that were held in reserve are now in.

- Installing homebrew now skips the upload for any file the SD card already has at the same size.

- A large download that is interrupted now resumes from where it stopped, and the self-update download is split into parallel parts as well.

- The installing dialog has a cancel button that stops the download or install.

- A new Installed page lists the homebrew on the console with its version and update state, and can reinstall everything that has an update in one go.

- The catalog marks recently added apps with NEW, links each card to its GitHub or GitLab page, and the home screen's catalog buttons show how many updates are available.

- The prep block's new Find the console button scans the local network and offers the addresses that answer like a console.

- The gallery can filter by type (photos or videos) and by year and month, and can switch to a list view with name, date and size.

- Gallery thumbnail prefetch now covers the first page shown.

- A new Settings page gathers the language, theme and auto-start settings.

- The autoloader page's step headings have checkboxes that remember how far you got.

- When starting kaiHEN fails, the failure dialog now also shows the end of the engine's log.

- A zip file can now be picked or dropped on the catalog page and installs extracted, like a release zip.

- The update dialog now shows the new version's release notes.

- Deleting homebrew from the console now also covers apps installed as a folder tree or to a fixed path.

- The credits now show the component versions (CivSwitch Kit v1.1.0, Node.js v24.22.3), and Python, which is no longer bundled, is not listed anymore.

- 予約していた改良を、すべて入れました。

- 自作ソフトのインストールで、SD カードに同じサイズのファイルがすでにある場合は、そのファイルのアップロードを省略するようになりました。

- 大きなダウンロードが途中で切れた場合は、取れたところから再開するようになりました。自己更新のダウンロードも分割して並列に取るようになりました。

- インストール中のダイアログに、ダウンロードやインストールを途中で止める中止ボタンを付けました。

- 新しい「インストール済み」ページで、本体に入っている自作ソフトと版、更新の有無を1か所で確認でき、更新があるものをまとめて入れ直すこともできます。

- カタログで、最近追加したソフトに NEW の印が付くようになりました。各カードから GitHub や GitLab のページへも飛べます。ホーム画面のカタログボタンには、更新がある件数が出ます。

- 準備ブロックの「本体を探す」ボタンで、ネットワーク内を調べて、本体らしいアドレスを候補として出すようになりました。

- ギャラリーで、写真だけ・動画だけの表示と、年月での絞り込みができるようになりました。名前・日時・サイズの行で見る一覧表示にも切り替えられます。

- ギャラリーのサムネイルの先読みは、最初に表示されるページの分だけになりました。

- 言語・テーマ・自動起動の設定をまとめた「設定」ページを追加しました。

- オートローダーの手順の見出しにチェックボックスが付き、どこまで終わったかを覚えるようになりました。

- kaiHEN の起動に失敗したとき、失敗のダイアログにエンジンのログの最後も表示するようになりました。

- カタログのページで zip ファイルを選んだり落としたりすると、展開して自動でインストールするようになりました。

- 更新の案内のダイアログに、新しい版のリリースノートも表示するようになりました。

- 本体からの削除が、フォルダ構成で入るソフトや、決まった場所に入るソフトにも対応しました。

- クレジットに部品の版 (CivSwitch Kit v1.1.0、Node.js v24.22.3) を表示するようになりました。同梱していない Python の表記は消しました。

## 20261128-0254

- Five more speed and storage improvements.

- The gallery now lists the album's date folders in parallel (up to three at a time), so the album opens sooner.

- kaiHEN itself (about 20 MB) now downloads in parallel parts too, with the same size and hash verification as before.

- The gallery's multi-select ZIP download fetches several files at once instead of one by one.

- When a homebrew app's file name changes between releases, the old cached file is now removed when the new one downloads.

- The launcher engine's bundled developer reports no longer ship with the app (they were never used at runtime).

- 処理とストレージの改良をさらに5件入れました。

- ギャラリーは、アルバムの日付フォルダを最大3つまで並列に読むようになり、一覧が早く出ます。

- kaiHEN 本体 (約20MB) も分割して並列にダウンロードするようになりました。サイズとハッシュの検証は今までどおり行います。

- ギャラリーの複数選択 ZIP ダウンロードは、ファイルを複数同時に取るようになりました。

- 自作ソフトのファイル名が版によって変わったとき、古いキャッシュファイルが残らないよう、新しいものを取るときに消すようにしました。

- 起動エンジンに同梱されていた開発者向けレポート文書は、実行に使われないため配布物から外しました。

## 20261128-0235

- Six speed and storage improvements.

- Large catalog downloads now fetch in parallel parts when the server supports it, with the plain download as the fallback.

- The big emulators and the browser image arrive sooner on a fast connection.

- Installing now probes the OunceShell and plugin FTP servers in parallel, so installs start sooner when only one of them is running.

- The gallery warms its thumbnail cache in the background right after the album list loads.

- Scrolling the grid no longer waits for each thumbnail to be made.

- The home screen gains a cache section.

- It shows how much the downloaded kaiHEN and homebrew files take up, and clears them with one button.

- Anything cleared is downloaded again when it is next needed.

- The launcher engine's per-run log folders are trimmed automatically to the newest five.

- The gallery list already showed 30 photos per page, so it needed no change.

- 処理とストレージの改良を6件入れました。

- カタログの大きなダウンロードは、サーバーが対応している場合に分割して並列に取得するようになりました。

- 対応していない場合は従来どおりのダウンロードに切り替わります。

- 大きなエミュレータやブラウザのイメージが、速い回線で早く届きます。

- インストール時の FTP 接続先 (OunceShell とプラグイン) の判定を並列化し、片方しか動いていないときでもインストールが早く始まります。

- ギャラリーは、一覧を読み込んだ直後にサムネイルを裏側で先に作るようになりました。

- スクロールしたときに、その場でサムネイルを作る待ちがなくなります。

- ホーム画面にキャッシュの項目を追加しました。

- ダウンロードした kaiHEN や自作ソフトがどれだけ場所を取っているかを表示し、ボタン1つで消せます。

- 消したものは、次に使うときに自動で取り直します。

- 起動エンジンの実行ログは、最新5件だけ残して自動で整理するようになりました。

- ギャラリーの一覧はもともと1ページ30枚の分割表示だったため、変更は不要でした。

## 20261128-0212

- Faster catalog, gallery and connection check. The catalog's latest-version checks now run in parallel instead of one by one, so opening the catalog is much quicker. The gallery reuses its FTP connection instead of reconnecting for every thumbnail and file. The connection check now probes the FTP ports, the loader and ping at the same time, so a console that is off is reported sooner.
- カタログ・ギャラリー・接続確認を速くしました。カタログの最新版チェックを1つずつ順番から並列に変えたため、カタログを開くのが大幅に速くなりました。ギャラリーはサムネイルやファイルのたびに FTP をつなぎ直さず、接続を使い回すようになりました。接続確認は FTP・ローダー・ping を同時に行うため、本体の電源が落ちている場合に結果が早く出ます。

## 20261128-0142

- Smaller downloads. The Windows package no longer bundles Node.js (94 MB): it is downloaded once, with hash verification, the first time you start kaiHEN, so the Windows zip drops from about 44 MB to about 9 MB. The Android app no longer carries the Pico UF2 files. On Android, Node.js stays bundled, because Android does not allow running downloaded program code.
- 軽量化しました。Windows 版は Node.js (94MB) の同梱をやめ、kaiHEN の初回起動時にハッシュ検証付きでダウンロードする形にしたため、zip が約44MBから約9MBになりました。Android 版は Pico 用 UF2 を外しました。Android の Node.js は同梱のままです (Android では、ダウンロードしたプログラムコードを実行できない決まりのためです)。

## 20261128-0107

- Correction to the previous build: the homebrew catalog buttons are on the home screen again, too. The catalog now opens from three places: the home screen, the Install kaiHEN page, and the Autoloader page. A catalog page opened from the home screen shows only the Home button, as before.
- 前のビルドの訂正です。カタログのボタンを、ホームにも戻しました。カタログは、ホーム・「kaiHENを導入」・「オートローダー」の3か所から開けます。ホームから開いた場合は、これまで通りホームボタンだけが表示されます。

## 20261128-0057

- The homebrew catalog pages (stock and patched) moved: they are no longer on the home screen, and now open from the Install kaiHEN page and the Autoloader page.
- カタログのページ (自作ソフトをインストール (純正用) と (パッチ版用)) を移動しました。ホームには置かず、「kaiHENを導入」と「オートローダー」の各ページから開く形にしました。

## 20261128-0043

- The top navigation now shows only the Home button on pages opened from the home screen; pages opened from another page show both Back and Home.
- 上のナビゲーションを変更しました。ホームから開いたページではホームボタンだけを表示し、他のページから開いたページでは戻るとホームの両方を表示します。
- The update history page now also shows the update history of the catalog software and apps: pick kaiHEN itself or any catalog app to see its release history (versions, dates, and notes) from the publisher.
- 更新履歴のページで、カタログのソフトとアプリの更新履歴も見られるようにしました。kaiHEN 本体やカタログのアプリを選ぶと、公開元のリリース履歴 (バージョン・日付・説明) が表示されます。

## 20261127-2349

- An update history page was added to the app: the full changelog can be checked in the app, newest first, in the display language (English or Japanese).
- アプリに更新履歴のページを追加しました。全ての更新履歴を、表示中の言語 (英語または日本語) で新しい順にアプリ内で確認できます。

## 20261127-2207

- The stock kaiHEN is now 20261127.1, the newest release, and the patched type keeps its own base pin (kaiHEN 20261117.1) instead of following it.
- To update kaiHEN, just update this app and start kaiHEN with the stock type: the new release is downloaded and prepared automatically.
- When you start 20261127.1 for the first time, restart the console first if an older kaiHEN has run since the last restart (an upstream requirement for this release).
- 20261127.1 brings back support for dynamically linked homebrew, and the shared libraries it needs (kaihen/lib) are now copied to the SD card automatically when you install homebrew from the catalog.
- 純正版の kaiHEN を最新の 20261127.1 にし、パッチ版の土台は追従させず kaiHEN 20261117.1 に別で固定しました。
- kaiHEN をアップデートするには、このアプリを更新して純正版のまま kaiHEN を起動するだけです。新しいリリースは自動でダウンロードして用意します。
- 20261127.1 を初めて起動するときは、前回の再起動後に古い kaiHEN を起動したことがある場合、先に本体を再起動してください (この版の上流の要件です)。
- 20261127.1 で動的リンクの自作ソフトへの対応が戻り、必要な共有ライブラリ (kaihen/lib) を、カタログから自作ソフトをインストールするときに SD カードへ自動でコピーするようにしました。

## 20261127-2153

- N Launcher (by davidkalil10) was added to the stock kaiHEN catalog page, for 38 catalog apps in total.
- N Launcher prepares and launches NUP game backups directly on the console, with no PC conversion step.
- It runs on stock kaiHEN and keeps its saves separate from the console's own saves.
- N Launcher (davidkalil10 作) を純正 kaiHEN 用のカタログページに追加し、カタログは全38本になりました。
- N Launcher は、NUP 形式のゲームバックアップを PC での変換なしに本体だけで準備・起動するローダーです。
- 純正 kaiHEN で動き、セーブは本体のセーブとは別に保持されます。

## 20261127-1744

- On Android, the app now asks for the install permission its self-update needs the first time it starts, instead of when an update is found.
- The prompt explains why the permission is needed and opens the system settings; it appears only once.
- If the permission is skipped, the update flow still opens the same settings screen when an update actually runs.
- No other changes.
- Android 版で、自動更新に必要なインストール許可を、更新が見つかったときではなく初回起動時に求めるようにしました。
- 許可がなぜ必要かを説明してからシステムの設定を開く案内を、初回に1回だけ出します。
- 許可しなかった場合も、実際に更新するときに従来どおり同じ設定画面を開きます。
- 他の変更はありません。

## 20261127-1715

- The kaiHEN page now lets you choose the kaiHEN type: stock or patched.
- The patched type is the stock kaiHEN 20261117.1 with switch2-modbridge's ro:dmnt binaries overlaid, each file verified against a pinned hash.
- The kaiHEN pin moved from 20261123 to 20261117.1, because upstream deleted the 20261123 release and 20261117.1 is the newest release that still exists.
- Switching types re-prepares kaiHEN the next time it starts; starting through the autoloader is unchanged.
- The homebrew catalog is split into two pages: 36 apps for stock kaiHEN, and a new page for patched kaiHEN.
- KaiVesper (by Sank-kab) was added to the patched page, for 37 catalog apps in total.
- KaiVesper loads unencrypted ExeFS/RomFS game dumps through a host title on the console, with hot-swapping between games and per-game save isolation; it needs the patched kaiHEN.
- 「kaiHENを導入」のページで、kaiHEN の種類 (純正版 / パッチ版) を選べるようにしました。
- パッチ版は、純正の kaiHEN 20261117.1 に switch2-modbridge の ro:dmnt バイナリを重ねたもので、各ファイルは固定したハッシュで検証します。
- kaiHEN のピンを 20261123 から 20261117.1 に移しました。20261123 は上流で削除され、現存する最新は 20261117.1 のためです。
- 種類を変えると、次に kaiHEN を起動するときに用意し直します。オートローダーで起動する場合は従来どおりです。
- 自作ソフトのカタログを2ページに分けました。純正 kaiHEN 用の36本と、パッチ版 kaiHEN 用の新しいページです。
- パッチ版のページに KaiVesper (Sank-kab 作) を追加し、カタログは全37本になりました。
- KaiVesper は、暗号化されていない ExeFS/RomFS のゲームダンプを本体上のホストタイトル経由で起動するソフトで、ゲームのホットスワップとゲームごとのセーブ分離に対応します。パッチ版 kaiHEN が必要です。

## 20261126-1427

- One app was added to the homebrew catalog, for 36 apps in total.
- Local Update Tool (by AlexTech01) lets a kaiHEN console install game updates sent from another console through "Match Version with Local Users" that would normally be rejected.
- The catalog installs it as /switch/local-update-tool/local-update-tool.nro, the layout its release asks for.
- The catalog picks up the newest upstream releases automatically at install time; SW2PS2 has now graduated to the stable v1.2.0.
- The kaiHEN pin (20261123) and the autoloader bootstrap pin (stock-20261125b) are unchanged.
- 自作ソフトのカタログに1本を追加し、全36本になりました。
- Local Update Tool (AlexTech01 作) は、他の本体から「近くのユーザーとバージョンを合わせる」で送られてきたゲーム更新のうち、通常は拒否されるものを kaiHEN 搭載の本体へインストールできるツールです。
- カタログからは、リリースの指定どおり /switch/local-update-tool/local-update-tool.nro にインストールします。
- カタログはインストール時に上流の最新版を自動で取得します。SW2PS2 は安定版 v1.2.0 になりました。
- kaiHEN のピン (20261123) とオートローダーのブートストラップのピン (stock-20261125b) は変更ありません。

## 20261125-1146

- Updated the pinned kaiHEN to 20261123, the first release with dynamically linked homebrew.
- The distribution layout changed (the SD tree now sits under sdcard/), so the installer places the files its launch engine expects and copies the shared libraries (kaihen/lib) to the SD card over FTP during catalog installs.
- Statically linked homebrew runs as before.
- Upstream still marks 20261123 as a work in progress, and launching it through this installer is not yet verified on real hardware; if it does not start, reinstall the previous build (20261125-0259), which downloads kaiHEN 20261117.1 again automatically.
- SW2PS2 now tracks the newest release overall, including the experimental prereleases (currently v1.1.0-experimental.2), instead of only the newest stable.
- KaiPlayer v1.6.0, KaiRadio v1.6.0, KaiVideo v1.17.0 and PKForge v0.7.5 are the newest upstream releases; the catalog picks them up automatically at install time.
- kaiHEN のピンを、動的リンクの自作ソフトに対応した初のリリース 20261123 に更新しました。
- 配布レイアウトが変わった (SD ツリーが sdcard/ 配下になった) ため、インストーラーが起動エンジン向けのファイルを配置し、共有ライブラリ (kaihen/lib) はカタログのインストール時に FTP で SD カードへコピーします。
- 静的リンクの自作ソフトは従来通り動きます。
- 上流では 20261123 はまだ WIP 扱いで、このインストーラー経由での起動は実機未検証です。起動しない場合は前のビルド (20261125-0259) を入れ直してください。kaiHEN 20261117.1 を自動で取り直します。
- SW2PS2 は安定版だけでなく実験版プレリリースも含めた最新版 (現在 v1.1.0-experimental.2) を取るようになりました。
- KaiPlayer v1.6.0、KaiRadio v1.6.0、KaiVideo v1.17.0、PKForge v0.7.5 が上流の最新版です。カタログはインストール時に自動で取得します。

## 20261125-0259

- Fixed a bug that made zip-format catalog apps fail to install after an app restart, ending with "Cannot read the payload file".
- The startup refresh of catalog definitions overwrote the resolved format (zip) with the seed value, so a downloaded SD zip was mistaken for a bare .nro file.
- Every zip-format app was affected, including WinampNX2, RetroArch, the FTPD Plugin, melonDS-switch2 and Reset Launch Version.
- The catalog is unchanged at 35 apps, and the autoloader bootstrap pin is unchanged (stock-20261125b).
- zip 形式のカタログソフトが、アプリの再起動後にインストールできず「ペイロードファイルが読めません」と失敗する不具合を修正しました。
- 起動時のカタログ定義の更新が、解決済みの形式 (zip) を初期値で上書きしてしまい、ダウンロードした SD zip を .nro ファイルと誤認していました。
- WinampNX2、RetroArch、FTPD プラグイン、melonDS-switch2、Reset Launch Version など、zip 形式の全ソフトが対象でした。
- カタログは全35本のまま変更ありません。オートローダーのブートストラップのピンも変更ありません (stock-20261125b)。

## 20261125-0244

- Three apps were added to the homebrew catalog, for 35 apps in total.
- melonDS-switch2 (by ac1dburnz) is an experimental Nintendo DS emulator port, a prerelease build that runs on the interpreter, so performance is limited.
- PKForge (by sh00kapic) is an offline Pokémon save editor; the catalog installs the AIO edition as /switch/PKForge/PKForge.nro, the layout its release asks for.
- Reset Launch Version (by cainan) resets a title's launch version to 1.0.0, so the lowest version on the cartridge can run again after a newer version was used.
- It does not install or remove updates, and it does not change save data.
- The autoloader bootstrap pin is unchanged (stock-20261125b).
- 自作ソフトのカタログに3本を追加し、全35本になりました。
- melonDS-switch2 (ac1dburnz 作) はニンテンドーDS エミュレータの実験的な移植で、プレリリース版です。インタプリタ動作のため性能には制限があります。
- PKForge (sh00kapic 作) はオフラインで使えるポケモンのセーブエディタです。カタログからは AIO 版を、リリースの指定どおり /switch/PKForge/PKForge.nro にインストールします。
- Reset Launch Version (cainan 作) はタイトルの起動バージョンを 1.0.0 にリセットし、新しいバージョンを使った後でもカードリッジの一番古いバージョンを再び起動できるようにします。
- アップデートのインストールや削除は行わず、セーブデータも変更しません。
- オートローダーのブートストラップのピンは変更ありません (stock-20261125b)。

## 20261125-0147

- Documentation correction: the README now lists only the three fixes that are actually in the current bootstrap (stock-20261125b).
- The earlier improvement list (timing learning and the others) was removed from the README, because those changes are not in the current release.
- The fork READMEs (CivSwitchFS, civ-autoloader) were rewritten the same way.
- Nothing else changes from build 20261125-0111: the bootstrap pin is the same stock-20261125b.
- 説明文の訂正です。README に載せるのは、現在のブートストラップ (stock-20261125b) に実際に入っている3点の修正だけにしました。
- 以前の改良一覧 (タイミング学習など) は、現在のリリースに入っていないため README から外しました。
- フォークの README (CivSwitchFS、civ-autoloader) も同じように書き直しました。
- それ以外は build 20261125-0111 から変更ありません。ブートストラップのピンは同じ stock-20261125b です。

## 20261125-0111

- The autoloader bootstrap is now stock-20261125b as the standard configuration (the same pin as build 20261125-0046).
- On the test console it booted on the first try, where every improved payload stopped at the first step.
- The fork's improvements 1 to 5 (timing learning, the freeze fix, and the retry changes) are not in the current bootstrap.
- Which of them breaks the first step is still under investigation.
- This build only updates the documentation to match the current configuration.
- Nothing else changes from build 20261125-0046.
- オートローダーのブートストラップが、正式な構成として stock-20261125b になりました (ピンは build 20261125-0046 と同じです)。
- テスト機では、改良版ペイロードが全て最初の段階で止まる中、これだけが一発で起動しました。
- フォークの改良1〜5 (タイミング学習、フリーズ修正、リトライ変更) は現在のブートストラップには入っていません。
- そのどれが最初の段階を止めているかは調査中です。
- この build は、現在の構成に合わせて説明文を更新しただけです。
- それ以外は build 20261125-0046 から変更ありません。

## 20261125-0046

- Diagnostic build: the autoloader now installs the stock-20261125b bootstrap.
- That is the stock upstream payload plus only the two changes improved-20261124 added: the OperateRange packet size (0x0E words) and the 7 MiB dirty file.
- Still no timing learning and no freeze fix.
- This is the next step of the diagnosis ladder: after this, the fallbacks are the plain stock payload (build 20261125-0040) and then improved-20261117b (build 20261125-0030).
- Nothing else changes from build 20261125-0040.
- 切り分け用の build です。オートローダーが stock-20261125b のブートストラップを入れるようになりました。
- 純正ペイロードに、improved-20261124 で追加した2点 (OperateRange のパケットサイズ 0x0E 語と、ダーティファイル 7MiB) だけを足したものです。
- タイミング学習とフリーズ修正は入っていません。
- 切り分けの梯子の次の一手です。だめな場合の戻し先は、純正ペイロード (build 20261125-0040)、次に improved-20261117b (build 20261125-0030) です。
- それ以外は build 20261125-0040 から変更ありません。

## 20261125-0040

- Diagnostic build: the autoloader now installs the stock-20261125 bootstrap.
- That is the completely stock upstream CivSwitchFS payload, with none of the fork's improvements (no timing learning, no freeze fix).
- Only its save installer adds the save-folder creation.
- On the test console, the improved-20261117 payload failed at the first boot step in exactly the same way as improved-20261124, so the cause is not the recent payload changes.
- This build checks whether the stock payload behaves the same on that console.
- It is a test build, not a recommended configuration.
- Nothing else changes from build 20261125-0030.
- 切り分け用の build です。オートローダーが stock-20261125 のブートストラップを入れるようになりました。
- 中身は完全に純正の upstream CivSwitchFS ペイロードで、このフォークの改良は一切入っていません (タイミング学習なし、フリーズ修正なし)。
- セーブのインストーラーだけフォルダ作成を追加しています。
- テスト機では improved-20261117 のペイロードも improved-20261124 と全く同じく起動の最初の段階で失敗したため、原因は最近のペイロード変更ではありません。
- この build は、純正ペイロードでも同じ本体で同じ失敗になるかを確認するためのものです。
- テスト用であり、常用を勧める構成ではありません。
- それ以外は build 20261125-0030 から変更ありません。

## 20261125-0030

- The autoloader now installs the improved-20261117b bootstrap.
- Its Load Game payload is byte-identical to improved-20261117 (timing learning + freeze fix).
- Its save installer creates the save:/saves and save:/saves/Single folders first when they are missing, like improved-20261124b.
- Build 20261125-0000 could not install the plain improved-20261117 bootstrap on consoles whose save data has no saves/Single folder ("create : 0x202").
- Nothing else changes from build 20261125-0000.
- オートローダーが improved-20261117b のブートストラップを入れるようになりました。
- 「ゲームをロード」で動くペイロードは improved-20261117 とバイト単位で同一です (タイミング学習+フリーズ修正)。
- セーブのインストーラーは、improved-20261124b と同様に、フォルダが無い場合に save:/saves と save:/saves/Single を先に作ります。
- build 20261125-0000 は、saves/Single フォルダが無い本体では素の improved-20261117 を入れられませんでした (「create : 0x202」)。
- それ以外は build 20261125-0000 から変更ありません。

## 20261125-0000

- This build rolls the autoloader bootstrap back to improved-20261117 (timing learning + freeze fix).
- On a real console, the improved-20261124 payload stopped immediately at the first step of every boot ("Could not open the required file systems."), before the timing race even started.
- The cause is still under investigation.
- The retry improvements, the OperateRange packet fix, the 7 MiB dirty file, and the installer's save-folder creation are not in the bootstrap this build installs.
- Nothing else changes from build 20261124-2314.
- オートローダーのブートストラップを improved-20261117 (タイミング学習+フリーズ修正) に戻しました。
- improved-20261124 のペイロードは、実機で毎回起動直後の最初の段階で止まってしまいました (「Could not open the required file systems.」で、タイミングの抽選が始まる前です)。
- 原因は調査中です。
- リトライ改良・OperateRange のパケット修正・ダーティファイル 7MiB・インストーラーのセーブフォルダ作成は、この build が入れるブートストラップには含まれません。
- それ以外は build 20261124-2314 から変更ありません。

## 20261124-2314

- Fixed the autoloader save install failing with "create : 0x202" when the console's save data has no saves/Single folder.
- The autoloader now installs the improved-20261124b bootstrap, whose installer creates the save folders first when they are missing.
- The payload that runs at Load Game is unchanged from improved-20261124.
- While the autoloader save installs, an "Installing…" dialog is now shown until the result appears.
- To use it, reinstall the autoloader save once from the autoloader page.
- Reinstalling resets the timing learning record.
- 本体のセーブデータに saves/Single フォルダが無い場合に、オートローダーセーブのインストールが「create : 0x202」で失敗する問題を直しました。
- オートローダーが improved-20261124b のブートストラップを入れるようになりました。
- そのインストーラーは、フォルダが不足している場合に先に作成します。
- 「ゲームをロード」で動くペイロード自体は improved-20261124 から変更ありません。
- オートローダーセーブを入れている間、結果が出るまで「インストール中…」のダイアログを表示するようになりました。
- 使うには、オートローダーのページからセーブを1回入れ直してください。
- 入れ直すとタイミング学習の記録は初期化されます。

## 20261124-2144

- The autoloader now installs the improved-20261124 bootstrap.
- Its cache-invalidate commands (OperateRange) now declare the correct packet size, 0x0E words instead of 0x0C.
- The old value caused no observed failure, but the new one matches the reference implementation.
- Its dirty file is now 7 MiB instead of 8 MiB, leaving 1 MiB of headroom under the save-data cap.
- To use it, reinstall the autoloader save once from the autoloader page.
- Reinstalling resets the timing learning record.
- オートローダーが improved-20261124 のブートストラップを入れるようになりました。
- キャッシュ無効化の命令 (OperateRange) のパケットサイズが、正しい 0x0E 語になりました (従来は 0x0C 語)。
- 古い値でも失敗した形跡はありませんが、参照実装と一致するようになりました。
- ダーティファイルが 8MiB から 7MiB になり、セーブデータ上限に対して 1MiB の余裕ができました。
- 使うには、オートローダーのページからセーブを1回入れ直してください。
- 入れ直すとタイミング学習の記録は初期化されます。

## 20261123-2229

- Fixed the explanation at the top of the homebrew install page not breaking lines at sentence ends.
- The text is re-set every time the page opens, and that re-set skipped the line-break processing.
- 自作ソフトをインストールのページ上部の説明文が、文ごとに改行されていなかったのを直しました。
- ページを開くたびに文章を貼り直す作りで、その貼り直しで改行処理が抜けていました。

## 20261123-2221

- Each item in the gallery grid now has its own download button, like in Vita Gallery.
- You no longer need to open the viewer to download a single photo or video.
- Sentence line breaks were re-checked on every page and in all 12 languages.
- The one hint text that was not breaking (on the SWFence page) now breaks too.
- ギャラリーの一覧の1件ずつに、Vita Gallery と同じようにダウンロードボタンを付けました。
- 1枚だけ落とすのに拡大表示を開かなくて済みます。
- 全ページ・全12言語で、文ごとの改行にもれがないか改めて確認しました。
- 改行されていなかった1か所 (SWFence ページのヒント) も直しました。

## 20261123-1949

- The gallery now supports multi-select.
- Check items, then download them together as one zip file (album.zip), or clear the selection.
- There is still no delete in the gallery, on purpose.
- Dialog messages now break lines at sentence ends, like the page notes already did.
- The README was reformatted to one sentence per line, and this changelog was added.
- ギャラリーで複数選択ができるようになりました。
- チェックを入れた分をまとめて ZIP (album.zip) でダウンロードしたり、選択を解除したりできます。
- ギャラリーに削除機能は今まで通りありません。
- ダイアログの文章も、ページの説明文と同じく文ごとに改行するようになりました。
- README を文ごとに改行する書式に整え、この更新履歴を追加しました。

## 20261123-1847

- Large-file FTP uploads (such as Chromium NX's 411 MB image) now retry on the other FTP server when a transfer drops partway.
- The log shows which server was used and the exact failure cause.
- A transfer may now take up to an hour.
- 大きなファイルの FTP 送信 (Chromium NX の 411MB イメージ等) で、途中で切れたらもう一方の FTP サーバーで再試行するようになりました。
- どのサーバーを使ったかと、失敗した正確な理由がログに残ります。
- 転送の制限時間を1時間まで延ばしました。

## 20261123-1838

- Gallery downloads now show a "Downloading…" dialog until the download finishes, then flip to the result.
- ギャラリーのダウンロード中は「ダウンロードしています…」ダイアログが表示され、終わると結果に切り替わるようになりました。

## 20261123-1828

- Fixed Chromium NX failing to install for users who had installed it before.
- The homebrew catalog is now sorted by name.
- 以前にインストールしたことがある場合に Chromium NX のインストールが失敗する問題を直しました。
- 自作ソフトのカタログを名前順に並べるようになりました。

## 20261123-1818

- Added Cemu NX2 to the homebrew catalog (32 apps).
- Catalog installs now show an "Installing…" dialog until they finish.
- 自作ソフトのカタログに Cemu NX2 を追加しました (全32本)。
- カタログのインストール中は「インストール中…」ダイアログが完了まで表示されるようになりました。

## 20261123-1759

- Installing Chromium NX now also downloads its 411 MB image (chromium-full.ext4) from the latest release and puts it into /switch/chromium-nx on the console.
- Chromium NX のインストール時に、411MB のイメージファイル (chromium-full.ext4) も最新リリースから自動でダウンロードして、本体の /switch/chromium-nx に入れるようになりました。

## 20261123-1636

- Catalog installs now fall back to the FTPD plugin (port 5000) when OunceShell's FTP (port 1337) does not answer.
- The gallery view got a Refresh button.
- A Home button was added to the top bar.
- カタログのインストールが、OunceShell の FTP (ポート 1337) でだめな場合に FTPD プラグイン (ポート 5000) へ自動で切り替わるようになりました。
- ギャラリー表示に「更新」ボタンを追加しました。
- 上部に「ホーム」ボタンを追加しました。

## 20261122-2208

- Added WinampNX2, Eden for SW2 (POC), Chromium NX and Vita3K to the homebrew catalog.
- 自作ソフトのカタログに WinampNX2、Eden for SW2 (POC)、Chromium NX、Vita3K を追加しました。

## 20261121-1203

- The autoloader bootstrap was updated to improved-20261121.
- It ports the retry-reliability changes (cache precheck, cache invalidation during cleanup, retune threshold) from the slop line of CivSwitchFS-kaiHEN.
- Reinstall the autoloader save once to apply it.
- オートローダーのブートストラップを improved-20261121 に更新しました。
- CivSwitchFS-kaiHEN の slop 系統から、リトライの信頼性向上 (キャッシュの事前チェック、クリーンアップ時のキャッシュ無効化、再調整のしきい値) を移植しています。
- 適用にはオートローダーセーブの入れ直しが1回必要です。

## 20261121-1125

- Added OunceMTP to the homebrew catalog.
- 自作ソフトのカタログに OunceMTP を追加しました。

## 20261121-1037

- Added KaiDump and SW2PS2 to the homebrew catalog.
- 自作ソフトのカタログに KaiDump と SW2PS2 を追加しました。

## 20261120-2030

- The autoloader page now explains the "Could not open the required file systems / Cleanup failed" stop screen.
- It is a safe stop after file-system acquisition failed, not a freeze.
- Fully power the console off and on, then Load Game again.
- オートローダーのページに「Could not open the required file systems / Cleanup failed」の停止画面の説明を追加しました。
- これはファイルシステムの取得に失敗したときの安全な停止で、フリーズではありません。
- 本体の電源を完全に切って入れ直してから、もう一度ゲームをロードしてください。

## 20261119-0356

- SWFence now installs fully offline.
- Missing dependencies are recorded during the connection check, downloaded while you are back on an internet connection, and installed from files only.
- SWFence のインストールを完全オフライン化しました。
- 不足している依存パッケージは接続確認のときに記録され、インターネットにつながる場所でダウンロードしておき、インストールはファイルだけで行います。

## 20261118-2227

- The gallery is now view and download only.
- Deleting an album file over FTP leaves an entry in the console's album that cannot be deleted even on the console (error 2206-0023), so the delete feature was removed.
- ギャラリーを表示とダウンロードだけにしました。
- FTP でアルバムのファイルを消すと本体のアルバムに項目だけが残り、その項目は本体側でも消せなくなる (エラー 2206-0023) ため、削除機能を撤去しました。

## 20261118-2038

- Fixed the Android self-update never opening the install screen.
- Android の自己更新でインストール画面が開かない問題を直しました。

## 20261118-1925

- kaiHEN is pinned to 20261117.1.
- All bundled binaries are used exactly as published, including kaiHEN's official fix for the textInit 2345-0011 error.
- kaiHEN のピンを 20261117.1 にしました。
- 同梱バイナリはすべて公開ファイルそのまま使います。
- textInit 2345-0011 エラーには kaiHEN 公式の修正が含まれます。

## 20261117-2112

- The Android app was released.
- It has the same screens and features as the Windows version, plus a dark theme.
- Self-update was added: the app checks for a newer release at startup and updates itself.
- Android 版を公開しました。
- 画面と機能は Windows 版と同じで、ダークテーマもあります。
- 自己更新を追加しました。
- 起動時に新しい版を確認して、そのまま更新できます。

## 20261117-0327

- First public release.
- 初回公開。
