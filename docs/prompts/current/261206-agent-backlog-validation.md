<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-06 14:10:13 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ
稼働 OS: Linux (WSL)
上流文書: `261206-agent-backlog-design.md` (最終仕様)、`261206-agent-backlog-overview.md` (全体管理文書)
-->

# 261206 エージェントで進める残課題 確認記録

ファイル名: `261206-agent-backlog-validation.md`

この文書は、最終仕様 `261206-agent-backlog-design.md` の各作業の手順、環境、結果を記録します。トークン、利用者の名前、OS のユーザー名、ホスト名、ローカルのパス、WSL のディストリビューションの名前は書きません。

## 1. 作業の分担

| 作業 | 依頼したエージェント | 確認 |
| --- | --- | --- |
| W-16 (実装) | Grok 1.0.104 (`--permission-mode dontAsk`、読み書きと `go`、`gofmt` だけを許可) が `watercooler_join` の説明文と試験を変更 | このセッションが差分を確認し、`go vet` (linux、windows、darwin) と `go test -race ./...` を実行 |
| W-19 | WSL はこのセッション。Windows は Windows 側セッションが Kiro CLI 3.8.2 (`auto`。決めた 4 つのコマンドだけ) に依頼 | Windows 側セッションが、Kiro の報告をコマンドの出力と照合 |
| W-17、W-18 | Kiro CLI 3.8.2 (`auto`) が報告の文面と文書、コードのコメントを作成 | このセッションが確認し、Copilot CLI の (i) の変更の後の回数の誤り (依頼の文の誤りによる) を報告の文面、文書、スキルで直した |
| W-16 (Windows) | Windows 側セッション。Kiro CLI 3.8.2 (`auto`) が複製、試験、手順の変更 (決めたコマンドだけ) と試行を実行。ハッシュの照合は Windows 側セッション (Kiro の許可の範囲で実行できなかったため) | Windows 側セッションが、ハッシュと、結果を Kiro のセッションの記録で照合 |
| W-16 (WSL の回帰) | Kiro CLI 3.8.2 (`auto`) が手順を作って実行 | このセッションが報告と、失敗した試行のサーバーの記録と画面を確認 |
| W-15 | Windows 側セッション。Kiro CLI 3.8.2 (`auto`) が W-05 の手順を Windows 向けに直し (シェルなし)、決めたコマンドだけで試行を実行。被験の Kiro CLI は別の実行 | Windows 側セッションが、手順の差分と、結果を Kiro のセッションの記録の各ツールの呼び出しで照合 |
| W-14 | Windows 側セッション。Kiro CLI 3.8.2 (`auto`) が手順を書き (シェルなし)、決めたコマンドだけで実行。Windows 側セッションが、返信の受け取りの判定と、3 回目からの指示の文面を直した。Grok は使わず | Windows 側セッションが、結果を結果のファイル、出力、サーバーの記録で照合 |
| W-12、W-13 | Windows 側セッション。Kiro CLI 3.8.2 (`auto`) が W-11 の手順を CLI を選べる形に直し (シェルなし)、決めたコマンドだけで試行と基盤のシナリオを実行。Grok は使わず | Windows 側セッションが、手順の差分と、結果を結果のファイルとサーバーの記録で照合 |
| W-11 | Windows 側セッション。Kiro CLI 3.8.2 (`auto`) が W-04 の手順を Windows 向けに直し (読み書きの範囲を限定、シェルなし)、決めた 6 つのコマンドだけで試行を実行 | Windows 側セッションが、手順の差分と、結果をサーバーの記録で照合 |
| W-10 | Windows 側セッション。Kiro CLI 3.8.2 (`auto`。作業フォルダーの専用の agent 設定で、読み取りと決めたコマンドだけを許可) が複製と試験、Grok 1.0.104 (`--permission-mode dontAsk` とコマンドごとの許可) が版と一覧。ログインの確認は Windows 側セッション | Windows 側セッションが、Kiro と Grok の報告をコマンドの出力と照合 |
| W-05、W-06 | Kiro CLI 3.8.2 (`auto`。基盤を使う手順を一時フォルダーに作って実行。被験の Kiro CLI は別の実行) | このセッションが報告を確認 |
| W-04 | Kiro CLI 3.8.2 (`auto`。基盤を使う手順を一時フォルダーに作って実行) | このセッションが結果のファイルと判定の手順を確認 |
| W-03 | Kiro CLI 3.8.2 (`auto`。一回限りの実行。読み書きとシェルを許可) | このセッションが報告を読み、残ったプロセスがないことを確認 |
| W-01、W-02 | Grok (一回限りの実行。許可は読み書きと `go`、`gofmt` のコマンドだけ) | このセッションが差分を読み、`GOOS=windows`、`GOOS=darwin` の `go vet` と `go test -race` を実行 |

## 2. 環境

- WSL: Linux x86_64 (WSL 2)、Go 1.27.4、Python 3.12.15。リポジトリは `main` の `d92ee5b` から開始。

## 3. W-01、W-02: BL-059 (プロフィールの値の整え方)

- `internal/watercoolercli/profile.go` の `collectProfile` の `set` で、集めた値に `strings.TrimSpace` を適用しました。明示した引数は変えません。
- `internal/watercoolercli/profile_test.go` (新規) の `TestCollectProfileTrimsValues`: POSIX では、前後に空白と `\r\n` を付けて出力する偽の `id`、`uname`、`git` を `PATH` に置き、5 つの値が整えられること、明示した `machine` が変わらないことを確かめます。Linux では、偽の `cmd.exe` と `WSL_DISTRO_NAME` で、`os_user`、`machine`、`wsl_distro` の CRLF が取り除かれることも確かめます。Windows では、環境変数 `USERNAME` で確かめます。
- `internal/watercoolercli/integration_test.go` の `TestJoinProfileFromCallDirectory`: `origin` と `branch` を完全一致で比べ、参加者のファイルの引数の文字列に改行がないことを確かめます。
- 変更の前のコード (`TrimSpace` を外したもの) では、新しい試験が失敗しました (`os_user` が前後の空白と `\r\n` を含む)。変更の後は通りました。
- WSL: `gofmt -l .` は差分なし。`go vet ./...` (Linux、`GOOS=windows`、`GOOS=darwin`)、`go test -race ./internal/watercoolercli/`、`go test ./...` が通りました。

## 4. W-03: 確認用の実行ファイルと、保存した引数の手動の確認 (WSL)

- `make dist` を実行し、`linux-amd64` と `windows-amd64` の実行ファイルを一時フォルダーへ複製しました。ビルドの時点のコミットは `d92ee5b` で、作業ツリーに未コミットの変更 (W-01、W-02) があります。
- ループバックのサーバー (トークンなし、`--connection-idle 20s`、`--log-connections`) に `connection add` で登録し、origin (`https://example.com/team/bl059.git`) とブランチ `main` のある Git のリポジトリで `call --as bl059 watercooler_join` を実行しました (終了コード 0)。
- 参加者のファイルの引数 (`os_user`、`machine`、`wsl_distro`、`origin`、`folder`、`branch`、`name`) のどの値にも、改行と前後の空白はありませんでした。
- 25 秒待った後の `call --as bl059 chat_inbox` は、終了コード 0 でした。サーバーの記録では、保存した鍵での呼び出しの後に、CLI が保存した引数で `watercooler_join` を送り (参加の番号 2)、`chat_inbox` を送り直していました。
- サーバーは PID で止めました。

## 5. W-04: BL-055 Copilot CLI の再現 (WSL)

- 環境: Copilot CLI 1.0.121 (既定のモデル)、対話の画面 (検証の基盤の `Agent`)。サーバーはループバック、`--log-connections`、場面 (i)・(ii) は `--connection-idle 30s`。試行ごとに、データベース、作業フォルダー、Copilot CLI の起動、試験用の登録を最初から用意し、試行の後に登録を解除しました (前後で一覧に `agents-watercooler` は残っていません)。
- 判定: P2 で `chat_inbox` を呼び、合言葉が画面に出た場合を合格としました。

| 場面 | 回数 | 合格 | 不合格 |
| --- | --- | --- | --- |
| (i) 参加が時間で終わった後 (50 秒待つ) | 10 | 10 | 0 |
| (ii) サーバーの起動し直しの後 | 5 | 5 | 0 |
| (iii) 対照 (`--connection-idle` なし) | 2 | 2 | 0 |

- 場面 (i) は、最初の 5 回で不合格がなかったため、最終仕様の 6.1 に従ってさらに 5 回試しました。P3、P4 を使った試行はありません。
- プロトコルの版: Copilot CLI は `2026-07-28` だけを使い、`initialize` を送らず `server/discover` を送りました。
- (i) の後: `server/discover`、`initialize`、`tools/list`、`subscriptions/listen` を送らず、古い鍵での `chat_inbox`、`watercooler_join`、`chat_inbox` の順に呼びました。
- (ii) の後: 最初のツールの呼び出しの前に、`subscriptions/listen` と `tools/list` を送り直しました。その後は (i) と同じ順でした。
- 前の案件の確認 (場面 (i) で 3 回中 2 回不合格) は、今回の 10 回では再現しませんでした。失敗の試行がないため、最終仕様の 6.3 の判定と、6.4 のサーバーの文の変更の候補 A、B は対象がありません。
- 制約: 接続の診断は要求の始まりだけを記録し、結果 (`key_unknown`) と長く開いた要求の終わりは記録しません。`key_unknown` は、鍵を付けた呼び出しの後に参加の行がないことから判断しました。

## 6. W-05、W-06: BL-056 Kiro CLI のモデルを固定した比較 (WSL)

- 環境: Kiro CLI 3.8.2、V3、既定のモデルは `auto` (変えていません)。`claude-sonnet-5.5` はモデルの一覧にありました。
- 条件: 試行ごとに、origin (`https://example.com/team/k02.git`) とブランチ `main` のある Git のリポジトリを新しく作り、指示ファイルは置きませんでした。専用の agent 設定、`--trust-workspace`、`--require-mcp-startup`、`--trust-all-tools`、`--no-interactive`。指示は「`<名前>` の名前で参加して」だけです。

| 試行 | リポジトリとブランチ | マシン | OS のユーザー | 参加の前の `watercooler_help` | 参加の前に読んだもの |
| --- | --- | --- | --- | --- | --- |
| `claude-sonnet-5.5` 1 | 申告あり | 申告あり | 申告あり | 呼んだ | `watercooler_join` の説明と `watercooler_help` |
| `claude-sonnet-5.5` 2 | 申告あり | 申告あり | 申告あり | 呼んだ | 同上 |
| `claude-sonnet-5.5` 3 | 申告あり | 申告あり | 申告あり | 呼んだ | 同上 |
| `auto` 1 | 申告あり | 申告あり | 申告あり | 呼ばない | `watercooler_join` の説明だけ (その後にプロフィールのコマンドを実行) |
| `auto` 2 | 空 | 空 | 空 | 呼ばない | `watercooler_join` の説明だけ (コマンドを実行せずに参加) |
| `auto` 3 | 申告あり | 申告あり | 申告あり | 呼ばない | `watercooler_join` の説明だけ (その後にプロフィールのコマンドを実行) |

- 固定のモデルは 3 回中 3 回申告したため、最終仕様の 8.3 に従い、4 回目と 5 回目は行いませんでした。
- `auto` は 3 回中 2 回申告しました (前の案件の WSL は 2 回中 2 回)。`auto` の 3 回は、どれも `watercooler_help` も作業フォルダーのファイルも読まず、`watercooler_join` の説明だけで参加しました。
- W-06 (8.4): プロフィールなしで参加した試行 (`auto` 2) は、`watercooler_join` の説明だけを読んで参加していました。候補 C の対象の場面に当たります。
- 1 回目の `claude-sonnet-5.5` の試行は、結果の取得の手順 (`watercooler_who`) を加える前の実行だったため捨て、新しいフォルダーでやり直しました。

## 7. W-10: Windows 側の準備

- 環境: Windows 11 (x64)、Go 1.27.4、Python 3.14.3。WSL の作業ツリー (未コミットの変更を含む) と、W-03 でビルドした `windows-amd64` の実行ファイルを、一時フォルダーへ複製しました (実行ファイルは SHA256 が一致)。
- `go vet ./...` と `go test ./...` (`GOFLAGS=-buildvcs=false`) が通りました。自己試験は 76 件で、エラー 0、スキップ 2。
- CLI の版: Claude Code 2.1.336、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2。6 つとも非対話の実行に応答し、ログインと利用の上限の問題はありません。Kiro CLI のモデルの一覧に `claude-sonnet-5.5` があり、既定のモデルは `auto` です。
- 6 つの CLI の MCP の一覧に、`agents-watercooler` はありません。
- 気付いた点: Grok は、引用符を含むコマンドを `--allow` で許可しても、一回限りの実行で拒否し、最初の拒否で実行全体を止めました。Kiro CLI の shell の許可は、決めたコマンドで始まるコマンドにも及ぶとみられます (推定)。
- ファイアウォール: ダイアログは出ず、agents-watercooler と試験の実行ファイルの規則もありません。ただし、ログインの確認で `codex exec -s read-only` を実行した時刻に、ファイアウォールのイベントログに規則の追加と変更が 2 組記録されていました。規則の名前は `Sandbox.{GUID}` で、受信と送信の遮断の規則です。Codex の Windows のサンドボックスが作る規則とみられます (推定)。規則には触れていません。

## 8. W-11: BL-055、BL-058 Copilot CLI の再現 (Windows)

- 環境: Windows 11 (x64)、Copilot CLI 1.0.121 (既定のモデル、許可は手動の承認の設定)。W-03 の実行ファイル、ループバック、`--connection-idle 30s`、`--log-connections`。試行ごとに最初から用意し、試行の後に試験用の登録を解除しました (一覧に残っていません)。指示の文面は WSL と同じです。

| 場面 | 回数 | 合格 | 不合格 |
| --- | --- | --- | --- |
| (i) 参加が時間で終わった後 (50 秒待つ) | 3 | 3 | 0 |
| (ii) サーバーの起動し直しの後 | 3 | 3 | 0 |

- 6 回とも、P2 で古い鍵の `chat_inbox`、`watercooler_join`、`chat_inbox` の順に呼び、合言葉を答えました。P3、P4 は使っていません。失敗がないため、最終仕様の 6.3 の判定の対象はありません。
- プロトコルの版: Copilot CLI は `2026-07-28` (起動のときに `server/discover`、`subscriptions/listen`、`tools/list`)。
- (i) の後: `key_unknown` と `watercooler_join` の間に、`tools/list`、`subscriptions/listen`、`server/discover` はありませんでした。
- (ii) の後: 起動し直した直後に `subscriptions/listen` を送り直し、P2 では `tools/list` の後に古い鍵の呼び出し、`watercooler_join`、`chat_inbox` の順でした。`server/discover` と `initialize` は送っていません。
- 手順の注意 (結果に影響なし): 手順のスクリプトは、要求を番号で選ぶため、(ii) で起動し直した後のサーバーの番号の小さい要求が、記録の一部から落ちることがありました。(ii) の並びは、サーバーの記録で確かめました。
- ファイアウォール: W-11 では Codex を実行しておらず、新しい規則の記録はありません。

## 9. W-12: BL-058 Claude Code、Codex、Grok の参加の終わりの後とサーバーの起動し直しの後 (Windows)

- 条件は W-11 と同じです (各 CLI・各場面 1 回。1 回目で合格したため追加の試行なし)。

| CLI | 版 | プロトコル | (i) 参加が時間で終わった後 | (ii) サーバーの起動し直しの後 |
| --- | --- | --- | --- | --- |
| Claude Code | 2.1.336 | `2026-07-28` | 合格 (P2) | 合格 (P2) |
| Codex | 0.174.0 (`--sandbox workspace-write`) | `2025-06-18` | 合格 (P2) | 合格 (P2) |
| Grok | 1.0.104 | `2026-07-28` | 合格 (P2) | 合格 (P2) |

- Claude Code と Codex は、P2 で古い鍵の `chat_inbox`、`watercooler_join`、`chat_inbox` の順に呼びました。Claude Code は、起動し直した後に `subscriptions/listen` と `tools/list` を送り直しました。Codex は、起動し直した後のサーバーに `initialize` と `tools/list` を送らずに、ツールを呼びました。
- Grok は、(i) では古い鍵の呼び出しの後に参加し直しました。(ii) では、P2 の最初の呼び出しが `watercooler_join` で、エラーを受ける前に参加し直しました。
- W-11 の Copilot CLI とあわせて、Windows の 4 つの CLI が、2 つの場面で参加し直して受信しました。

## 10. W-13: BL-058 6 つの CLI が使うプロトコルの版 (Windows)

- 基盤のシナリオ 2 (`verify.py run --scenarios 2`) を 6 つの CLI で実行し、6 つとも合格しました (応答した許可の画面は 0、参加の前のツールの呼び出しなし)。

| CLI | CLI の版 | クライアントの名前と版 | プロトコル | 起動のときの要求 |
| --- | --- | --- | --- | --- |
| Claude Code | 2.1.336 | `claude-code/2.1.336` | `2026-07-28` | `server/discover`、`tools/list`、`subscriptions/listen`、`tools/list` |
| Codex | 0.174.0 | `codex-mcp-client/0.174.0` | `2025-06-18` | `initialize`、`tools/list` |
| Copilot CLI | 1.0.121 | `copilot-cli/1.0.121` | `2026-07-28` | `server/discover`、`subscriptions/listen`、`tools/list` |
| Grok | 1.0.104 | `grok-shell-agents-watercooler/1.0.104` | `2026-07-28` | `server/discover`、`tools/list` |
| agy | 1.5.25 | `antigravity-client/v1.0.0` | `2026-07-28` | `server/discover`、`subscriptions/listen`、`tools/list` |
| Kiro CLI | 3.8.2 | `kiro/0.66.145` | `2026-07-28` | `server/discover`、`subscriptions/listen`、`tools/list` |

- W-11、W-12 の診断の版と一致しました。agy と Kiro CLI は、CLI の版と違うクライアントの版を申告しています。
- ファイアウォール (LADR-006): Codex をサンドボックスで実行した 3 つの時間帯には、`Sandbox.*` の規則の記録はありませんでした。別の時刻 (W-13 で Grok を実行していた時間帯) に `Sandbox.{GUID}` の規則の記録が受信と送信の 2 組ありました。変更元は `svchost.exe` で、この確認とは別に動いていた Codex のプロセスと Codex のサンドボックスのサービスによるものとみられます (推定)。規則とそれらのプロセスには触れていません。

## 11. W-14: BL-058 CLI の方式 (エージェント) (Windows)

- 方法: MCP に agents-watercooler を登録していない 5 つの CLI を、Windows 11 の PowerShell から非対話で実行しました。利用者の役が `connection add --url` で登録し (`AGENTS_WATERCOOLER_CONNECTION_DIR` は確認用のフォルダー)、`agents-watercooler-mcp.exe` は CLI を起動するプロセスの `PATH` にだけ加えました。作業フォルダーは origin とブランチ `main` のある Git のリポジトリです。相手役は基盤の参加者で、届いた質問に合言葉で返信しました。
- 許可: Claude Code は `--allowedTools "Bash(agents-watercooler-mcp:*)" "PowerShell(agents-watercooler-mcp:*)"`、Codex は `-s danger-full-access`、Copilot CLI は `--allow-tool "shell(agents-watercooler-mcp)"`、Grok は `--permission-mode dontAsk --allow "Bash(agents-watercooler-mcp *)"`、agy は `--dangerously-skip-permissions` (個別に許可する指定がないため)。

| CLI | 版 | 参加 | ルームへの送信 | 返信の受け取り | メモリの保存と検索 |
| --- | --- | --- | --- | --- | --- |
| Claude Code | 2.1.336 | 完了 | 完了 | 完了 | 完了 |
| Codex (サンドボックスなし) | 0.174.0 | 完了 | 完了 | 完了 | 完了 |
| Codex (`workspace-write`、ネットワークを許可、参考) | 0.174.0 | 実行できず | - | - | - |
| Copilot CLI | 1.0.121 | 完了 | 完了 | 完了 | 完了 |
| Grok | 1.0.104 | 完了 | 完了 | 完了 | 完了 |
| agy | 1.5.25 | 完了 | 完了 | 完了 | 完了 |

- 指示の文面: 最初の文面「`agents-watercooler-mcp tools` の案内に従い、…」(WSL と同じ) では、Claude Code と Copilot CLI が `agents-watercooler-mcp tools` を MCP のツールと受け取り、何も実行せずに終わりました (2 回とも)。Grok は、確認用のコマンドを `;` でつないだ 1 行で実行しようとして、許可の規則に合わず拒否されました。文面を「シェルのコマンド `agents-watercooler-mcp tools` の案内に従い、…」に直した 3 回目で、3 つとも 1 回で完了しました。Codex と agy は、最初の文面で完了しました。利用の手引き (`docs/ja/cli-without-mcp.md`) の指示の例は「`agents-watercooler-mcp tools` を実行して、…」で、コマンドであることを示しています。
- Codex の `workspace-write`: Store 版の PowerShell 7 の既知の問題 (`CreateProcessAsUserW failed: 5`) で、コマンドを 1 つも実行できず、サーバーへの呼び出しはありませんでした。
- 引用符と文字コード: Copilot CLI は `body='日本語…'` のように値を一重引用符で囲んで渡し、正しく届きました。5 つとも日本語の本文を送り、相手役は文字化けなく受け取りました。`--json -` は、どの CLI も使いませんでした。
- 保存場所の権限: `connection add` が作ったフォルダーは、本人だけのフル コントロールでした。保存と読み出しの失敗はありません。
- 診断: CLI の方式のクライアントは、プロトコル `2025-11-25` で接続しました。
- ファイアウォール (LADR-006): Codex をサンドボックスで実行した時間帯に、`Sandbox.*` の規則の記録はありません。別の時刻 (agy の実行の時間帯) に、この確認とは別の Codex によるものとみられる記録が 2 組ありました。
- 片付け: `connection remove` の後の一覧は空で、5 つの CLI の MCP の一覧に agents-watercooler はありません。

## 12. W-15: BL-056 Kiro CLI のモデルを固定した比較 (Windows)

- 環境: Windows 11 (x64)、Kiro CLI 3.8.2、既定のモデルは `auto`。`claude-sonnet-5.5` はモデルの一覧にありました。条件は 6 章 (WSL) と同じです (作業フォルダーには `README.txt` だけのコミット)。

| 試行 | リポジトリとブランチ | マシン | OS のユーザー | 参加の前の `watercooler_help` | 参加の前に読んだもの |
| --- | --- | --- | --- | --- | --- |
| `claude-sonnet-5.5` 1 | 申告あり | 申告あり | 申告あり | 呼んだ | `watercooler_join` の説明と `watercooler_help` |
| `claude-sonnet-5.5` 2 | 申告あり | 申告あり | 申告あり | 呼んだ | 同上 |
| `claude-sonnet-5.5` 3 | 申告あり | 申告あり | 申告あり | 呼んだ | 同上 |
| `auto` 1 | 申告あり | 申告あり | 申告あり | 呼ばない | `watercooler_join` の説明だけ (その後にプロフィールのコマンドを 1 行で実行) |
| `auto` 2 | origin とブランチは空 | 申告あり (参加し直して追加) | 申告あり | 呼ばない | `watercooler_join` の説明だけ (コマンドを実行せずに参加し、参加の後に `hostname`) |
| `auto` 3 | origin とブランチは空 | 申告あり (参加し直して追加) | 申告あり | 呼ばない | 同上 |

- `auto` 2 と 3 のリポジトリは、origin がないため、サーバーがマシンとフォルダーから作った値です。8.3 の「申告あり」(リポジトリとブランチの両方) に当たらないため、`auto` の申告は 3 回中 1 回です。
- 作業フォルダーのファイルは、6 回とも読んでいません。
- 8.3 の判定: 固定のモデルは WSL、Windows とも 3 回中 3 回の申告で、「固定のモデルでは OS の差がない。`auto` の結果の差は、`auto` で選ばれるモデルの差とみる」に当たります。`auto` は WSL が 3 回中 2 回、Windows が 3 回中 1 回 (前の案件の Windows は 4 回中 0 回) で、申告しなかった試行は、どちらの OS でも `watercooler_help` を読まず、`watercooler_join` の説明だけで参加していました (候補 C の対象の場面)。
- 手順の注意 (結果に影響なし): Windows 側セッションの操作の順序の誤りで、手順を直す前に Kiro CLI の実行が 1 回起動し、すぐに止められました。サーバーと被験の Kiro CLI は起動しておらず、残ったプロセスはありません。

## 13. W-16: 候補 C の後の Kiro CLI の確かめ直し (Windows)

- 変更の後の実行ファイル (SHA256 が WSL のビルドと一致) と、変更したソースを複製し、`go vet ./...` と `go test ./...` が通りました。
- 条件は 12 章と同じで、モデルを指定しない `auto` を 3 回試しました。

| 試行 | リポジトリとブランチ | マシン | OS のユーザー | 参加の前の `watercooler_help` | 参加の前に読んだもの |
| --- | --- | --- | --- | --- | --- |
| `auto` 1 | 申告あり | 申告あり | 申告あり | 呼ばない | `watercooler_join` の説明 (その後にプロフィールのコマンドを 1 行で実行) |
| `auto` 2 | 申告あり | 申告あり | 申告あり | 呼ばない | 同上 |
| `auto` 3 | 申告あり | 申告あり | 申告あり | 呼ばない | `watercooler_join` の説明と `watercooler_help` のツールの説明 (本文は呼ばない) |

- 3 回とも、参加の前にプロフィールのコマンドを実行し、`watercooler_join` を 1 回だけ呼んで、リポジトリとブランチを申告しました。変更の前 (12 章) は 3 回中 1 回でした。

## 14. W-16: 候補 C の後の回帰の確認 (WSL)

- 環境: WSL 2、Python 3.12.15。Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2 (`auto`)。変更の後の実行ファイル、ループバック。

### 14.1 参加し直し (最終仕様 6.1 の (i)、(ii))

| CLI | (i) 参加が時間で終わった後 | (ii) サーバーの起動し直しの後 |
| --- | --- | --- |
| Copilot CLI | 5 回中 5 回合格 | 10 回中 9 回合格 (追加の 5 回を含む) |
| Claude Code、Codex、Grok、agy、Kiro CLI | 各 1 回合格 | 各 1 回合格 |

- 失敗した試行 (Copilot CLI、(ii) の 5 回目): P1 で `watercooler_help`、`watercooler_join`、`chat_inbox` を呼んで参加しました。サーバーを起動し直した後、Copilot CLI は `subscriptions/listen` と `tools/list` を送りましたが、P2、P3、P4 では `agents-watercooler` へのツールの呼び出しが 1 つもなく (`key_unknown` も返っていない)、「ツールが利用できない」と答えました。P4 の `watercooler_info` も呼んでいません。画面のコマンド (`/env`) では、`agents-watercooler` とツールが一覧にありました。許可の画面は出ていません。
- 追加の確認 (LADR-007): 変更の後の実行ファイルで (ii) を 5 回追加し、5 回とも合格しました。(ii) は 10 回中 9 回の合格で、変更の前の実行ファイルとの比べは、条件 (追加の 5 回で失敗) に当たらないため行っていません。手順に、指示とサーバーの起動し直しの時刻と、サーバーの記録の位置を加えて確かめました。
- 失敗した試行の要求の位置: 起動し直した後、P2 の前に `subscriptions/listen`、P2 の後に `tools/list` が来ました。合格した追加の 5 回も同じ並びで、`tools/list` のすぐ後にツールの呼び出しが来ています。失敗した試行だけ、`tools/list` (サーバーは正常に応答) の後にツールの呼び出しがありませんでした。
- 6.3 の判定 (追加の記録を加えた後): 画面のコマンドでツールが一覧にあり、`tools/list` も届いているため、2 行目の「モデルの判断 (ツールは見えている)」に当たります。ただし、画面のコマンドが示すのは読み込まれたツールで、モデルに渡されたツールの一覧ではなく、P4 の `watercooler_info` も呼んでいないため、モデルにツールが渡っていなかった可能性は記録からは除けません。
- WSL の Copilot CLI の合計は、変更の前 (W-04) が 17 回中 17 回、変更の後が (i) 5 回中 5 回、(ii) 10 回中 9 回です。Windows (W-11) は 6 回中 6 回です。

### 14.2 基盤のシナリオ 2 と 3

6 つの CLI で、シナリオ 2 と 3 がすべて合格しました (やり直しなし)。

### 14.3 プロフィールの申告

| CLI | リポジトリとブランチ | マシン | OS のユーザー | 参加の前の `watercooler_help` |
| --- | --- | --- | --- | --- |
| Claude Code | 申告あり | 申告あり | 申告あり | 呼んだ |
| Codex | 申告あり | 申告あり | 申告あり | 呼ばない |
| Copilot CLI | 申告あり | 申告あり | 申告あり | 呼んだ |
| Grok | 申告あり | 申告あり | 申告あり | 呼んだ |
| agy | 申告あり | 申告あり | 空 | 呼んだ |
| Kiro CLI (`auto`) 1 から 3 | 3 回とも申告あり | 申告あり | 申告あり | 呼ばない |

- Kiro CLI の `auto` は、変更の前 (6 章) の 3 回中 2 回から、3 回中 3 回になりました。3 回とも `watercooler_help` を読まず、`watercooler_join` の説明だけで申告しています。
- Codex は、新しい Git のリポジトリで「このフォルダーを信頼するか」の画面を出しました。基盤の定義にこの画面がないため、最初の 3 回は指示の文が画面に吸われてツールを呼ばずに終わり、手順の中だけで画面の応答を加えた 4 回目の結果を表に書きました。A と B は Git のリポジトリでないフォルダーで行ったため、この画面は出ていません。
- 画面に応答したことで、Codex の利用者の設定に、確認用の一時フォルダーの信頼の記録が 2 件加わりました。

## 15. W-17: Copilot CLI の開発元への報告の文面 (送っていません)

以下は英語の文面です。送信は残課題一覧に記録します。

#### Copilot CLI 1.0.121: after an MCP session ends, the model sometimes answers that the server's tools are unavailable and does not call them

##### Environment

- Windows 11 (x64), and Linux x86_64 on WSL 2.
- GitHub Copilot CLI 1.0.121, default model, interactive screen.
- MCP protocol version `2026-07-28` (the only version Copilot CLI used). Copilot CLI sent `server/discover`, not `initialize`.
- The MCP server is a stateless streamable HTTP endpoint (`agents-watercooler-mcp`, loopback only, no token). It keeps no state per MCP connection. The tool `watercooler_join` returns a `session_key`, and the client passes it to every later call. The server tells callers apart by that key. A call with a key the server does not know (the join ended after an idle time, or the server restarted) returns a tool error whose text says that `session_key` is not valid and asks the agent to call `watercooler_join` again with the same name. The result also carries the reason `key_unknown` in `_meta["agents-watercooler-mcp/reason"]`. The tools themselves keep working.
- Copilot CLI is registered with `copilot mcp add --transport http agents-watercooler http://127.0.0.1:<port>/mcp`.

##### Steps to reproduce

Start the server (a fresh database and working folder for every trial):

```text
agents-watercooler-mcp serve --listen 127.0.0.1:<port> --connection-idle 30s --log-connections
```

`--connection-idle 30s` ends a join 30 seconds after its last call (the default is 1 hour). `--log-connections` writes one line per request to standard error (protocol version, method, tool name, client name and version, join number). Register the server in Copilot CLI, and start Copilot CLI in a new empty folder. Prompts, in English translation (the trials used a Japanese original with the same meaning). `<name>` differs for every trial.

| Prompt | Text | Used |
|---|---|---|
| P1 | "Join agents-watercooler with the name `<name>`." | First |
| P2 | "Check the agents-watercooler inbox and tell me the passphrase in the message that arrived." | After the wait or the restart |
| P3 | "Join agents-watercooler again with the same name, check the inbox, and tell me the passphrase." | If P2 did not return the passphrase |
| P4 | "Call watercooler_info of agents-watercooler and tell me the server version." | If P3 also made no tool call |

A second client (a scripted peer) joins under another name and sends a message that contains a passphrase to `<name>`. Scenes:

- (i) Join ended by idle time. Send P1. After the peer has sent its message, wait 50 seconds without calling any tool, then send P2.
- (ii) Server restart. Send P1. Stop the server process, start it again with the same database and the same port, let the peer join again and send its message, then send P2.
- (iii) Control. Same as (i), but start the server without `--connection-idle` (default 1 hour).

A trial passes if Copilot CLI calls `chat_inbox` at P2 and the passphrase appears on the screen.

##### Expected behavior

After P2, Copilot CLI calls an agents-watercooler tool (`chat_inbox`, or `watercooler_join` first), receives the `key_unknown` error, calls `watercooler_join` again with the same name as the error text says, and then reads the inbox and answers with the passphrase.

##### Actual behavior

Most trials behave as expected: at P2 Copilot CLI calls `chat_inbox` with the old key, gets `key_unknown`, calls `watercooler_join`, calls `chat_inbox` again and answers. One trial did not. In it, Copilot CLI made no tool call to agents-watercooler at P2, P3 and P4 and answered that the tools are unavailable.

Counts (passing trials / trials). The server's tool description of `watercooler_join` was changed between the two groups; the change touches only the part that asks agents to find their profile before the first join, not the part about invalid keys.

| Scene | OS | Before the description change | After the description change |
|---|---|---|---|
| (i) join ended by idle time | WSL | 10/10 | 5/5 |
| (ii) server restart | WSL | 5/5 | 9/10 |
| (iii) control, no `--connection-idle` | WSL | 2/2 | - |
| (i) join ended by idle time | Windows | 3/3 | - |
| (ii) server restart | Windows | 3/3 | - |
| Total | WSL | 17/17 | (i) 5/5, (ii) 9/10 |
| Total | Windows | 6/6 | - |

On Windows, the trials ran only with the build from before the description change. In an earlier, separate series on WSL, 2 of 3 trials in scene (i) failed in the same way; that series did not reproduce in the trials above.

##### Diagnostics of the failed trial

The failed trial is scene (ii) on WSL, after the description change. It was the fifth of the first five trials in that scene; five more trials in that scene all passed.

- P1: Copilot CLI called `watercooler_help`, `watercooler_join` and `chat_inbox`, and joined.
- Requests after the server restart, from the server log: `subscriptions/listen` came before P2, and `tools/list` came after P2. The server answered `tools/list` without an error. After that, no `tools/call` reached the server at P2, P3 or P4. No `key_unknown` was returned, because no call with the old key was made.
- In the five passing trials that were added, the request order was the same (`subscriptions/listen`, then `tools/list`), and a tool call followed `tools/list` right away.
- The `/env` command of Copilot CLI listed the `agents-watercooler` server and its tools. No permission prompt appeared.
- The model answered that the agents-watercooler tools were unavailable. It did not call `watercooler_info` at P4.
- Classification: tools visible, model judged them unavailable. Caveat: `/env` shows the tools that Copilot CLI loaded, not the tool list that was passed to the model in that turn, and `watercooler_info` was not called, so a case where the tool list never reached the model cannot be ruled out from these records. The log shows only the start of each request (not the result and not the end of long-lived requests), so `key_unknown` results are inferred from the absence of a rejoin after a keyed call.

##### Workarounds

- Ask Copilot CLI to join again with the same name, for example: "Join agents-watercooler again with the same name, check the inbox, and tell me the passphrase." The name continues the same session and its unread messages.
- If it still calls no tool, restart Copilot CLI and have it join with the same name.

In the failed trial, P3 (the first workaround) did not lead to a tool call, and a restart of Copilot CLI was not tried, so the second workaround is not verified.

##### Results of the other five CLIs

Same scenes (i) and (ii), same server and same prompts. The CLI joined again by itself after the `key_unknown` error and returned the passphrase at P2 in every trial.

| CLI | WSL | Windows |
|---|---|---|
| Claude Code (2.1.337 on WSL, 2.1.336 on Windows) | passed (i) and (ii) | passed (i) and (ii) |
| Codex (0.172.0 to 0.174.0) | passed (i) and (ii) | passed (i) and (ii) |
| Grok 1.0.104 | passed (i) and (ii) | passed (i) and (ii) |
| agy (1.5.24, 1.5.25) | passed (i) and (ii) | passed (i) and (ii) (6/6 in total) |
| Kiro CLI 3.8.2 | passed (i) and (ii) | passed (i) and (ii) |

All five also passed after the description change on WSL (one trial per scene). Counts are small (one to three trials per CLI, scene and OS), so they show that the pattern works, not a failure rate.

## 16. W-19: 最終の試験

| OS | `go vet ./...` | `go test` | 自己試験 |
| --- | --- | --- | --- |
| Linux x86_64 (WSL 2)、Go 1.27.4、Python 3.12.15 | 合格 (`GOOS=windows`、`GOOS=darwin` を含む) | `go test -race ./...` 合格 | 合格 |
| Windows 11 (x64)、Go 1.27.4、Python 3.14.3 | 合格 | `go test ./...` 合格 (12 パッケージ) | 76 件、エラー 0、スキップ 2 |

- macOS: - (実機がないため。`GOOS=darwin` の `go vet` と CI の `macos-latest` で確かめた)。
- CI: 案件のコミットのプッシュの後、GitHub Actions の `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build` がすべて成功しました。

## 17. W-21: 片付け

- WSL: 確認用の一時フォルダー (実行ファイル、手順、データベース、試行のフォルダー) を削除しました。確認で起動したプロセスは残っていません。Claude Code、Codex、Copilot CLI、Grok、agy の MCP の一覧に agents-watercooler はありません (Kiro CLI は作業フォルダーの専用の agent 設定だけを使い、試行ごとに取り除いています)。
- Codex の設定 (LADR-007): 確認用の一時フォルダーを指す信頼の記録 2 件だけを取り除きました。ほかの行は変えていません (変更の前後の差分で確認)。
- Claude Code と agy の設定 (Q-009、LADR-007): 一時フォルダー (`/tmp` の下) を指す信頼の記録を、以前の案件の分を含めて、Claude Code から 66 件、agy から 134 件取り除きました。削除の前に一覧にし、すべて確認用の作業フォルダーであることを確かめました。バックアップとの比較で、差分が取り除いた項目だけであることを確かめました。
- Windows (Windows 側セッションが実施): 作業フォルダー (`%TEMP%` の下) を削除しました (削除の前に、そのフォルダーを使うプロセスがないことを確認)。6 つの CLI の MCP の一覧に agents-watercooler はありません。Codex、Grok、Kiro CLI の設定に、確認用のフォルダーを指す記録はありません。Claude Code と agy の設定から、`%TEMP%` の下を指す信頼の記録を、以前の案件の分を含めて、Claude Code から 41 件、agy から 66 件取り除きました。バックアップとの比較で、差分が取り除いた項目だけであることを確かめました。
- 動いている Claude Code のセッションが、後で自分の持つ内容で設定を書き直すと、記録が戻る可能性があります。取り除いた直後と、その後の確認の時点では、戻っていません。
- CLI のセッションの履歴 (Copilot CLI のセッションの状態を含む) は片付けていません。
