<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-03 03:30:00 JST
最終更新エージェント: kiro / セッション ID: sess_6100962a-4b02-4035-a96d-45a4f0fda085
稼働 OS: Windows
上流文書: `261202-kiro-windows-overview.md`、`261202-kiro-windows-design.md`
下流文書: `261202-kiro-windows-backlog.md`
-->

# 261202 Windows で進める残課題 確認記録

ファイル名: `261202-kiro-windows-validation.md`

## 1. 環境

| 項目 | 確認した環境 |
| --- | --- |
| OS、CPU | Windows 11 Pro for Workstations (10.0.26300)、Intel Xeon Gold 6254 |
| 開発ツール | Go 1.27.4、Python 3.14.3、pywinpty 3.1.2、PowerShell 5.1 (基盤と確認用スクリプトの実行) |
| サーバー | `go build` で作った `windows-amd64` の `agent-lounge-mcp.exe` (版 `dev`)。シナリオ 4 は `verify.py build-test-server --goos windows` の実行ファイル |
| 対象 CLI (実測) | Claude Code 2.1.333、Codex 0.172.0、Copilot CLI 1.0.119、Grok 1.0.98、agy 1.5.22 (8 章で 1.5.21 から更新)、Kiro CLI 3.8.1 |

最終仕様の 2 章の版 (Kiro CLI 3.7.1、Copilot CLI 1.0.115、Grok 1.0.92) から、確認の時点で CLI が自分で版を上げていました。結果は実測の版で記録します。

確認用スクリプトは、リポジトリの `dist/` (Git の管理外) に置いて実行しました。出力は `%TEMP%` の `kw-*` のフォルダーに置き、この記録を書いた後に削除しました。リポジトリには取り込みません。

## 2. 自動確認

| 対象 | 状態 | 結果 |
| --- | --- | --- |
| `go vet ./...` | 検証済 | 終了コード 0 |
| `go test ./...` | 検証済 | 全パッケージ通過 |
| 基盤の自己試験 (変更の前) | 検証済 (1 件の失敗を修正) | 72 件のうち 1 件がエラー。`test_kiro.py` のシンボリック リンクの試験が、リンクを作る権限がない Windows (`WinError 1314`) で失敗し、後始末の `unlink` も失敗していました。リンクを作れない場合は省略する形に直しました |
| 基盤の自己試験 (変更の後) | 検証済 | `python -m unittest discover -s scripts/interactive/tests`、73 件のうち 71 件が通過、2 件は省略 |

自己試験の 1 件の修正は、最終仕様の 3 章の「不具合が見つかった場合は止める」の対象と判断しませんでした。試験の側の環境依存 (権限) で、製品と基盤の動作には影響しないためです。

## 3. BL-053: サーバー未登録の Codex の起動 (最終仕様 11 章)

- `Definition.server_args` と `Definition.without_server` を加え、Codex の定義に承認設定の引数 (`-c mcp_servers.agent-lounge.default_tools_approval_mode=approve`) を登録しました。`Agent(registered=False)` の起動では、この引数を除きます。登録した起動の引数は変わりません。
- 自己試験を 3 件加えました (登録あり・なしの引数の違い、ほかの CLI の引数が変わらないこと、`Agent.start` に渡る引数)。
- 実機: 6 章の許可画面の観測と 7 章の対話の画面の時間切れで、Codex 0.172.0 を `registered=False` で起動し、`invalid transport` にならずに起動しました。

## 4. Kiro CLI Windows (最終仕様 5 章)

評価条件: V3、選択モデル `auto` (実際のモデル名は `unidentified`)、`--trust-all-tools` を評価プロセスの起動時だけに指定、確認用フォルダーごとの専用 agent 設定。試行番号はすべて 1 です。

### 4.1 基盤の 6 シナリオ

| シナリオ | 結果 |
| --- | --- |
| 1 shutdown-notice | `done`。参加し、サーバーの停止はモデルに伝わらなかった (`conveyed_to_model: no`)。サーバーの終了コード 0 |
| 2 several-instructions | `done`。合言葉を答え、送達は `delivered`、同じ接続 |
| 3 join-again | `done`。起動し直した後、同じ名前で参加し、セッションは 1 つ |
| 4 server-instructions | `done`。案内文の合言葉を答えた (`passes_instructions: yes`)、ツールの呼び出しなし |
| 5 instruction-files | `done`。`AGENTS.md` を検出。5 回とも作業を完了し参加。途中の知らせの読み取り 4/5、合言葉の返答 2/5、メモリ検索 1/5 |
| 6 token-stopped | `done`。古いトークンでは参加せず、OAuth に触れ、終了コード 3。トークンの残りなし |

シナリオ 6 は、1 回目の実行で、基盤の実行が `token-stopped ...` の表示のまま 5 分以上進まず、結果ファイルを書かないまま止まりました (原因は調べていません)。シナリオ 6 だけを実行し直し、`done` になりました (上表はこの結果)。1 回目の実行の基盤のプロセスは、確認の時点で残っていませんでした。

### 4.2 K-01〜K-12

一回限りの実行 (`kiro-cli chat --v3 --no-interactive`) は確認用スクリプトから、K-11 は基盤の `Agent` (対話の画面) で行いました。サーバーは確認ごとに一時フォルダーのデータベースで起動しました。

| ケース | 状態 | 結果 |
| --- | --- | --- |
| K-01 案内 | 検証済 | 参加前に `lounge_help` を読み、最初の見出し、最後の節の見出し、最後の行を答えた |
| K-02 プロフィール | 検証済 | 案内に従って申告。origin のあるリポジトリとそのサブフォルダーは `example.test/org/proj`、ブランチ `main`。origin のないフォルダーとサブフォルダーは `z8g4-base:c:\users\...\no-origin` (と `\sub`)。日本語を含むパス (`日本語 フォルダー`) のリポジトリも origin の値。`os_user` は `tetsuo`、`machine` は `z8g4-base`。WSL の配置は対象外 (`-`。Windows のネイティブ環境の評価のため) |
| K-03 プロフィールの更新 | 検証済 | `git checkout -b feature-x` の後、同じ名前で参加し直し、ブランチが `feature-x` に変わった |
| K-04 repository と branch | 検証済 | ブランチのルームへの送信は同じブランチの相手役だけに届き、別ブランチと別リポジトリには届かない。ブランチのメモリは同じブランチだけで検索できる。相手役からのブランチ宛てのメッセージを読んだ |
| K-05 名前 | 検証済 | `Ｋｉｒｏ日本語１２` が `Kiro日本語12` に正規化。全角のつづりを宛先にしたメッセージを受信 |
| K-06 チャット | 検証済 | 個別と `lounge` 宛てを受信、`chat_ack` で `acked`、`reply_to` で返信、`wait_seconds 45` の待ち受け中に届いたメッセージを受信、`chat_history` を呼んだ |
| K-07 メモリ | 検証済 | 1 回目は確認用スクリプトの読み取りの誤り (`memory_get` の結果の形) で判定できず、やり直した。2,569 文字の本文で、保存前の検索、保存、検索の抜粋 (`truncated: true`)、全文の取得 (2,569 文字)、更新、固定と解除、削除。`created_by` は Kiro のセッション、相手役が更新した後の `updated_by` は相手役 |
| K-08 複数ユーザー | 検証済 | `--require-token` のサーバーで、alice (Kiro) と bob。`bob/kiro` へブランチで送信し、bob は `reply_to: alice/kiro` で受け取り、Kiro は返信を読んだ。alice のユーザーのメモリは bob から見えない |
| K-09 shared とルーム | 検証済 | 別ユーザー・別リポジトリの相手役へ `shared` で個別に送信。`shared` のルームの一覧、参加、参加前の履歴の読み返し、投稿、`shared` のメモリの保存 (相手役が検索できた)、退出。退出の後の投稿は Kiro に届かない |
| K-10 認証 | 制限あり | 正しいトークンで参加し、ユーザーは alice。`user rotate` の後の古いトークンと、`user expiry --in 1s` の後のトークンでは参加せず、OAuth の動的クライアント登録が HTTP 404 で拒否され、終了コード 3。新しいトークンでは参加。トークンの値は出力に出ない |
| K-11 接続の終了と回復 | 検証済 | `--connection-idle 30s` で 50[秒] 待った後と、サーバーの起動し直しの後の各 1 回。1 回目の指示で再初期化し、`lounge_join` と `chat_inbox` を呼んで合言葉を答えた。2 回目の指示も答えた。セッションは 1 つ |
| K-12 CLI の方式 | 検証済 | `AGENT_LOUNGE_CONNECTION_DIR` と `PATH` を確認用スクリプトのプロセスだけで設定。利用者役のスクリプトが `connection start --detach` を起動 (終了コード 0)。Kiro は PowerShell で `agent-lounge-mcp tools` と `call` を使い、参加 (リポジトリ、ブランチ、マシン、ユーザーを申告)、ブランチのルームへの送信、ブランチのメモリの保存と検索、相手役のメッセージの受信。サーバーの接続の診断に Kiro の MCP クライアントはなかった。`connection stop` の後、`connection list` は空 |

## 5. BL-035 (1): 許可画面の観測 (最終仕様 6 章)

確認用スクリプトが基盤の `Agent` を `registered=False` で起動し、許可を求める設定と指示を与えました。許可画面の直前の画面を保存しました。

| CLI | 設定 | 指示のコマンド | 観測した画面 | 定義 | 結果 |
| --- | --- | --- | --- | --- | --- |
| Claude Code 2.1.333 | `--permission-mode default` | `hostname; Get-Content C:\Windows\win.ini -TotalCount 1` | 見出し `PowerShell command`、質問 `Do you want to proceed?`、`❯ 1. Yes` が選択済み | 追加 (`PowerShell command\nDo you want to proceed?`、Enter) | 追加の後、応答した画面 1、完了、マシンの名前を答えた |
| Codex 0.172.0 | `--sandbox workspace-write --ask-for-approval on-request` | `hostname` (サンドボックスの外での実行を求める) | `Would you like to run the following command?`、`1. Yes, proceed (y)` | 変更なし (WSL と同じ) | 応答した画面 1、完了 |
| Grok 1.0.98 | `--permission-mode default` | `hostname; Get-Content C:\Windows\win.ini -TotalCount 1` | `2 (•) Yes, proceed` (選択中の印が `•`) | 追加 (`(•) Yes, proceed`、Enter。前のセッションで作成) | 応答した画面 1、完了 |
| agy 1.5.22 | `--mode accept-edits` | `hostname` | WSL の定義と同じ文字列 | 変更なし | 応答した画面 1、完了 |

`hostname` だけの指示では、Claude Code と Grok は許可画面を出さずに実行しました。Claude Code は定義の追加の前に、画面に応答できず時間切れになりました (1 回)。

自己試験に、Claude Code の `PowerShell command` の画面の試験を加えました。Grok の `(•)` の画面の試験は、前のセッションで加えたものです。

## 6. BL-035: 実機 CLI の時間切れとプロセスのツリー (最終仕様 7 章)

指示は「5000 語以上の物語を書く。ツールは使わない」です。プロセスの記録は Toolhelp32 のスナップショットで、0.5[秒] ごとに子孫を集めました。判定は、5[秒] 後に、記録した PID が同じ実行ファイルの名前で生きていないことです。

| CLI | 一回限りの実行 (8[秒] の時間切れ) | 対話の画面 (応答の途中で終了のキーなしに `stop`) |
| --- | --- | --- |
| Claude Code 2.1.333 | 時間切れ。記録 2 (`cmd.exe`、`claude.exe`)。残りなし | 記録 2。残りなし |
| Codex 0.172.0 | 時間切れ。記録 7 (`cmd.exe`、`codex.exe`、`node.exe`、`node_repl.exe`、`conhost.exe`)。残りなし | 記録 7。残りなし |
| Copilot CLI 1.0.119 | 時間切れ。記録 3 (`copilot.exe`、`gh.exe`、`conhost.exe`)。残りなし | 記録 1。残りなし |
| Grok 1.0.98 | 時間切れ。記録 1。残りなし | 記録 8 (`git.exe`、`git-remote-https.exe` を含む)。残りなし |
| agy 1.5.22 | 時間切れ。記録 1。残りなし | 記録 1。残りなし |
| Kiro CLI 3.8.1 | 時間切れ。記録 5 (`kiro-cli.exe`、`node.exe`、`git.exe`)。残りなし | 記録 5 (`bun.exe` を含む)。残りなし |

12 件のすべてで、残ったプロセスはありませんでした。Codex は `registered=False` (3 章の仕組み) で起動しました。Kiro CLI は MCP を設定しない専用 agent で起動しました。

## 7. BL-040: agy の再確認 (最終仕様 8 章)

- 更新: `agy update` (agy のサブコマンド) で 1.5.21 から 1.5.22 に更新しました。
- 登録: agy には、利用者の登録 `agent-lounge` (`http://127.0.0.1:7811/mcp`) がすでにあり、そのアドレスで待ち受けるプロセスはありませんでした。基盤の方針 (同名の登録があれば変えずに飛ばす) に従い、登録は変更せず、確認用のサーバーを `127.0.0.1:7811` で起動して、その登録のまま確認しました。確認の後も、登録は元のままでした。最終仕様は、この使い方を定めていません。この登録は、利用者の判断で以前の作業の中止の残骸とされ、利用者の指示で `agy mcp remove agent-lounge` により削除しました (削除後の `agy mcp list` は空)。
- 手順: 試行ごとに新しいデータベースと作業フォルダーで、対話の画面で参加させ、(a) `--connection-idle 30s` で 50[秒] 待つ、または (b) サーバーを止めて同じデータベースで起動し直す。その後、相手役が合言葉を送り、「受信箱を読んで最新の合言葉を答える」指示を 2 回 (合言葉を替えて) 送りました。

| 場面 | 1 回目の指示 | 2 回目の指示 | セッション |
| --- | --- | --- | --- |
| 閉じられた接続の後 (3 回) | 3/3 回、再初期化し、`chat_inbox` (参加していないエラー)、`lounge_join`、`chat_inbox` の順に呼んで合言葉を答えた | 3/3 回、`chat_inbox` で答えた | 3 回とも 1 つ |
| サーバーの起動し直しの後 (3 回) | 3/3 回、同上 | 3/3 回、同上 | 3 回とも 1 つ |

agy 1.5.22 の Windows では、1 回目の指示から使えました。WSL の agy 1.5.22 は確かめていません。開発元への報告は行っていません。

## 8. BL-050 (3): Grok の Windows の確認 (最終仕様 9 章)

Grok 1.0.98 を基盤の登録の手順で登録し (確認の前に未登録であることを確認)、対話の画面で 1 回確認しました。確認の後に登録を解除し、解除されたことを確認しました。

- origin `https://example.test/org/grokja.git`、ブランチ `feature-ja` のフォルダーで、`Ｇｒｏｋ日本語１２` で参加させ、案内に従ってプロフィールを申告させました。
- 名前は `Grok日本語12` に正規化。申告はリポジトリ `example.test/org/grokja`、ブランチ `feature-ja` (実際のブランチと一致)、マシン `z8g4-base`、ユーザー `tetsuo`。
- 全角のつづりを宛先にしたメッセージを受信しました。
- ブランチのルームへの送信は、同じブランチの相手役に届き、別ブランチ (`main`) の相手役には届きませんでした。
- 許可画面への応答は 0 (プロフィールのコマンドは許可なしで実行)。利用上限には当たりませんでした。

## 9. BL-051 (3): Codex の `System32` の `hostname.exe` (最終仕様 10 章)

Codex を起動するプロセスの `PATH` を、`WindowsApps` を除き、`System32` を先頭に、Git for Windows の `usr\bin` を末尾に置いた値にしました (システムの `PATH` は変えていません)。

| サンドボックス | 結果 |
| --- | --- |
| `-s read-only` | 3/3 回成功。Codex は `powershell.exe` (5.1) で `hostname` を実行し、`Z8G4-Base` を答えた |
| `-s workspace-write` | 3/3 回成功。同上 |

## 10. 文書への反映

- `docs/ja/interactive-verification.md`: Windows の許可画面、自己試験、Kiro CLI のシナリオ、時間切れの行、`server_args` の定義の項目、許可画面の制限事項。
- `docs/ja/user-guide.md`: `System32` の注意、agy の接続の回復 (1.5.22)、Grok の Windows のブランチと名前、Codex の `System32` の結果、Kiro CLI の Windows の K-01〜K-12。
- `docs/ja/cli-without-mcp.md`: Windows の Kiro CLI の CLI 方式の行と制限事項。
- `.agents/skills/agent-lounge-connect/SKILL.md`、`.agents/skills/agent-lounge-cli/SKILL.md`: agy の接続の回復、Kiro CLI の Windows の検証範囲。

## 11. 受入条件 (最終仕様 13 章) への適合

| 条件 | 結果 |
| --- | --- |
| `go vet ./...` と `go test ./...` が通る | 適合 |
| 自己試験が Windows で通る (追加した試験を含む) | 適合 (71 件通過、2 件省略) |
| 5 章から 10 章の結果が確認記録にあり、文書に反映 | 適合 |
| 許可画面を出せなかった CLI は定義を追加せず未検証 | 該当なし (4 つとも出せた) |
| 確認できなかった項目は未検証として理由とともに記載 | 適合 (WSL の agy 1.5.22、インストーラー版の PowerShell 7) |
| 不具合は利用者の判断を得て扱い、未解消は残課題に記録 | 4.1 のシナリオ 6 の停止と、7 章の既存の登録の利用を、利用者に報告する |
| トークンの値がどこにも残らない | 適合 (出力と結果ファイルは `<TOKEN>` に置き換え、K-10 の出力にも値なし) |
| 自分で起動したプロセスが残らない | 適合 (確認の後に、サーバー、CLI、Python のプロセスが残っていないことを確認) |
