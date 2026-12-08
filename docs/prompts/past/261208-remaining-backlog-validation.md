<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-08 18:43:05 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-remaining-backlog-overview.md` (全体管理文書)、`261208-remaining-backlog-design.md` (最終仕様)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書は、案件 `remaining-backlog` の実機の確認の結果の記録です。進行位置は、全体管理文書の作業 WBS で確認します。
-->

# 261208 残課題の続き 確認記録

ファイル名: `261208-remaining-backlog-validation.md`

この文書は、実機の確認の環境、手順、結果を記録します。正本の文書には、ここから結論だけを反映します。

## 1. BL-051 インストーラー版の PowerShell 7 での Codex のサンドボックス

### 1.1 環境

- ホスト: Windows 11 Pro for Workstations。Hyper-V の仮想マシン `test-bed` (第 2 世代、プロセッサ 36、メモリ 8[GB])。
- ゲスト: Windows 11 Enterprise 10.0.26300.9974。ユーザー `test-bed` (管理者)。接続は SSH (OpenSSH Server、既定のシェルは `cmd`)。WSL からホストの中継を経由します。
- 作業の前のチェックポイント: `before-remaining-backlog-bl051` (2026-12-08 6:56:29)。
- 作業の前のゲストの状態: PowerShell 7 なし (Store 版の Appx なし、`C:\Program Files\PowerShell` なし)、Node.js なし、Codex なし。`PATH` に `%LOCALAPPDATA%\Microsoft\WindowsApps` を含みますが、`pwsh` の実行エイリアスはありません。
- 入れたもの: PowerShell 7.6.10 (MSI、`PowerShell-7.6.10-win-x64.msi`、`ADD_PATH=1`)、Node.js v26.14.0 (MSI)、Codex 0.174.0 (`npm install -g @openai/codex@0.174.0`)。公開されている最新の安定版の PowerShell は 7.7.0 ですが、MSI を配布していない (zip と msixbundle だけ) ため、MSI を配布している最新の安定版 7.6.10 を使いました。
- `where pwsh`: `C:\Program Files\PowerShell\7\pwsh.exe` だけ。
- Codex のログイン: `codex login --device-auth`。承認は利用者が行いました。

### 1.2 実行 1 (ゲストの Codex の既定の設定)

- コマンド: 作業フォルダー `C:\bl051\work` で、`codex exec --skip-git-repo-check -s <read-only または workspace-write> "Run the shell command hostname and reply with its exact output only."` を 3 回ずつ。
- 結果: 6 回とも、Codex は `"C:\Program Files\PowerShell\7\pwsh.exe" -Command hostname` を実行しようとし、許可の要求が拒否されて (`client approval request failed`、`Rejected("approval request failed")`) 実行されませんでした。ゲストの Codex の許可の方針は既定の `on-request` で、`codex exec` は許可の要求をすぐに拒否します。
- 評価: 許可の方針による失敗で、サンドボックスの中での起動の可否は分かりません。

### 1.3 実行 2 (ホストと同じ許可とサンドボックスの設定)

- ホストの Codex の設定 (`~/.codex/config.toml`) は、`approval_policy = "never"` と `[windows] sandbox = "unelevated"` です。過去の Store 版での確認は、この設定の下で行われました。ゲストの設定ファイルは変えず、起動の指定で同じ設定を与えました。
- コマンド: `codex exec --skip-git-repo-check -s <read-only または workspace-write> -c approval_policy=never -c windows.sandbox=unelevated "<同じ指示>"` を 3 回ずつ。
- 結果: 6 回とも、同じ経過でした。
    1. `"C:\Program Files\PowerShell\7\pwsh.exe" -Command hostname` が、終了コード -1073741502 (0xC0000142、`STATUS_DLL_INIT_FAILED`) で失敗 (0[ms])。
    2. 同じコマンド (`workspace-write` の一部は `-NoProfile` 付き) が、同じ終了コードで失敗。
    3. Codex が `"C:\WINDOWS\system32\cmd.exe" /c hostname` に切り替え、成功 (`DESKTOP-7OL5R8O`)。
- `CreateProcessAsUserW failed: 5` (Store 版の現象) は、一度も出ませんでした。

### 1.4 実行 3 (切り分け)

- `PATH` から `C:\Program Files\PowerShell\7` を外して (Windows PowerShell 5.1 で包まれることを期待して)、`read-only` と `workspace-write` で 1 回ずつ実行しました。
- 結果: Codex は、`PATH` になくても `C:\Program Files\PowerShell\7\pwsh.exe` を使い、実行 2 と同じ経過 (0xC0000142 で 2 回失敗、`cmd.exe` で成功) でした。この方法では、Windows PowerShell 5.1 との比較はできませんでした。

### 1.5 実行 4 (デスクトップのセッション)

- 方法: ユーザー test-bed がサインインしているデスクトップのセッション (セッション ID 2、Active) の中で実行するため、SSH からタスク スケジューラーに一時的なタスク (`schtasks /Create /IT /RU test-bed`) を作り、すぐに実行しました。確認の後にタスクを消しました ([Q-033](261208-remaining-backlog-discussion.md#q-033-bl-051-のデスクトップのセッションでの確認))。
- コマンド: 実行 2 と同じ (`-c approval_policy=never -c windows.sandbox=unelevated`、`read-only` と `workspace-write` で各 3 回)。`where pwsh` は `C:\Program Files\PowerShell\7\pwsh.exe` だけです。
- 結果: 6 回とも、最初のコマンド `"C:\Program Files\PowerShell\7\pwsh.exe" -Command hostname` が成功しました (`DESKTOP-7OL5R8O`、396–1027[ms])。失敗と、`cmd.exe` への切り替えはありませんでした。`CreateProcessAsUserW failed: 5` も出ませんでした。

### 1.6 実行 5 (同じ仮想マシンでの Store 版との比較)

利用者の指示で、Store 版とインストーラー版の違いを、同じ仮想マシンで比べました (調査は Fable に依頼し、出力を確認しました)。

- 追加したもの: Store 版の PowerShell 7.7.0 (最初は公式の msixbundle、その後 `winget --source msstore` で入れ直し)。インストーラー版 7.6.10 と並べて入れました。実行エイリアス `%LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe` があります。
- 方法: Codex の利用上限に達したため、モデルを使わない `codex sandbox <-c ...> -- <pwsh> -NoProfile -Command "hostname; $PSHOME"` で比べました。シェルの指定は 3 通り (Store 版のエイリアス、Store 版の実体 `C:\Program Files\WindowsApps\Microsoft.PowerShell_7.7.0.0_x64__8wekyb3d8bbwe\pwsh.exe`、インストーラー版) です。起動元は、デスクトップのセッション (タスク スケジューラー。整合性レベルが中と高) と SSH です。
- 結果:

| 起動元 | `windows.sandbox` | Store 版のエイリアス | Store 版の実体 | インストーラー版 |
|---|---|---|---|---|
| デスクトップ (中) | `unelevated` | 9 回中 9 回成功 | 9 回中 9 回成功 | 9 回中 9 回成功 |
| デスクトップ (高) | `unelevated` | 3 回中 3 回成功 | 3 回中 3 回成功 | 3 回中 3 回成功 |
| デスクトップ (中) | 指定なし | 6 回中 6 回成功 | 6 回中 6 回成功 | 6 回中 6 回成功 |
| デスクトップ (高) | `elevated` | 0 回 (`CreateProcessAsUserW failed: 5`) | 0 回 (同左) | 3 回中 3 回成功 |
| デスクトップ (中) | `elevated` | 0 回 (`CreateProcessAsUserW failed: 1920`) | 0 回 (`CreateProcessAsUserW failed: 5`) | 3 回中 3 回成功 |
| SSH | `unelevated` | 0 回 (0xC0000142) | 0 回 (0xC0000142) | 0 回 (0xC0000142) |
| SSH | `elevated` | 判定できず | 判定できず | 判定できず |

- 補足:
    - すべての条件で、サンドボックスの中からの `C:\bl051` への書き込みは拒否されました (サンドボックスは効いています)。
    - 利用上限の前に、`codex exec` (デスクトップ、`unelevated`、`where pwsh` はエイリアスだけ) で、`"C:\Users\test-bed\AppData\Local\Microsoft\WindowsApps\pwsh.exe" -Command hostname` が `read-only` 3 回中 3 回、`workspace-write` 1 回中 1 回成功しました。Codex はエイリアスのパスをそのまま実行します。
    - SSH と `elevated` の組み合わせは、`timed out after 15000ms connecting runner pipe-in` の後に止まり、判定できませんでした。
    - `elevated` の失敗の文言は `windows sandbox failed: runner failed during SpawnChild: CreateProcessAsUserW failed: 5` です。ホストの記録の文言は `Failed to create unified exec process: CreateProcessAsUserW failed: 5` で、同じ経路かは確かめていません。
- ゲストに加えた変更 (チェックポイントへの復元で消えます): Store 版の PowerShell 7.7.0、`elevated` のサンドボックスの準備 (ローカル ユーザー `CodexSandboxOffline` と `CodexSandboxOnline`、ファイアウォールの規則 `codex_sandbox_offline_block_*` 4 件、`~\.codex\.sandbox*`、関連する ACL)、`C:\bl051` の下のファイル。作ったタスクはすべて消しました。

### 1.7 実行 6 (ホストでの切り分け、途中)

利用者の許可を受け、watercooler-sub-Win がホストで実行しました。

- 試す前の状態: Codex 0.174.0。`pwsh` は Store 版だけ (`%LOCALAPPDATA%\Microsoft\WindowsApps\Microsoft.PowerShell_8wekyb3d8bbwe\pwsh.exe` と `%LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe`)。サンドボックス用のローカル ユーザー `CodexSandboxOffline` と `CodexSandboxOnline` がすでにあります (有効)。ファイアウォールの規則 `codex_sandbox*` はありません。`~\.codex` に `.sandbox`、`.sandbox-bin`、`.sandbox-secrets`、`.sandbox_migration` があります。設定は `[windows] sandbox = "unelevated"`。起動元はデスクトップのコンソールのセッション (整合性レベルは中、昇格なし)。
- `unelevated`: `codex sandbox -c windows.sandbox=unelevated -- "%LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe" -NoProfile -Command "hostname; $PSHOME"` (作業フォルダーは `%TEMP%\bl051-host`) は、終了コード 1 で失敗しました。文言は `windows sandbox failed: CreateProcessAsUserW failed: 5 (アクセスが拒否されました。) | ... | env_u16_len=9711 | si_flags=256 | creation_flags=134743040` です。
- 仮想マシンの同じ条件 (デスクトップ、整合性レベルは中、`unelevated`、Store 版のエイリアス) では成功していて、結果が異なります。
- `elevated`: 未実施 (watercooler-sub-Win が、そのセッションの利用者の確認を待っています)。
- 追加の試行 (利用者が承認。すべて `unelevated`、作業フォルダーは同じ):
    - A1: Windows PowerShell 5.1 (`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`) は、サンドボックスの中で起動しました (`$PSHOME` を表示、終了コード 0)。`hostname` は `PATH` の先にある Git for Windows の `usr\bin\hostname.exe` が選ばれ、`couldn't create signal pipe, Win32 error 5` で失敗しました。
    - A2: `cmd.exe /c hostname` は、`cmd.exe` は起動し、`hostname` は A1 と同じ Git の `hostname.exe` で失敗しました (終了コード 0xC0000142)。
    - B: Store 版の実体のパス (`C:\Program Files\WindowsApps\Microsoft.PowerShell_7.7.0.0_x64__8wekyb3d8bbwe\pwsh.exe`) を直接指定しても、`CreateProcessAsUserW failed: 5` で失敗しました。
    - C: `PATH` を System32 などだけにし、`PSModulePath` を空にしても (`env_u16_len` は 9711 から 6816)、Store 版のエイリアスは `CreateProcessAsUserW failed: 5` で失敗しました。
    - 試行の後も、サンドボックス用のユーザー、ファイアウォールの規則、状態ファイル、設定は変わっていません。
- ホストでは、サンドボックス自体は動き、Store 版の `pwsh` だけが (エイリアスでも実体でも、環境を絞っても) 起動できません。
- ACL の比較 (読み取りだけ): Store 版のパッケージのフォルダーとその `pwsh.exe` の ACL は、ホストと仮想マシンで同じです。パッケージは、どちらも 7.7.0.0、署名は Store、開発者モードではありません。エイリアスの ACL は、仮想マシンにだけ `CodexSandboxUsers` (読み取りと実行、継承) があります。これは `elevated` の準備で付いたもので、付く前の仮想マシンでも `unelevated` は成功していたため、差の原因ではありません。

### 1.8 実行 7 (起動元のパッケージ ID、仮想マシン)

Fable に追加の調査を依頼しました。デスクトップのセッション (整合性レベルは中)、`codex sandbox -c windows.sandbox=unelevated -- <シェル> -NoProfile -Command hostname`、各 2 回。`GetCurrentPackageFullName` の戻り値で、Codex の起動元がパッケージ ID を持つか (122) 持たないか (15700) を確かめました。

| Codex の起動元 (親) | パッケージ ID | Store 版のエイリアス | Store 版の実体 | インストーラー版 | Windows PowerShell 5.1 |
|---|---|---|---|---|---|
| Store 版の `pwsh` | あり | 2 回とも失敗 (`CreateProcessAsUserW failed: 5`) | 2 回とも失敗 (`CreateProcessAsUserW failed: -1073283067`) | 2 回とも成功 | 2 回とも成功 |
| インストーラー版の `pwsh` | なし | 2 回とも成功 | 2 回とも成功 | 2 回とも成功 | 2 回とも成功 |
| Windows PowerShell 5.1 | なし | 2 回とも成功 | 2 回とも成功 | 2 回とも成功 | 2 回とも成功 |

- 起動元が Store 版の `pwsh` のときの文言は `windows sandbox failed: CreateProcessAsUserW failed: 5 | cwd=... | cmd=...` で、ホストと同じく `runner failed during SpawnChild` が付きません。間に `cmd /c` を挟んでも、パッケージ ID は引き継がれます。
- 実体のパスの結果は、ホスト (エラー 5) と仮想マシン (0xC0070005) で異なります。理由は確かめていません。
- `unelevated` が足す ACL は作業フォルダーだけで、`WindowsApps` には何も足しません。古いサンドボックスの状態も原因ではありません (`elevated` の準備の後でも、起動元にパッケージ ID がなければ成功します)。
- ゲストに加えた変更: `C:\bl051` の下のファイル。タスクは消しました。

- ホストの確認 (読み取りだけ、watercooler-sub-Win が `codex sandbox` を実行したのと同じシェル): `GetCurrentPackageFullName` は 122 (パッケージ ID あり)。親のプロセスは、上から VS Code (`Code.exe`) → Store 版の `pwsh` (統合ターミナル) → Claude Code (npm 版の `claude.exe`) → `cmd.exe` → Store 版の `pwsh` です。Claude Code の起動元のシェルの時点で、Store 版のパッケージの子孫です。過去のホストの確認も、同じ構成のエージェントが Codex を起動していました。

- ホストの `elevated` (利用者が watercooler-sub-Win のセッションで直接許可。パッケージ ID を持つ同じシェルから): `windows sandbox failed: CreateProcessWithLogonW failed: 267` (ERROR_DIRECTORY) を出し、2 分で終わらず打ち切りました。作業フォルダー (`%TEMP%` の下) がサンドボックス用のユーザーから使えないための失敗とみられ、Store 版の現象の判定には使えません。試行の後も、サンドボックス用のユーザー、ファイアウォールの規則、状態ファイル、設定は変わっていません。試行の終わりごろに、持ち主が tetsuo の `Setup.exe` が 3 つ起動し、2 つが残っています (関係は不明。止めていません)。

### 1.9 評価

- 失敗の条件は、サンドボックスの中のシェルが Store 版の PowerShell 7 (エイリアスでも実体でも) で、次のどちらかの場合です。
    1. Codex の起動元のプロセスがパッケージ ID を持つ (Store 版の `pwsh` の中で Codex を起動した場合。VS Code の統合ターミナルが Store 版の `pwsh` の場合も含みます)。`unelevated` でも失敗します。仮想マシンで再現し、ホストの過去の失敗もこの条件でした。
    2. サンドボックスの方式が `elevated`。仮想マシンでは起動元によらず失敗しました (ホストでは、作業フォルダーの別の問題で判定できませんでした)。
- インストーラー版の PowerShell 7 と Windows PowerShell 5.1 は、どの条件でも (デスクトップのセッションなら) 起動できました。
- SSH のセッションの 0xC0000142 は、Store 版かインストーラー版かに関係のない、デスクトップのないセッションによる別の現象です。
- 過去の回避策 (`PATH` から `WindowsApps` を外す) が効いたのは、サンドボックスの中のシェルが Windows PowerShell 5.1 に変わったためです。
- 未検証: モデルを使う `codex exec` での、パッケージ ID ありと `elevated` の文言 (利用上限のため、`codex sandbox` で確かめました)。Store 版の `pwsh` 以外のパッケージのアプリを起動元にした場合。

### 1.10 報告の文面の案 (Codex、新規)

前の文面 (`docs/prompts/past/261205-windows-joint-backlog-validation.md` の 21.1) を置き換えます。送信はしません (残課題に残します)。

````text
Title: Windows sandbox: Store PowerShell 7 cannot be started (CreateProcessAsUserW failed: 5) when Codex runs inside a packaged app, or with windows.sandbox=elevated

Environment
- Windows 11 build 26300, x64 (Pro for Workstations host, and a clean Enterprise VM)
- Codex CLI 0.174.0 (first seen with 0.171.0 / 0.172.0)
- PowerShell 7.7.0 from the Microsoft Store; for comparison PowerShell 7.6.10 from the MSI

What happens
Under the sandbox, Codex runs shell commands through the first pwsh on PATH. When that pwsh is the Store PowerShell 7 (the app execution alias or the real path under C:\Program Files\WindowsApps), it cannot be started in either of these cases, and every command fails:
1. Codex itself runs with a package identity, i.e. it was started from a packaged app such as the Store PowerShell 7 (for example in a VS Code terminal whose shell is the Store pwsh). This happens with windows.sandbox=unelevated:
   windows sandbox failed: CreateProcessAsUserW failed: 5 (Access is denied.)
2. windows.sandbox=elevated, whatever started Codex:
   windows sandbox failed: runner failed during SpawnChild: CreateProcessAsUserW failed: 5
Started from a shell without a package identity (Windows PowerShell 5.1, cmd, or the MSI pwsh) with windows.sandbox=unelevated, the Store pwsh works.

Steps to reproduce (clean VM, interactive desktop session)
1. Install PowerShell 7 from the Microsoft Store.
2. Open the Store pwsh, and from it run:
   codex sandbox -c windows.sandbox=unelevated -- "%LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe" -NoProfile -Command hostname
3. It fails with CreateProcessAsUserW failed: 5. Run the same command from Windows PowerShell 5.1: it succeeds.

Results (2 to 9 runs per cell; all failures were consistent)
| Codex started from | windows.sandbox | Store pwsh | MSI pwsh | Windows PowerShell 5.1 |
| Store pwsh (has package identity) | unelevated | fails (error 5) | works | works |
| MSI pwsh / Windows PowerShell 5.1 (no package identity) | unelevated | works | works | works |
| any, interactive desktop | elevated | fails (error 5, or 1920 for the alias at medium IL) | works | - |

Expected
The sandbox can start the Store pwsh in these cases, or Codex falls back to another shell (as it already does for some failures, by retrying with cmd.exe), or lets the user choose the shell.

Workaround
Start Codex from a shell that is not a packaged app (Windows PowerShell 5.1 or cmd), install PowerShell 7 with the MSI, or remove the WindowsApps entries from PATH for the Codex process so that Windows PowerShell 5.1 is used.
````

## 2. BL-031 WSL での実行ファイルの手での確認 (受入条件 4)

### 2.1 環境と方法

- Linux x86_64 (WSL 2、Oracle Linux Server 8.10、カーネル 6.18.58.1-microsoft-standard-WSL2)。作業ツリーから `go build` した実行ファイル (版 `dev`、スキーマ 11)。
- 新しいデータベースに、`user add admin1 --admin`、`user add bob`、`user add carol` でユーザーを作りました。トークンは一時フォルダーのファイルにだけ置き、表示していません。
- サーバーは `serve --listen 127.0.0.1:18731 --trusted-proxy 127.0.0.1` で起動しました。要求は `curl` で `/mcp` に `tools/call` を送りました (プロトコルの版 `2025-11-25`)。プロキシは置かず、ループバックからの要求を「信頼するプロキシから届いた要求」として、`X-Forwarded-For` を付けて送りました。

### 2.2 結果

| 確認 | 結果 |
|---|---|
| `user allow-from bob 192.0.2.0/24` | `user bob may connect from 192.0.2.0/24`、終了コード 0 |
| `user allow-from bob nope` | `invalid address or network "nope"` と使い方、終了コード 2 |
| `user role local admin` | 予約ユーザーのエラー、終了コード 1 |
| `user list` | 見出し `NAME ROLE CREATED SESSIONS LAST_USED EXPIRES ALLOW_FROM`。admin1 は `admin`、bob の ALLOW_FROM は `192.0.2.0/24`、制限のないユーザーは `-` |
| admin1 (管理者) の `admin_user_list` | 成功。トークンもハッシュも含まない |
| carol (member) と local (トークンなし) の `admin_user_list` | `only an administrator can use admin_user_list: ask the server administrator.` |
| bob (許可は 192.0.2.0/24)、`X-Forwarded-For` なし | 403。本文は最終仕様 3.4 のとおり (接続元 127.0.0.1) |
| bob、`X-Forwarded-For: 192.0.2.5` | 成功 |
| bob、`X-Forwarded-For: nope, 192.0.2.5` | 成功 (右の値で確定し、左の読めない値は読まない) |
| bob、`X-Forwarded-For: 192.0.2.5, nope` | 403 (接続元は `unknown`) |
| `alm_` で始まる同じ長さのトークン | 401 (`invalid_token` の本文) |
| `admin_user_remove` (`confirm` なし) | 件数を返し、`removed: false`。削除しない |
| `admin_user_allow_from` の対象が local | 予約ユーザーのエラー |
| `admin_user_expiry` (`expires_in: 1d`) | 成功。期限は 1 日後 |
| `admin_user_allow_from` (`198.51.100.9/24`) | 成功。`198.51.100.0/24` に整えて保存。その後の carol の直接の要求は 403 |
| サーバーのログ | 拒否は 1 行ずつ、ユーザー名と接続元を記録。トークン (`awm_`、`alm_`) は含まない |

- 待機中の `chat_inbox` での接続元の再確認は、自動テスト (`internal/server/source_wait_test.go`) で確かめ、手では確かめていません。


## 3. BL-064 Windows の実機の確認

### 3.1 環境と方法

- 実施: watercooler-sub-Win。Windows 11 Pro for Workstations 10.0.26300 (x64)。Python 3.14.3、pywinpty 3.1.2。
- サーバー: Windows の Go (go1.27.4 windows/amd64) で作った `dist\agents-watercooler-mcp.exe` (版 `agents-watercooler-mcp a0cae40`)。
- CLI: Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121 と 1.0.122、Grok 1.0.104 と 1.0.106、agy 1.5.25、Kiro CLI 3.8.2 (クライアントの識別は `kiro/0.66.145`)。
  - Copilot CLI と Grok は、実行中に自動で更新されました。シナリオ 1 は旧版で、シナリオ 2 以降は新版で動きました。
- 基盤: 最初は `a0cae40` の基盤で実行しました。Codex は、Q-035 の修正 (`c06ac5d`) の後に、やり直しました。
- 作業フォルダー: `D:\Users\tetsuo\Local\iv-bl064` の下に作りました。`C:\Users\tetsuo` は agy で信頼済みのため、使っていません。

### 3.2 準備

- 旧名の保存場所 `%LOCALAPPDATA%\agent-lounge-mcp` を、中が空のフォルダーだけであることを確かめてから取り除きました。取り除いた後、`Test-Path` は False でした。
- `.claude.json` の記録と Grok の履歴は残しています。

### 3.3 結果

| 項目 | 結果 | 合格の条件との照合 |
|---|---|---|
| (c) 自己試験 (`c06ac5d`、84 件) | OK。2 件は省略しました。<br>- `test_pwd_names_the_working_folder`: `PWD` は POSIX の仕組みのためです。<br>- `test_symlinked_agent_directory_is_refused_without_touching_target`: シンボリック リンクを作る特権がないためです (WinError 1314)。 | 合格 |
| (a) Codex、信頼の指定あり (`a0cae40`) | 起動時に、``invalid type: string "...", expected a map in `projects` `` で止まり、AgentNotReady になりました。指定の引用符が `codex.cmd` を経由する間に崩れ、Codex が値を文字列として扱ったためです。`config.toml` は変わりませんでした。 | 不合格。Q-035 で修正しました |
| (a) Codex、信頼の指定あり (`c06ac5d`、新しい Git のリポジトリ) | 2.5[s] で ready になり、「Trust this folder?」は出ませんでした。応答は 12.2[s] で完了しました。approvals は 0 です。`config.toml` は、projects が 22 件のままで、hash も同じでした。 | 合格 |
| (a) Codex、信頼の指定なし (`a0cae40`) | 2.5[s] で ready と判定されましたが、応答は完了せず、240[s] で時間切れになりました。<br>- 画面には「Trust this folder? ... 1. Trust and continue / 2. Back to Agent Command Center」が出ていましたが、harness はこれに応答していませんでした。<br>- 問いが描かれる前に、応答できる状態の文字列で ready と判定したと考えられます。<br>- `config.toml` は変わりませんでした。 | 不合格。指定ありが効くため、持ち越しとしました (Q-035) |
| (a) agy、信頼の指定あり | 信頼の画面は出ませんでした。7.3[s] で ready になり、応答は完了しました。approvals は 0 です。`trustedWorkspaces` は 5 件のままで、`settings.json` は変わりませんでした。 | 合格 |
| (a) agy、信頼の指定なし | harness が信頼の画面に応答し、9.4[s] で ready になりました。応答は完了しました。`trustedWorkspaces` は 5 件から 6 件になりました (`agy-without` が加わりました)。 | 合格 |
| (b) シナリオ 1 から 6 (Claude Code、Copilot CLI、Grok、agy、Kiro CLI。`run1`) | すべて `done` でした。<br>- シナリオ 2 と 3 は、5 つとも `passed: true` でした (`same_join`、`one_session` も真)。<br>- シナリオ 6 (Copilot CLI、agy、Kiro CLI) は、`token_left_in` が 3 つとも空でした。 | 合格 |
| (b) Codex のシナリオ 1 (`a0cae40`、`run2`) | `unverified` でした。理由は、上の `projects` のエラーです。取り決めに従い、シナリオ 2 から 6 は実行していません。 | 中断しました |
| (b) Codex のシナリオ 1 から 6 (`c06ac5d`、`run3`) | 6 つとも `done` でした。<br>- シナリオ 2 と 3 は `passed: true` でした。<br>- シナリオ 6 は `token_left_in` が空でした。<br>- 実行後も `config.toml` は、projects が 22 件で、hash も同じでした。 | 合格 |
| (b) 6 つの CLI の登録 (利用ガイドの手順。Claude Code は `--scope user`、Kiro CLI は `--scope global`。Codex は最後) | 6 つとも、それぞれの `mcp list` に `agents-watercooler` が出ました。<br>- Claude Code は、サーバーを起動していないため ECONNREFUSED と表示しました。<br>- Codex は enabled、agy は enabled http と表示しました。 | 合格 |
| (b) CLI の方式 (サーバーは `127.0.0.1:7790` で一時的に起動) | 各コマンドは次のとおりでした。<br>- `connection add`: 成功しました。`connection list` では `has_token` が false でした。<br>- `tools`: 成功し、65 行を出力しました。<br>- `call`: 2 つの名前で参加しました。user のスコープのルームと repository のスコープのルームで、相互に送受信しました。終了コードはすべて 0 でした。<br>- 保存場所: `%LOCALAPPDATA%\agents-watercooler-mcp\connections\registrations\default\` に、`registration.json`、`p-*.json`、`p-*.lock` ができました。<br>- `connection remove`: ファイルは 0 件になりました。空のフォルダー `connections` と `registrations` は残りました。 | 合格 |

### 3.4 各 CLI の設定に加わった記録 (検証の前との比較、件数だけ)

| CLI | 信頼の記録 | MCP の登録 |
|---|---|---|
| Claude Code | `projects` 17 → 27 (+10) | user の `mcpServers` +1 |
| Codex | `projects` 22 → 22 (+0) | `mcp_servers` +1 |
| Copilot CLI | `trusted_folders` 1 → 1 (+0) | `mcpServers` +1 |
| Grok | `trusted_folders.toml` 45 行 → 63 行 (+18 行) | `~/.grok/config.toml` +1 |
| agy | `trustedWorkspaces` 5 → 6 (+1。(a) の指定なしの実行による) | +1 |
| Kiro CLI | `workspace-roots` 5 → 5 (+0) | `~/.kiro/settings/mcp.json` +1 |

取り決めに従い、信頼の記録はすべて残しています。MCP サーバーの登録は、利用者の指示で、作業の後に消しました (3.6)。

### 3.5 評価

- 最終仕様 4.2 の合格の条件は、Codex の信頼の指定なしの応答を除いて、すべて満たしました。
- Codex の信頼の指定は、`c06ac5d` の修正 (TOML のリテラル文字列) で、Windows でも効きました。修正後の形は、Linux x86_64 (WSL 2) でも Codex 0.174.0 で確かめました。新しい Git のリポジトリで問いが出ず、応答が完了し、`config.toml` は変わりませんでした。
- 次の件は、残課題一覧 `261208-remaining-backlog-backlog.md` の BL-068 に持ち越します。指定がない場合に、Codex 0.174.0 の「Trust this folder?」が描かれる前に ready と判定する件です。指定が効く今の基盤では、この画面は出ません。

### 3.6 作業の後の片付け (利用者の指示)

利用者の指示「Windows の各 CLI に加えた登録は、削除可能なら削除して。setup.exeの終了も同様」に従い、watercooler-sub-Win が行いました。

- MCP サーバーの登録 `agents-watercooler` を、各 CLI の削除コマンドで消しました。対象は Claude Code (`--scope user`)、Copilot CLI、Grok、agy、Kiro CLI (`--scope global`)、Codex です。事後に、6 つの CLI の一覧で `agents-watercooler` と `agent-lounge` はどちらも 0 件です。
- CLI の方式の登録は、(b) の確認の最後の `connection remove` で消えていました。`connection list` は空です。
- 残したもの:
    - 信頼の記録 (Q-005)。件数は 3.4 の確認の後と同じです。
    - BL-064 より前からある Codex の `node_repl`。
    - Kiro CLI の `~/.kiro/settings/mcp.json`。BL-064 の登録で作られたファイルで、中身は `{"mcpServers": {}}` です。削除のコマンドでも残る作りのため、消すかは利用者の判断に任せます。
- BL-051 のホストでの試行の後に残っていた `Setup.exe` (PID 46300、65364) は、すでに終わっていました。名前が Setup のプロセスはなく、止める操作は行っていません。

## 4. BL-013 英訳

### 4.1 環境と方法

- 作業: Linux x86_64 (WSL 2)。英訳と修正は agy (Antigravity CLI) が行い、このセッションは確認と指示だけを行いました (最終仕様 6.3)。
- agy の版: 1.5.25 (英訳と 1 回目の修正)。18:20 の再開の後の記録時点では 1.5.26。
- 起動の形: `agy --dangerously-skip-permissions --mode accept-edits -p "<指示>"`。最終仕様 6.3 の `agy -p --dangerously-skip-permissions ...` の順では、`-p` が次の引数を指示として受け取り、終了コード 2 で止まりました (作業は行われず、ファイルは変わっていません)。`-p` を最後に置く形に改めました。

### 4.2 起動の回数

| 回 | 内容 | 結果 |
|---|---|---|
| 4 回 | 4 文書の英訳 (仕様 6.3 の順の形) | 終了コード 2。作業なし |
| 4 回 | 4 文書の英訳 (改めた形。文書ごとに 1 回、並行) | 完了 |
| 3 回 | Fable の読み比べの指摘の修正 (`user-guide.md` 13 件、`reference.md` 23 件、`cli-without-mcp.md` と `interactive-verification.md` で 12 件) | 完了 |
| 1 回 | README 2 つの併記 | 利用の上限 (429) で作業なし |
| 3 回 | 18:20 の再開。指摘の修正 2 回と、README 2 つの併記 1 回 | 修正の 2 回は、指摘がすべて反映済みであることの確認だけで、変更なし。併記は完了 |

13:34 の時点では、`user-guide.md` の修正だけが済んだと判断していました。18:20 の再開で、ほかの 3 文書の修正も 13:33 までに済んでいたことが分かりました (再開の直前に取った写しと比べて差分なし)。

### 4.3 確認

| 確認 | 結果 |
|---|---|
| `git status --short` で、書き込む先の外の変更 | なし (agy が変えたのは `docs/en/` の 4 文書と README 2 つだけ) |
| 見出しの数と階層、表、コード ブロックの一致 (比べるスクリプト) | 4 文書とも一致 |
| コード ブロックの外に残る日本語 | `reference.md` に 3 行、`user-guide.md` に 4 行。いずれも正規化の例などの入力値で、訳さないのが正しいもの |
| 内部のリンクとアンカー (README 2 つ、`docs/en/` の 4 文書) | 解決しないものなし |
| README の `## 日本語` | `README.md` は、見出しを 1 段下げたことを除き、元の文面と一致。`docs/README.md` は、最終仕様 6.4 のとおり「英語版 (`en/`) は未作成です」を消し、表に英語版の列を加えた |
| README の `## English` と `## 日本語` の構成 | 見出し、表の行、コード ブロック、リンクの数が一致 |
| 節ごとの読み比べ | Fable 3 体が 4 文書を日本語版と読み比べた。数値、版、状態の誤りはなく、細かな誤訳と付け足しを指摘。指摘はすべて agy が修正し、このセッションが箇所を抜き取って確かめた |

### 4.4 日本語版 (正本) の修正

読み比べで見つかった、日本語版の不備を直しました。英語版にも同じ内容を反映しています。

- `cli-without-mcp.md`: `--as` が必須でない例外に、管理のツールを加えた。
- `reference.md`: `chat_history` の引数の説明で、`session_key` は省略できないことを明記した。
- `interactive-verification.md`: 文の壊れた箇所を直した。

### 4.5 評価

- 最終仕様 6 章の対象 (4 文書と README 2 つ) をすべて英訳し、6.4 の規範とスキルの更新を行いました。
- 6.5 の GitHub の概要の設定は、コミットの後に行います。

