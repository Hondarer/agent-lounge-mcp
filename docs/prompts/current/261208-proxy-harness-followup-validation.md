<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-09 05:36:28 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-proxy-harness-followup-overview.md` (全体管理文書)、`261208-proxy-harness-followup-design.md` (最終仕様)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書は、案件 `proxy-harness-followup` の実機の確認の結果の記録です。進行位置は、全体管理文書の作業 WBS で確認します。
-->

# 261208 プロキシと基盤の続き 確認記録

ファイル名: `261208-proxy-harness-followup-validation.md`

## 1. 未検証の行 (最終仕様の 7 章)

### 1.1 環境と方法

- Linux x86_64 (WSL 2、Oracle Linux Server 8.10、カーネル 6.18.58.1-microsoft-standard-WSL2)。作業ツリー (`86a06fb` の後) から `go build` した実行ファイル (版 `dev`)。Go 1.27.4。
- サーバーはループバック (`127.0.0.1:18761`) で、新しい一時的なデータベースで起動しました。トークンは使っていません (ユーザー `local`)。
- CLI の方式の登録の保存場所は、`AGENTS_WATERCOOLER_CONNECTION_DIR` で確認用のフォルダー (権限 `0700`) にしました。

### 1.2 結果 (`cli-without-mcp.md` の終了コードの行)

| 確認 | 結果 |
|---|---|
| `call --as tester chat_send --json -` (標準入力の `{"to":"other","body":"quote \" and\nnewline"}`) | 終了コード 0。相手の `chat_inbox` の本文は `quote " and` 改行 `newline` で、送ったとおり |
| `call --as tester no_such_tool` | 終了コード 2、`unknown tool "no_such_tool"; run agents-watercooler-mcp tools` |
| `call --as tester chat_inbox no_such_key=1` | 終了コード 2、`unknown argument "no_such_key"; the tool takes: limit, wait_seconds; ...` |
| `--json -` で `{"no_such_key":1}` | 終了コード 2、`unknown argument "no_such_key"; usable keys: limit, wait_seconds` |
| サーバーを止めた後の `call --as tester chat_inbox` | 終了コード 3、`cannot reach the MCP server (dial tcp ...: connect: connection refused)` |

最初の試行で、引数を JSON の文字列 (`'{}'`) で渡し、終了コード 2 (`is not KEY=VALUE`) になりました。引数は `KEY=VALUE` か `--json -` で渡す仕様どおりの動作です。

### 1.3 結果 (`user-guide.md` の即時終了の行)

| 確認 | 結果 |
|---|---|
| 参加のないサーバーに `SIGINT` (2 回、それぞれ新しいデータベース) | どちらも `SIGINT` から終了まで 0.01[秒]。`shutting down (waiting up to 5s for joined sessions; press Ctrl+C again to stop now)` と `stopped` を表示し、終了コード 0 |
| 参加が 1 つあるサーバーに `SIGINT` (比較) | 5.01[秒] で終了。表示は同じで、終了コード 0 |

### 1.4 文書の書き換え

- `docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の終了コードの行を検証済にしました。
- `docs/ja/user-guide.md` と `docs/en/user-guide.md` の即時終了の行を検証済に、Linux arm64 の行を - と理由 (arm64 の実機がなく試験の対象外。クロスビルドだけを確かめている) にしました。
- 物理的なキーボードでの Ctrl+C の行は、4.5 で確かめます。

## 2. BL-066 と BL-030 の一部 (最終仕様の 3 章)

### 2.1 環境

- Linux x86_64 (WSL 2、Oracle Linux Server 8.10)。サーバーは 1 章と同じ実行ファイルを `serve --listen 127.0.0.1:18762 --allowed-host watercooler.test --trusted-proxy 127.0.0.1` で、新しい一時的なデータベースで起動しました。
- nginx 1.31.9 (`docker.io/library/nginx`、podman 4.9.4、ルートレス、CNI、`--network host`)。`listen 18443 ssl;` と `listen [::]:18443 ssl;`、自己署名の証明書 (`watercooler.test`)。`location /` は利用ガイドの例と同じ指定です。
- ユーザー: `free` (制限なし)、`winonly` (許可は Windows の側のアドレス `172.28.208.1/32`。WSL の既定のゲートウェイ)、`loonly` (許可は `127.0.0.1/32`)、`sender`。トークンは一時フォルダーのファイルにだけ置きました。
- 要求は `curl` (7.61.1) で `https://watercooler.test:18443/mcp` に `tools/call` (`watercooler_info`) を送りました。名前は `--resolve` で接続元のアドレスに結び付けました。WSL の `eth0` のアドレスは `172.28.209.184` です。

### 2.2 結果 (付け足しの形の設定、P1 から P5)

| # | 接続元 | `free` | `winonly` | `loonly` |
|---|---|---|---|---|
| P1〜P3 | `127.0.0.1` | 200 | 403 (接続元 `127.0.0.1`) | 200 |
| P1〜P3 | `::1` | 200 | 403 (接続元 `::1`) | 403 (接続元 `::1`) |
| P1〜P3 | `172.28.209.184` | 200 | 403 (接続元 `172.28.209.184`) | 403 (接続元 `172.28.209.184`) |

| # | 確認 | 結果 |
|---|---|---|
| P4 | `winonly` が `::1` と `172.28.209.184` から、`X-Forwarded-For: 172.28.208.1`、`10.0.0.1, 172.28.208.1`、2 行のヘッダー | すべて 403 (期待どおり) |
| P4 | `winonly` が `127.0.0.1` から、同じ 3 通り | すべて 200 (期待と違う) |
| P4 | `loonly` が `127.0.0.1` から、`X-Forwarded-For: 172.28.209.184` | 403 (接続元 `172.28.209.184`) |
| P5 | トークンなし | 401 |
| P5 | `Host: other.test` | 403 (`invalid Host header`) |

- サーバーのログの拒否は 1 行ずつで、ユーザー名と接続元が書かれていました。401 の要求は、ログに行がありません。
- P4 の `127.0.0.1` からの結果は、リファレンスの規則 (右から読み、信頼するプロキシでない最初の値を接続元とする) どおりです。nginx が右端に付け足す本物の接続元 `127.0.0.1` が、信頼するプロキシのアドレスと同じため読み飛ばされ、その左の偽の値が接続元になりました。
- 試行: nginx の設定を `proxy_set_header X-Forwarded-For $remote_addr;` (上書き) にすると、`127.0.0.1` からの 2 通りの偽装 (1 つの値、2 行のヘッダー) は 403 になり、`loonly` の `127.0.0.1` からの要求と、`free` の `172.28.209.184` からの要求は 200 でした。試行の後、設定を元に戻しました。
- 扱いを Q-013 で確かめ、LADR-007 で利用ガイドの例を上書きの形に変えると決めました。

### 2.3 結果 (上書きの形の設定、P1 から P8)

nginx の設定を `proxy_set_header X-Forwarded-For $remote_addr;` に変え (LADR-007)、コンテナーを起動し直して確かめました。サーバーとデータベースは 2.2 と同じです。

| # | 確認 | 結果 |
|---|---|---|
| P1〜P3 | 3 つの接続元 × 3 人のユーザー | 2.2 の表と同じ (`free` は 200、`winonly` は 403、`loonly` は `127.0.0.1` だけ 200) |
| P4 | `winonly` が `127.0.0.1`、`::1`、`172.28.209.184` から、`X-Forwarded-For: 172.28.208.1`、`10.0.0.1, 172.28.208.1`、2 行のヘッダー | 9 通りすべて 403。本文の接続元は、それぞれの本物の接続元 |
| P6 | `free` のセッションが `chat_inbox` (`wait_seconds` 40) で待ち受け中に、`sender` のセッションが `chat_send` (`scope` は `shared`) | 待ち受け中の `/healthz` の `waiting` は 1。待ち受けは、送られた本文を受け取って返った (`waited_seconds` 5、経過 5.03 秒) |
| P7 | 待ち受け中に、クライアントの `curl` を `SIGINT` で止める | `/healthz` の `waiting` が 1 から 0 に、0.02 秒で戻った |
| P8 | Claude Code 2.1.339 を、`https://watercooler.test:18443/mcp` に登録 (`NODE_EXTRA_CA_CERTS` で自己署名の証明書を信頼) | 参加、`curl` の相手役への送信、待ち受け中の受信ができた。終了コード 0 |

- P8 は、利用者の設定に触れないよう、一時フォルダーの `--mcp-config` と `--strict-mcp-config` で登録しました。トークンは環境変数で渡し、設定のファイルには書いていません。名前 `watercooler.test` は、ユーザー名前空間 (`unshare -rm`) の中で、`/etc/hosts` に一時的なファイルを重ねて解決しました。ホストの `/etc/hosts` は変えていません。登録は一時フォルダーとともに消えます。

### 2.4 結果 (Windows のホストからの接続)

watercooler-sub-Win が、Windows 11 Pro for Workstations 10.0.26300 のホストから、Windows 付属の `curl.exe` (curl 8.23.0、Schannel) で、`--resolve watercooler.test:18443:172.28.209.184` と `--cacert` (WSL の側の `cert.pem` を `\\wsl.localhost` 経由で読んだもの) を付けて確かめました。トークンは WSL の側のファイルを読み、Windows の一時フォルダーのヘッダーのファイルから `-H @ファイル` で渡し、要求ごとに消しました。ホストの設定は変えずに届きました。

| # | 確認 | 結果 |
|---|---|---|
| P1 | `free` | 200 |
| P2 | `winonly` (許可は `172.28.208.1/32`) | 200 |
| P3 | `loonly` (許可は `127.0.0.1/32`) | 403。本文の接続元は `172.28.208.1` (WSL の NAT の Windows の側のアドレス) |
| P4 | `loonly` に `X-Forwarded-For: 127.0.0.1` | 403 (接続元は `172.28.208.1`) |
| P5 | トークンなし | 401 (`WWW-Authenticate: Bearer`) |

### 2.5 ログと片付け

- サーバーのログの拒否は、すべて 1 行ずつ、ユーザー名と接続元だけでした。`awm_` は 0 件です。
- nginx のコンテナーとサーバーを止め、データベース、トークンのファイル、参加の鍵のファイルを削除しました。ホストの設定は変えていません。

## 3. BL-067 Windows での手での確認 (最終仕様の 4 章)

### 3.1 環境と方法

- Windows 11 Pro for Workstations 10.0.26300 (x64)。watercooler-sub-Win が、`86a06fb` の複製から `CGO_ENABLED=0 go build -trimpath` で作った実行ファイル (版 `dev`、スキーマ 11)。Go 1.27.4 windows/amd64。`curl.exe` は Windows 付属のもの。Windows PowerShell 5.1.26100.10068 と PowerShell 7.7.0 (Store 版)。
- 新しい一時的なデータベースで、`user add admin1 --admin`、`bob`、`carol`。トークンは一時フォルダーのファイルにだけ置き、`curl -H @ファイル` で渡しました。
- サーバーは `serve --listen 127.0.0.1:18741 --trusted-proxy 127.0.0.1`。要求は `initialize`、`notifications/initialized`、`tools/call` の順 (プロトコルの版 `2025-11-25`)。

### 3.2 結果

16 項目は、前の案件の WSL の結果 (`../past/261208-remaining-backlog-validation.md` の 2.2) と一致しました。

| 確認 | 結果 |
|---|---|
| 1〜4 (`user allow-from` の正常と誤り、`user role local admin`、`user list` の見出しと値) | WSL と同じ (終了コード 0、2、1。見出し `NAME ROLE CREATED SESSIONS LAST_USED EXPIRES ALLOW_FROM`) |
| 5、6 (`admin_user_list` の管理者、member、local) | 管理者は成功 (4 件、トークンとハッシュなし)。carol と local は `only an administrator can use admin_user_list: ask the server administrator.` |
| 7〜10 (bob の `X-Forwarded-For` の 4 通り) | なしは 403 (接続元 `127.0.0.1`)、`192.0.2.5` は成功、`nope, 192.0.2.5` は成功、`192.0.2.5, nope` は 403 (接続元 `unknown`) |
| 11 (`alm_` の接頭辞のトークン) | 401。`WWW-Authenticate: Bearer error="invalid_token"` |
| 12〜15 (管理のツール) | `admin_user_remove` は `removed: false` で削除しない。local への `admin_user_allow_from` は予約ユーザーのエラー。`admin_user_expiry` (`1d`) は 1 日後。`198.51.100.9/24` は `198.51.100.0/24` に整えて保存し、その後の carol の直接の要求は 403 |
| 16 (ログ) | 拒否は 1 行ずつ、ユーザー名と接続元。`awm_` と `alm_` は 0 件。401 の要求はログに行がない (WSL でも同じ。2.2) |
| A (`--listen [::1]:18742`) | 許可を `127.0.0.1/32` にした bob は 403 (本文とログの接続元は `::1`)。制限のない admin1 は成功 |
| B (`http://localhost:18743/mcp`) | admin1 とトークンなし (local) のどちらも成功 |
| C (`user list`、Windows PowerShell 5.1 と PowerShell 7.7.0、ConPTY の 120 桁の画面) | 文字化けなし、2 つの表示は同じ、終了コード 0。出力はタブ区切り (このときのリファレンスの仕様) で、8 桁ごとのタブ位置で列がそろわない。Q-014 と Q-015 で、4 つの一覧のコマンドを列をそろえた表示に変えると決めた (4 章) |

- 片付け: 3 つのサーバーを止め、一時フォルダー (実行ファイル、データベース、トークンのファイル、ログ) を削除しました。ホストの設定は変えていません。

## 4. 一覧のコマンドの表示 (LADR-008)

- 変更: `user list`、`session list`、`memory list`、`message list` の出力を、2 つ以上の空白で列をそろえた形にしました (`cmd/agents-watercooler-mcp/table.go`)。空の値 (`shared` の `SCOPE_ID`) は `-` です。`message list --details` の受信者の行は、`SENT` の列まで字下げし、受信者の行どうしでそろえます。`text/tabwriter` は、受信者の行で列のまとまりが切れて行ごとに幅が変わるため、使いませんでした。
- 自動テスト: 既存のテストは、補助関数でそろえた出力をタブ区切りに戻して比べます。新しい試験 (`TestListCommandsAlignColumns`、`TestTableFlush`、`TestUntable`) で、4 つのコマンドの列の位置が見出しとそろうこと、出力にタブがないこと、受信者の行の字下げを確かめました。`go vet ./...` (Linux、`GOOS=windows`、`GOOS=darwin`) と `go test ./...` は成功しました。
- 手での確認: 2 章のデータベースで `user list` と `message list --details` を実行し、列がそろうことを目で確かめました (Linux x86_64、WSL 2)。
- 検証の基盤の `session list` の読み方を、空白で分ける形に直しました (`scripts/interactive/harness/scenarios/interactive.py`)。
- 文書: `docs/ja/reference.md` と `docs/en/reference.md` の 4 つのコマンドの出力の記載を変えました。
- コミット `56d6a30`。

## 5. 検証の基盤の変更 (最終仕様の 5 章と 6 章)

### 5.1 実装とレビュー

- Grok が途中まで実装し (利用者の指示で中止)、このセッションが引き継ぎました。
- Fable のレビューでは、重大な不具合の指摘はありませんでした。指摘と対処は次のとおりです。

| # | 指摘 | 対処 |
|---|---|---|
| 1 | `stack.txt` を開けない場合や、`--stack-after` が `inf`、`nan`、`1e30` の場合に、実行の全体が止まる | 値は 0 より大きく 1 週間以下でなければ使い方の誤り (終了コード 2)。準備の失敗は表示だけにして、シナリオは `stack.txt` なしで動かす |
| 2 | シナリオ 6 (1 回の実行) にモデルが付かないのに、`selected_model` を記録する | 1 回の実行にも `model_args` を付ける |
| 3 | 準備済みの判定が期限の直前のとき、待ちが走らずに準備できなかった扱いになる。待ちの間に CLI が終わっても準備済みとして戻る | 待ちを始めるとき、期限を待ちの上限まで延ばす。待ちの後に、終了していないことを確かめる |
| 4 | 走査の時間切れで、それまでに見つけたファイルの記録が消える | 見つけたパスを `token_left_in_partial` に残す (パスだけ) |
| 5 | `ready_settle` のコメントが動作と合わない | コメントを直す |

- シナリオのフォルダーの計算を `Result.folder` にまとめ、上限を過ぎなかったシナリオに空の `stack.txt` を残さないようにしました。
- 自己試験: 全 100 件が成功しました (Linux x86_64、WSL 2、Python 3.12.15)。コミット `76eaded`。

### 5.2 信頼の指定を外した Codex (Linux)

- 環境: Linux x86_64 (WSL 2、Oracle Linux Server 8.10)、Python 3.12.15、Codex 0.174.0。
- 方法: 確認用のスクリプト (セッション用の一時フォルダー) で Codex の定義を複製して `folder_args` を外し、新しい Git のリポジトリで `Agent.start` と 1 つの指示を実行しました。
- 結果: 準備済みの文字列 (`? for shortcuts`) を含む画面の後に「Trust this folder?」が出て、基盤が応答しました。準備済みまで 12.1 秒、指示の応答は完了しました (10.3 秒)。`~/.codex/config.toml` の信頼の記録は、7 件から 8 件になりました (取り除いていません)。
- 確認用のスクリプトの「問いを見たか」の判定は、画面の記録で空白が詰まっていたため、初回は偽になりました。判定を空白を除いた比較に直しました。基盤の応答には関係しません。

### 5.3 Windows の確認 (watercooler-sub-Win)

- 環境: Windows 11 (x64)、Python 3.14.3。対象のコミット 76eaded。
- 自己試験: 100 件で FAILED (errors=2、skipped=2)。エラーの 2 件 (`test_the_settle_runs_when_the_ready_text_comes_just_before_the_deadline`、`test_without_ready_settle_start_returns_at_the_ready_screen`) は、試験の本体の後の後片付けの `PermissionError [WinError 32]`。`AgentTest` の `tearDown` が一時フォルダーを消す時点で、`addCleanup` で登録した仮のエージェントの終了がまだ動いておらず、仮のエージェントの作業フォルダーを消せなかった。省略の 2 件は、これまでと同じ (POSIX だけの試験と、シンボリック リンクの試験)。
- 自己試験の修正: 一時フォルダーの後片付けを `setUp` で先に `addCleanup` に登録し、仮のエージェントの終了の後に動くようにした (コミット 71ba6cc)。Linux で `AgentTest` の 20 件が通過。Windows の再実行 (71ba6cc、pywinpty 3.1.2) は「Ran 100 tests」「OK (skipped=2)」で、省略は前と同じ 2 件。実行の前後で `%TEMP%` 直下の `tmp*` フォルダーの増加は 0 件。
- 信頼の指定を外した Codex (codex-cli 0.174.0): 起動 12.0 秒、問いを見た、応答の完了 9.2 秒。画面の記録の順序は、準備済みの文字列 (`Ask Codex to do anything` と `? for shortcuts`) の後に「Trust this folder?」と「Trust and continue」、その後に指示の文。Linux と同じ。`config.toml` の信頼の記録は 22 件から 23 件 (取り除いていない)。
- 6 つの CLI のシナリオ 1 (`verify.py run --scenarios 1 --model agy=claude-sonnet-5-5-medium`、76eaded から作った実行ファイル): 6 つとも `done`、`unverified` なし。agy の `selected_model` は `claude-sonnet-5-5-medium`、Kiro CLI は `auto`。版は agy 1.5.25、Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.122、Grok 1.0.106、Kiro CLI 3.9.0 (3.8.2 から自動で更新)。止まったシナリオはなく、`stack.txt` はできなかった。6 つの CLI の登録の残りは 0 件。
- Grok の実行は、利用の上限が近いため、watercooler-sub-Win が利用者の承認を得てから行った。

## 6. 要求を送っていない接続と停止 (LADR-009)

- 環境: Linux x86_64 (WSL 2、Oracle Linux Server 8.10)、Go 1.27.4。
- 方法: 新しい試験 `TestServeStopsPromptlyWithIdleNewConnection` (TCP で接続し、要求を送らずに停止) を、修正の有無で実行しました。`TestServeStopsPromptly` で始まる 2 つの試験を `-count=200` で繰り返しました。
- 結果: 修正なしでは、新しい試験が失敗しました (停止に 5.01 秒)。修正ありでは、2 つの試験の 200 回の繰り返しがすべて成功し、`go test ./...` と 3 つの OS 向けの `go vet ./...` も成功しました。

## 7. 物理的なキーボードでの Ctrl+C (最終仕様の 7 章)

- 環境: Windows 11 Pro for Workstations 10.0.26300 (26H2、UBR 10075)、Windows Terminal 1.25.3131.0、Windows PowerShell 5.1.26100.10068。実行ファイルは `main` の 6d68036 から watercooler-sub-Win が作った `windows-amd64` (版の表示は `agents-watercooler-mcp 6d68036`)。
- 方法: 利用者が、Windows Terminal の Windows PowerShell 5.1 のタブで `serve` を起動し、物理的なキーボードで Ctrl+C を押した。watercooler-sub-Win が画面の写しで確かめた。
- 確認 1 (参加なし、1 回): `shutting down (waiting up to 5s for joined sessions; press Ctrl+C again to stop now)` と `stopped` が表示され、すぐに止まった。`$LASTEXITCODE` は 0。
- 確認 2 (参加あり、2 回): 別のタブから `curl.exe` で `watercooler_join` を送って参加を作った後、1 回目と、すぐに 2 回目を押した。`shutting down ...` と `stopped (forced)` が表示され、`$LASTEXITCODE` は 0。
- PowerShell 7 では確かめていない。サーバーのプロセスは残っていない。
