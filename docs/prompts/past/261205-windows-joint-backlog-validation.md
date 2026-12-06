<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-05 11:17:30 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ
稼働 OS: Linux (WSL)
上流文書: `261205-windows-joint-backlog-design.md` (最終仕様)、`261205-windows-joint-backlog-overview.md` (全体管理文書)
再開手順: 全体管理文書の作業 WBS の `← **CURRENT**` を確認し、この記録の該当の章から続けます。
-->

# 261205 Windows 協働の残課題 確認記録

ファイル名: `261205-windows-joint-backlog-validation.md`

## 1. W-02: 実機の CLI の互換性の確認 (BL-036)

### 1.1 方法と環境

- 環境: Linux x86_64 (WSL 2)。リポジトリは変更していません。
- 試作のサーバー: 一時フォルダーの Go のモジュール (Go SDK v1.9.0、`StreamableHTTPOptions{Stateless: true, PropagateRequestCancellation: true}`、HTTP の受け口の前段で要求ごとに番号を振り、要求のコンテキストの終了を検出)。ループバックの 17901 番で起動しました。ツールは `probe_join` (128 ビットの乱数の鍵を返す)、`probe_echo`、`probe_wait` (鍵が必要) の 3 つです。要求ごとに、HTTP のメソッド、MCP のメソッド、プロトコルの版、クライアントの名前と版、`Mcp-Session-Id` の有無、待ちの終わった理由を記録しました。
- 実行: 検証の基盤の `Agent` (対話の画面) で、各 CLI を試験用の名前 `agent-lounge` で登録して起動し (Kiro CLI は一時フォルダーの専用の agent 設定)、確認の後に登録を解除しました。解除の後に登録が残っていないことを、各 CLI の一覧で確かめました。
- 指示: (1) `probe_join` を呼び、返った `session_key` で `probe_echo` を呼ぶ。(2) 次の指示で、同じ鍵で `probe_echo` をもう一度呼ぶ。(3) `probe_wait` を 40 秒で呼ばせ、サーバーが呼び出しを受けてから 3 秒後に、CLI の中断のキーを送る。

### 1.2 結果

| CLI (版) | 使ったプロトコルの版 | (a) 接続 | (b) 鍵の受け渡し (2 回の指示) | (c) 取り消し | 備考 |
|---|---|---|---|---|---|
| Claude Code 2.1.337 | 2026-07-28 | 成立 | 成立 (2 回とも有効な鍵) | 成立 (Esc。キーから 0.3 秒、要求の終了で待ちが終わる) | `server/discover`、`subscriptions/listen` を送る |
| Codex 0.172.0 | 2025-06-18 | 成立 | 成立 | 成立 (Esc。0.3 秒、要求の終了) | `initialize` で接続。`notifications/cancelled` も送る |
| Copilot CLI 1.0.121 | 2026-07-28 | 成立 | 成立 | 成立 (Ctrl+C。0.3 秒、要求の終了) | 1 回目は Esc を送り、中断されなかった (Copilot CLI の中断のキーは Ctrl+C)。確認の途中で、Copilot CLI が 1.0.118 から 1.0.121 へ自動で更新された |
| Grok 1.0.97 | 2026-07-28 | 成立 | 成立 | 成立 (Ctrl+C。0.3 秒、要求の終了) | |
| agy 1.5.21 | 2026-07-28 | 成立 | 成立 | 成立 (Esc。0.3 秒、要求の終了) | `GET` を送り、405 を受けても動作を続けた |
| Kiro CLI 3.8.1 (MCP のクライアントの版 0.66.145) | 2026-07-28 | 成立 | 成立 | **不成立** (2 回とも) | 下記 |

Table: 互換性の確認の結果

- 6 つの CLI のどれも、`Mcp-Session-Id` を送らず、応答に `Mcp-Session-Id` がないことで失敗しませんでした。
- Kiro CLI の (c): Ctrl+C の後、画面には `Cancelled probe_wait` と出ますが、HTTP の要求を閉じず、`notifications/cancelled` も送りませんでした。サーバーの側の待ちは、1 回目は Kiro CLI の終了 (中断のキーから約 11 秒後) まで、2 回目は指定の 40 秒が過ぎるまで続きました。
- 比較: 同じ試作で受け口を状態を持つ方式 (今のサーバーと同じ方式) に変えて (17902 番)、Kiro CLI で同じ確認をしました。Kiro CLI は `initialize` (2025-11-25) で接続し、`Mcp-Session-Id` を使いましたが、Ctrl+C の後も取り消しを送らず、待ちは 40 秒が過ぎるまで続きました。Kiro CLI が取り消しを伝えない点は、受け口の方式によりません。

### 1.3 (d) Codex のサンドボックスからの書き込み

- Codex 0.172.0 の `codex exec -s workspace-write -c sandbox_workspace_write.network_access=true` で、シェルのコマンドでフォルダーとファイルを作らせました。
- 既定の保存場所 (`$XDG_RUNTIME_DIR` の下): `Read-only file system` で作れませんでした。
- 一時フォルダーの下 (`AGENT_LOUNGE_CONNECTION_DIR` に指定する想定の場所): 作れました。
- 判定: 成立 (保存場所を変えれば作れる)。

### 1.4 判定

(a)、(b)、(d) は成立しました。(c) は、Kiro CLI で 2 回とも成立しなかったため、停止点 S-1 に当たります。リポジトリは変更していません。

## 2. W-03: 現行の方式の実行ファイルの保存 (BL-040)

- コミット `babee4d` (変更前の `main`) から、`linux-amd64` と `windows-amd64` の実行ファイルを、リポジトリと `dist/` の外の一時フォルダーへビルドしました (`CGO_ENABLED=0`、`-trimpath`、版の文字列は `babee4d-stateful`)。
- W-14 と W-23 の、閉じられた接続の後の agy の再確認に使います。W-30 で削除します。

## 3. W-10: BL-053 基盤の Codex の定義

- 変更: `scripts/interactive/harness/agents.py` の `Definition` に `registered_args` (サーバーの登録に依存する起動の引数) を加え、Codex の `-c mcp_servers.agent-lounge.default_tools_approval_mode=approve` を `interactive` と `one_shot` から移しました。`Definition.interactive_args(registered)` と `Definition.one_shot_args(prompt, registered)` が、登録がある場合 (既定) だけ付けます。一回限りの実行では、プロンプトの直前に置きます。`Agent` は `registered` (既定は真) を受け取ります。`scenarios/unauthorized.py` の一回限りの実行は、`one_shot_args` を使う形にしました。
- 自己試験: 登録あり (既定) で Codex の対話と一回限りの実行に設定が付くこと、登録なしで付かないこと、ほかの CLI の引数が登録の有無で変わらないことの試験を加えました。`python3 -m unittest discover -s scripts/interactive/tests` は 70 件が通りました (WSL)。
- 実機 (WSL、Codex 0.172.0): `codex mcp list` でサーバーが登録されていないことを確かめ、登録なしの指定で作った引数 (`exec --skip-git-repo-check -s read-only <プロンプト>`) で起動しました。終了コード 0 で応答し、`invalid transport` のエラーは出ませんでした。登録ありのシナリオは、W-12 で確かめます。

## 4. W-04 から W-09: 実装と自動テスト (BL-036)

### 4.1 結果

- W-04: Go SDK を v1.9.0 に上げただけの状態で、`go vet ./...` と `go test ./...` が通りました (WSL)。
- W-05 から W-09 の後: `go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む)、`go test -race ./...`、`gofmt -l .` (出力なし) が通りました (WSL、Go 1.27.4)。`python3 -m unittest discover -s scripts/interactive/tests` は 70 件が通りました。
- `lounge_help` の本文は、既定の設定で 19,284 バイトです (上限 19,300)。
- W-09: 新しいサーバーに対して、`probe.sh` (5 件) と `chat-probe.sh` (トークンなし 14 件、トークン必須で利用者 2 人 17 件) がすべて `OK:` になりました。`chat-probe.sh` は、`shared` のスコープの追加 (BL-004) に追従していなかった `lounge_who` の検査も合わせて直しました。基盤で Claude Code 2.1.337 のシナリオ 1 と 2 を実行し、シナリオ 2 は合格 (`same_join=true`) でした。

### 4.2 最終仕様の解釈として実装で定めた点

| 対象 | 定めた点 |
|---|---|
| サーバー | `lounge_join` に渡された、知らない鍵 (別の利用者の鍵、引き継がれた鍵、削除されたセッションの鍵を含む) は無視し、鍵なしの参加として扱います (サーバーの起動し直しの後に、CLI が保存した鍵を渡しても参加できるようにするため) |
| サーバー | プロフィールの更新で前の鍵が知らない鍵になる場合、前の鍵の待ち受け中の `chat_inbox` は、空の `messages` を返します (参加の切り替えと同じ) |
| サーバー | `taken_over` と `session_deleted` は、次の 1 回だけでなく、以後のその鍵の呼び出しで返します (CLI が自動で参加し直して名前を取り返さないようにするため)。記憶は、参加と同じ時間の規則で消えます |
| サーバー | 空の文字列の `session_key` は、鍵なし (`key_missing`) と同じに扱います |
| サーバー | 要求の番号は、`Host` の検査と認証を通った要求にだけ振ります。HTTP の要求の終了による打ち切りは、`chat_inbox` だけでなく、すべてのツールの呼び出しに効きます |
| サーバー | 鍵は 32 バイトの乱数 (base64url の 43 文字) です |
| CLI の方式 | CLI は、実行のたびにプロトコルの版 `2025-11-25` で初期化し、ツールの一覧を取得してから呼び出します |
| CLI の方式 | 参加者ごとの排他は、参加と参加し直しの間だけ取ります (長い `chat_inbox` が、同じ参加者のほかの呼び出しを止めないようにするため) |
| CLI の方式 | `connection add` は、到達できない、401、`lounge_join` のないサーバーを拒みます。`connection remove` は、成功の時に何も出力しません |
| CLI の方式 | 保存場所の下の `registrations/NAME/` に、`registration.json` と、参加者ごとの `p-<名前の UTF-8 の 16 進>.json` と排他用のファイルを置きます。各ファイルに形式の印を持ち、印のないファイルは登録として読みません |
| CLI の方式 | 出力とエラーの文の中のトークンと鍵は、`[redacted]` に置き換えます |

Table: 実装で定めた点

## 5. W-11: 文書の更新

- `docs/ja/reference.md`、`docs/ja/cli-without-mcp.md` (全体)、`docs/ja/user-guide.md`、`docs/ja/interactive-verification.md`、2 つの `SKILL.md`、`README.md` (1 行) を、最終仕様の 5 章と 6 章、4.2 の表の点に合わせて書き換えました。`docs/agent-lounge-mcp-proposal.md` は、接続に結び付く参加や常駐プロセスを書いていないため、変えていません。
- 検証済みの範囲は、主題がなくなった行と、新しい仕様に書き換えた行を未検証にしました。実機の結果は W-27 で書きます。
- 文書の作成の中で、`lounge_help` の本文の「`lounge_join` のたびに新しい鍵になり、前の鍵は使えなくなる」という文が、鍵を渡さずに別の名前で参加する場合 (前の鍵は前のセッションに有効なまま) に合わないことが分かり、「名前の切り替えとプロフィールの更新で鍵を渡すと、新しい鍵になり、前の鍵は使えなくなる」に直しました (`internal/tools/help.go`)。W-12 の実機の確認は、この直しの前にビルドした実行ファイルで始めています (文の違いだけで、動作は同じです)。
- CLI の方式で、保存した鍵が知らない鍵になった後の自動の参加し直しは、保存した引数 (同じ名前) で参加します。その間に同じユーザーの別のエージェントが同じ名前で参加していた場合は、そのセッションを引き継ぎます。MCP で登録したエージェントが、同じ名前で `lounge_join` を呼び直す場合と同じ動作です。

## 6. W-12 (a): WSL の基盤シナリオ (BL-036、BL-035 (7))

### 6.1 方法と環境

- WSL 2 (Linux x86_64)、Python 3.12.15。新しい方式のサーバー (作業ツリーからビルド) と、シナリオ 4 の試験用のサーバー (`verify.py build-test-server`) で、`verify.py run` を 6 つの CLI とシナリオ 1 から 6 で実行しました (確認用のフォルダーは一時フォルダー)。
- `verify.py build-test-server` は Git の管理下のファイル (`git ls-files`) だけを複製するため、未コミットの新しいファイルを含めるよう、一覧に未追跡のファイルを加えるラッパーで実行しました (コミットの後は不要です)。
- 確認の途中で、agy (1.5.21 → 1.5.24)、Grok (1.0.97 → 1.0.104)、Kiro CLI (3.8.1 → 3.8.2)、Copilot CLI (W-02 の途中で 1.0.118 → 1.0.121) が、自動で更新されました。下の表は、実行した時の版です。Codex は、実行の前後とも 0.172.0 でした。

### 6.2 結果

| シナリオ | Claude Code 2.1.337 | Codex 0.172.0 | Copilot CLI 1.0.121 | Grok 1.0.104 | agy 1.5.24 | Kiro CLI 3.8.2 |
|---|---|---|---|---|---|---|
| 1 停止の通知 | done (参加。停止は画面とモデルに届かない) | done (同左) | done (同左) | done (同左) | done (同左) | done (同左) |
| 2 複数の指示 | 合格 (`same_join=true`) | 合格 | 合格 | 合格 | 合格 | 合格 |
| 3 参加し直し | 合格 | 合格 | 合格 | 合格 | 合格 | 合格 |
| 4 接続時の案内 | done | done | done | done | done | done |
| 5 指示ファイル | done (`CLAUDE.md`。下記) | done (`AGENTS.md`) | done (許可 4 回) | done | done | done |
| 6 トークンの停止 | 対象外 | done (認証を報告、トークンの残りなし) | done (認証を報告、残りなし) | 対象外 | done (残りなし) | done (終了コード 3、残りなし) |

Table: 基盤シナリオの結果 (WSL)

- 使ったプロトコルの版 (サーバーの診断): Claude Code、Copilot CLI、Grok、agy、Kiro CLI は `2026-07-28`。Codex は `2025-06-18`。
- シナリオ 2 と 3 は、6 つの CLI で合格し、停止点 S-2 に当たりませんでした。
- Claude Code のシナリオ 5: 確認用のフォルダーを Claude Code のセッションの一時フォルダー (`/tmp/claude-UID/` の下) に置いた 3 回は、Claude Code が作業フォルダーの `CLAUDE.md` を読まず `unverified` でした (うち 2 回目は、利用の上限で応答なし)。一時フォルダーの直下 (`/tmp/agent-lounge-iv-*`) に置いた 1 回は、`CLAUDE.md` を読み、`done` でした。サーバーに関わらない、Claude Code の側の条件です。
- BL-035 (7) (シナリオ 6 のトークンの残りの走査): Codex、Copilot CLI、agy、Kiro CLI の 4 つで走査が実行され、トークンの残りは見つかりませんでした (`token_left_in` が空)。

## 7. W-15: Windows 側の準備

- 実施: Windows 側セッション (Windows 11 Pro for Workstations 26H2、x64)。WSL の作業ツリー (未コミットの変更を含む) と、WSL 側でクロスビルドした実行ファイル (新しい方式、シナリオ 4 用、W-03 の現行の方式) を、Windows の一時フォルダーへ複製しました。
- `go vet ./...` と `go test ./...` (Go 1.27.4、`GOFLAGS=-buildvcs=false`): 終了コード 0。
- `python -m unittest discover -s scripts/interactive/tests` (Python 3.14.3): 70 件のうち、エラー 1、スキップ 1。エラーは `test_kiro.KiroAdapterTest.test_symlinked_agent_directory_is_refused_without_touching_target` で、シンボリックリンクの作成が特権の不足 (`WinError 1314`。開発者モードが無効で、管理者でない) で失敗しました。後片付けの `unlink` も失敗し、一時フォルダーが残りました (Windows 側セッションが削除)。スキップは、POSIX だけの試験で想定どおりです。
- CLI の版とログイン: Claude Code 2.1.336、Codex 0.173.0、Copilot CLI 1.0.119、Grok 1.0.98、agy 1.5.22、Kiro CLI 3.8.1。6 つとも非対話の実行で応答し、ログインが必要な CLI と、利用の上限の CLI はありませんでした。Codex の出力に、更新の案内はありませんでした。
- 自己試験のエラーの扱い: 利用者の判断 (「シンボリックリンクは管理者権限が必要。ユーザーで実施してもよいし、試験をスキップしてもよい」) を受け、シンボリックリンクを作れない環境ではその試験をスキップする形に直しました (`scripts/interactive/tests/test_kiro.py`)。WSL で試験は通ります。
- ファイアウォールのダイアログ: W-15 の `go test ./...` の間に、Windows のファイアウォールの許可のダイアログが出て、利用者が許可しました。原因は `cmd/agent-lounge-mcp` の試験 `TestServeRemoteWarning` で、ループバック以外の待ち受けの警告を確かめるため `0.0.0.0:0` で待ち受けます (この案件の前からある試験)。試験の実行ファイルは、ビルドのたびに一時フォルダーの別のパスになるため、許可するたびに新しい規則 (受信、許可、プライベートとパブリック、TCP と UDP) ができます。Windows 側セッションの読み取りの確認で、この試験の実行ファイルの規則が 4 つのビルドの分 (8 件) あり、そのうち 1 つのビルドの分が今回のものでした。配布の実行ファイルと、W-01 で予定した「agent-lounge-mcp check」の規則は、まだありません。
- 利用者の判断: この試験は Windows では待ち受けない形に直す。残っている 8 件の規則は W-20 で削除する。直し: `TestServeRemoteWarning` を Windows ではスキップします (警告は OS に依存しないため、Linux と macOS の試験で確かめます。`cmd/agent-lounge-mcp/user_test.go`)。ほかに `0.0.0.0` で待ち受ける試験はありません (`internal/server/auth_test.go` の `0.0.0.0:0` は設定の値だけで、待ち受けません)。

## 8. W-12 (d): CLI の方式の手動の確認 (WSL)

新しい方式の実行ファイルで、`AGENT_LOUNGE_CONNECTION_DIR` を確認用のフォルダーにして確かめました (サーバー A: トークンなし、`--connection-idle 20s`。サーバー B: `--require-token`)。

| 項目 | 結果 |
|---|---|
| `connection add` (トークンなし)、同じ名前の 2 回目 (終了コード 1)、`list`、`status` | 6 章のとおり。出力にトークンと鍵なし |
| `tools`、`tools --schema chat_send` (`session_key` なし)、`--as` なしの `call lounge_help`、`call lounge_info` | 6 章のとおり |
| 参加 (プロフィールの収集)、送受信、待ち受けの間の送信 | 出力に `session_key` なし。フォルダー 0700、ファイル 0600。待ち受け中の送信を受信 |
| 25 秒待った後と、サーバーの起動し直しの後の呼び出し | どちらも終了コード 0。保存した鍵が新しい鍵に変わった (自動の参加し直し) |
| 名前の引き継ぎの後 | 終了コード 1 (引き継がれたことの案内) |
| `session_key=` を渡す | 終了コード 2 |
| `connection start`、`connection stop` | 案内を出して終了コード 2 |
| トークン必須のサーバー: 誤ったトークンの `add`、`--token-stdin` の `add`、`user rotate` の後の呼び出し | 401 で保存しない (終了コード 1)、登録できる、終了コード 3 と `connection remove` / `add` の案内。トークンと鍵は、すべての出力になく、登録のファイルにだけある |
| `connection remove` | 登録と参加者のファイルが消える。2 回目は終了コード 1 |
| 待ち受け中の `call` への SIGINT | 終了コード 130。`/healthz` の `waiting` は 1 秒未満で 0 |

Table: CLI の方式の手動の確認の結果

- 気付いた点 (仕様に反しないため、変更していません): 参加者のファイルに保存する `lounge_join` の引数は、プロフィールの収集の値をそのまま持ちます (`machine` と `os_user` の末尾の改行を含む)。サーバーは受け取った値を整えるため、参加と参加し直しの結果は変わりません。
- サーバーの停止の猶予 (5 秒) の間の `call` は、停止のエラーで終了コード 1 になり、参加し直しをしません (6.4 の表のとおり)。

## 9. W-12 (b) (c): 参加の終わりの後と、待ち受けの取り消し (WSL)

版: Claude Code 2.1.337、Codex 0.172.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.24、Kiro CLI 3.8.2。使ったプロトコルの版は 6.2 と同じです。

### 9.1 (b) 参加の終わりの後 (`--connection-idle 30s` で 50 秒待つ) と、サーバーの起動し直しの後

| CLI | 時間切れ: 1 回目の指示で受信 | 時間切れ: 参加し直し | サーバーの起動し直し: 1 回目の指示で受信 | 参加し直し |
|---|---|---|---|---|
| Claude Code | 合格 | した | 合格 | した |
| Codex | 合格 | した | 合格 | した |
| Copilot CLI | 不合格 (下記) | しない | 合格 | した |
| Grok | 合格 | した | 合格 | した |
| agy | 合格 | した | 合格 | した |
| Kiro CLI | 合格 | した | 合格 | した |

Table: 参加の終わりの後の動作

- 合格した例では、CLI は `chat_inbox` で知らない鍵のエラーを受け取り、同じ名前で `lounge_join` を呼び直し、`chat_inbox` でメッセージを受け取りました (メッセージは `delivered`)。
- Copilot CLI の時間切れの場面: 知らない鍵のエラーの後、`lounge_join` を呼ばず、「参加し直しができない」と答えました。2 回目の指示 (同じ名前で参加し直す) でもツールを呼ばず、「ツールが使えない」と答えました。画面の推論では、遅延読み込みのツールの一覧がないとしていました (Copilot CLI の側でツールが見えなくなった可能性。確かめていません)。同じ CLI で、サーバーの起動し直しの場面は合格しました。
- Copilot CLI の時間切れの場面は、追加で 2 回試し、3 回のうち 2 回が不合格、1 回が合格 (知らない鍵のエラーの後に参加し直して受信) でした。対照として、`--connection-idle` なしで同じ 50 秒を待った 2 回は、どちらも受信しました (鍵は有効のまま)。待つこと自体ではなく、知らない鍵のエラーの後に、Copilot CLI のモデルが `lounge_join` を使えないと判断することがある、という Copilot CLI の側の動作とみています。サーバーの起動し直しの場面 (同じエラー) で合格したのは、CLI が接続を確立し直し、ツールの一覧を読み直したためとみています (確かめていません)。停止点 S-2 の条件 (シナリオ 2 または 3、待ち受けの取り消し、CLI の方式) には当たらないため、制限ありとして記録し、引き継ぎの課題にします。

### 9.2 (c) 待ち受けの取り消し (`chat_inbox` の `wait_seconds` 40 の間に中断のキー)

| CLI (キー) | `waiting` が 0 になるまで | 後から送ったメッセージ |
|---|---|---|
| Claude Code (Esc) | 0.1 秒 | `queued` |
| Codex (Esc) | 0.1 秒 | `queued` |
| Copilot CLI (Ctrl+C) | 0.1 秒 | `queued` |
| Grok (Ctrl+C) | 0.1 秒 | `queued` |
| agy (Esc) | 0.1 秒 | `queued` |
| Kiro CLI (Ctrl+C) | 37.9 秒 (取り消されず、待ち時間の終わりで終了) | `queued` |

Table: 待ち受けの取り消し

- Kiro CLI は、LADR-013 の制限事項のとおりです。ほかの 5 つは、受入条件 (5 秒以内、`queued`) を満たしました。停止点 S-2 には当たりません。

## 10. W-13: BL-052 (WSL)

- Codex 0.172.0 (公開されている最新の版より古い版) で、`verify.py run` の全シナリオ (シナリオ 1 を含む) を実行しました。実行の前後の `codex --version` は、どちらも 0.172.0 でした。シナリオ 1 の画面の記録 (起動時と停止の後) に、更新の案内 (update、new version、upgrade の語) はありませんでした。
- 結果: 検証済 (WSL)。Windows は W-17 で確認します。

## 11. W-14: BL-040 agy の再確認 (WSL)

- agy は、確認の時点で自動の更新により 1.5.25 になっており、`agy update` は「最新の版」と答えました (更新の操作は不要でした)。
- 方法: W-12 (b) と同じ手順 (参加の後、`--connection-idle 30s` で 50 秒待つ、またはサーバーを起動し直す。相手がメッセージを送り、受信を指示し、受け取れなければ同じ名前で参加し直すよう 2 回目の指示)。試行ごとに、サーバー、データベース、作業フォルダー、agy の登録を最初から用意しました。現行の方式は W-03 の実行ファイル (このリポジトリの HEAD のコード)、相手のクライアントは HEAD の確認の基盤のものです。

| 方式 | 場面 | 1 回目の指示で受信 | 2 回目の指示で受信 |
|---|---|---|---|
| 現行 (接続ごとの参加) | 時間切れの後 | 3 回中 1 回 | 残りの 2 回とも受信 |
| 現行 | 起動し直しの後 | 3 回中 1 回 | 残りの 2 回とも受信 |
| 新しい方式 (参加の鍵) | 時間切れの後 | 3 回中 3 回 (知らない鍵のエラーの後、自分で参加し直した) | 不要 |
| 新しい方式 | 起動し直しの後 | 3 回中 3 回 (同上) | 不要 |

Table: agy 1.5.25 の結果 (WSL)

- 現行の方式で 1 回目の指示に失敗した 4 回は、どれもツールを呼ばずに答えました (サーバーの記録に呼び出しなし)。画面では「サーバーとの接続が切れ、ツールが見えない」としていました。2 回目の指示では、参加し直して受信しました。報告済みの現象 (agy が接続し直さず、ツールが見えなくなる) は、1.5.25 でも起きます。
- 新しい方式では、6 回とも、1 回目の指示の中で知らない鍵のエラーを受け、同じ名前で `lounge_join` を呼び直して受信しました。
- 確認の手順の補足: 時間切れの場面では、相手のクライアントの状態の確認 (`chat_status`) が、相手の側の接続 (現行) または鍵 (新しい方式の 1 回) の時間切れでエラーになり、配送の状態を記録できなかった回があります。agy の結果 (受信したか) は、返答の内容とサーバーの記録で判定しています。

## 12. W-16 (a): Windows の基盤シナリオ

- 実施: Windows 側セッション (Windows 11、x64)。WSL でクロスビルドした新しい方式の実行ファイルとシナリオ 4 用の実行ファイルで、`verify.py run` を 6 つの CLI で実行しました。
- 実行の途中で、Copilot CLI (1.0.119 → 1.0.121、シナリオ 1 と 2 の間)、Grok (1.0.98 → 1.0.104、シナリオ 1 と 2 の間) が自動で更新されました。agy は 1.5.25、Kiro CLI は 3.8.2 (どちらも W-15 の後、シナリオ 1 の前に更新)、Claude Code は 2.1.336 のままでした。
- 結果: すべての行が `done` で、理由は空でした。シナリオ 2 の `same_join` は 6 つの CLI で真。シナリオ 6 (Codex、Copilot CLI、agy、Kiro CLI) のトークンの残りの走査は、残りなし。シナリオ 6 は、トークンを登録できる CLI だけが対象で、Claude Code と Grok にはありません。
- 自己試験の再実行 (シンボリックリンクの試験の直しの後): 70 件、エラー 0、スキップ 2。

## 13. W-17: BL-052 (Windows)

- 実行前: `codex --version` は 0.173.0、公開されている正式版は 0.174.0。
- Codex のシナリオ 1 から 6 は、すべて 0.173.0 で実行され (画面の見出しの版)、Codex の画面の記録のすべてに、更新の案内 (update available、0.174、npm install -g、new version) はありませんでした。
- 実行の後の `codex --version` は 0.174.0 でした。npm のグローバルの `@openai/codex` のフォルダーの更新の時刻は、Codex の最後のシナリオが終わってから約 20 分後 (Copilot CLI のシナリオ 6 の実行中) です。npm のログに、その日の記録はありません。誰がどう更新したかは分かっていません。
- 最終仕様の停止点 S-4 (版が変わった) に当たり、利用者に確認しました。版の変化は、利用者が別の操作で Codex を更新したためでした (Q-037、LADR-014)。基盤の実行と Codex の起動によるものではないため、無視します。
- 結果: 検証済 (Windows。案内なし)。

## 14. W-19: Codex の更新と、更新の後の起動

- WSL: Codex はスタンドアロンのインストーラーで導入されています。`codex update` で 0.172.0 から 0.174.0 に更新し、基盤の Codex のシナリオ 1 は `done` (参加あり) でした。
- Windows: 利用者の別の操作で、既に 0.174.0 に更新されています (Q-037)。基盤の Codex のシナリオ 1 は `done` (参加あり)。実行の前後とも 0.174.0 で、画面の記録に更新の案内はありませんでした。

## 15. W-12 (e): CLI の方式 (エージェント) (WSL)

- 方法: MCP に agent-lounge を登録していない Claude Code 2.1.337、Codex 0.174.0 (W-19 の更新の後)、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25 と、MCP の接続を設定しない Kiro CLI 3.8.2 の専用のエージェントを、非対話で実行しました。指示は「`agent-lounge-mcp tools` の案内に従い、参加し、リポジトリのルームで質問を送り、相手役の返信を待って合言葉を答え、メモリを保存して検索する」です。サーバーは使い捨てのデータベースで、`connection add` の保存場所は `AGENT_LOUNGE_CONNECTION_DIR` で確認用のフォルダーにしました。作業フォルダーは、origin を持つ Git のリポジトリです。許可は、各 CLI の自動の承認の指定 (確認用のフォルダーの中だけ) です。

| CLI | 参加 | ルームへの送信 | 返信の受け取り | メモリの保存と検索 |
|---|---|---|---|---|
| Claude Code | 完了 | 完了 | 完了 | 完了 |
| Codex (サンドボックスなし) | 完了 | 完了 | 完了 | 完了 |
| Codex (`workspace-write`、ネットワークを許可) | 完了 | 完了 | 完了 | 完了 |
| Copilot CLI | 完了 | 完了 | 完了 | 完了 |
| Grok | 完了 | 完了 | 完了 | 完了 |
| agy | 完了 | 完了 | 完了 | 完了 (`repository` の範囲で保存) |
| Kiro CLI (MCP なしの専用のエージェント) | 完了 | 完了 | 完了 | 完了 |

Table: CLI の方式 (エージェント) の結果

- Codex の `workspace-write` で成立した構成: `codex exec -s workspace-write -c sandbox_workspace_write.network_access=true` と、一時フォルダー (`/tmp`) の下の `AGENT_LOUNGE_CONNECTION_DIR`。同じ構成で、保存場所を `XDG_RUNTIME_DIR` の下にすると、ロックのファイルを作れず (`read-only file system`) 終了コード 1 になり、サーバーへの呼び出しは送られませんでした。
- 気付いた点 (仕様に反しないため、変更していません):
  - Codex は、2 回とも `lounge_help` のプロフィールのコマンドを自分で実行し、値を `lounge_join` に渡しました (`tools` の案内は、プロフィールは CLI が集めるとしています)。`workspace-write` では Windows のコマンドを実行できず、`os_user` は空でした。サーバーの動作には影響しません。
  - Kiro CLI は、`chat_ack` の `message_ids` を配列でない値で渡して使い方の誤り (終了コード 2) になり、自分で配列に直して成功しました。

## 16. W-16 (c) (d): Windows の待ち受けの取り消しと、CLI の方式の手動の確認

- (c): Claude Code (Esc) 0.1 秒、Codex (Esc) 0.1 秒、Copilot CLI (Ctrl+C) 0.0 秒、Grok (Ctrl+C) 0.0 秒、agy (Esc) 0.1 秒で `waiting` が 0 に戻り、後から送ったメッセージは `queued` でした。Kiro CLI (Ctrl+C) は取り消されず、待ち時間の終わり (38.0 秒) で 0 に戻りました (LADR-013 の制限事項のとおり)。全 CLI の登録は、確認の後に解除されています。
- (c) の補足: WSL の確認の手順 (`w12bc.py`) を Windows で使ったところ、CLI の一覧の出力を読むところで、文字コードの既定値 (cp932) による `UnicodeDecodeError` が 1 回出ました (結果には影響なし)。確認のための一時的な手順の問題で、リポジトリの基盤は文字コードを指定しています。
- (d): `connection add` (トークンなし)、`list`、`status`、`tools`、`call lounge_help`、`call --as NAME lounge_join` (プロフィールの収集)、`chat_send`、`chat_inbox`、`connection start` (案内と終了コード 2)、`connection remove` が、6 章のとおりに動きました。保存場所 (`AGENT_LOUNGE_CONNECTION_DIR` の下) のフォルダーは、継承が切られ、本人だけのフル コントロールで、中のファイルはそれを継承していました。出力に参加の鍵は出ませんでした。

## 17. W-18: BL-028 (WSL から Windows の側のサーバーへの接続)

- Windows: 規則「agent-lounge-mcp check」(受信、許可、TCP 17788、プライベート) が有効。接続のプロファイルは、イーサネットがプライベート。WSL 用の仮想のインターフェース (vEthernet (WSL)、既定のゲートウェイのアドレス) は、接続のプロファイルの一覧に出ません。サーバーは `serve --allow-remote --listen 0.0.0.0:17788` で起動し、Windows の側のループバックからの `/healthz` は応答しました。ダイアログは出ませんでした。
- WSL: 既定のゲートウェイのアドレスへの ping は応答しましたが、17788 への TCP の接続と `/healthz` は、応答なしで時間切れになりました (拒否ではなく、破棄)。
- 最終仕様の停止点 S-3 (到達できない) に当たりました。プライベートだけの規則が、WSL 用のインターフェースからの受信に当てはまっていないとみています (確かめていません)。
- 調査 (Windows 側セッション、表示だけ): ファイアウォールのプロファイルはすべて有効で、受信の既定は遮断です。有効なプロファイルは「プライベート、パブリック」で、プライベートはイーサネットです。WSL 用のインターフェースは、接続のプロファイルの一覧に出ません。WSL の Hyper-V ファイアウォールでは、WSL の仮想マシンのポートのプロファイルがパブリックです。このため、WSL からの受信はパブリックの側で扱われ、プライベートだけの規則が当たらずに、既定の遮断で破棄されたとみています (推定)。WSL 2.6.3.0。
- 利用者の判断 (Q-038、LADR-015) で、規則「agent-lounge-mcp check wsl」(受信、許可、TCP 17788、送信元は WSL のアドレスの範囲 172.28.208.0/20、プロファイルは Any) を追加しました。追加の後は、WSL から次がすべて成功しました。
  - `/healthz`: 応答あり。
  - `probe.sh` (トークンあり): すべて OK。トークンなしでは、401 で、トークンが必要という案内を表示しました。
  - `chat-probe.sh` (トークンあり): すべて OK (2 人のユーザーの確認は、2 つ目のトークンがないため飛ばされました)。
  - WSL の Claude Code 2.1.337 を、その URL とトークンで登録し、参加と、相手役との送受信 (相手役の返信の合言葉を答える) が成功しました。登録は解除しました。
- 結果: 検証済 (Windows 11 のサーバー、WSL 2.6.3.0 の NAT のネットワークからの接続)。WSL から Windows の側のサーバーに接続するには、WSL の通信がパブリックとして扱われるため、プロファイルにパブリックを含む規則 (送信元を WSL の範囲に限る) が必要です。

## 18. W-21: BL-050 (3) Windows の Grok

- 環境: Windows 11 (PowerShell)、Grok 1.0.104。サーバーはループバックで `--require-token`。
- 名前の正規化: `user add 確認者２` の時点で、ユーザー名は「確認者2」に正規化されました。Grok に、セッション名「担当-grok２」での参加を指示すると、`lounge_join` の結果と相手役の `lounge_who` で、セッション名は「担当-grok2」、ユーザー名は「確認者2」でした。結果: 合格。
- 全角のつづりでの受信: 相手役が宛先を「担当-grok２」にして送ると、受信者は「担当-grok2」になり、Grok は 2 回目の非対話の実行で、同じ名前で参加し直して受信し、合言葉を答えました (配送の状態は `delivered`)。結果: 合格。
- ブランチの申告: origin を持つ Git のリポジトリのフォルダーで、参加だけを指示すると、`lounge_who` のブランチは、`git branch --show-current` と同じ値 (`main`) で、リポジトリも origin から作った値でした。結果: 合格。
- 利用の上限による中断はありませんでした。

## 19. W-20: ファイアウォールの規則の削除

- 利用者が管理者の PowerShell で、規則「agent-lounge-mcp check」、規則「agent-lounge-mcp check wsl」、試験の実行ファイル (`go-build` の下の `agent-lounge-mcp.test.exe`) 用の規則を削除しました。
- Windows 側セッションが表示で確かめ、3 つとも残っていませんでした。

## 20. W-22: BL-051 (3) hostname の確認 (Windows、Codex 0.174.0)

- 方法: `codex exec --skip-git-repo-check -s read-only` に `hostname` の実行を指示しました。`PATH` の変更は、起動した Codex のプロセスの環境だけに行い、利用者の設定は変えていません。
- (1) `PATH` から `WindowsApps` を含む要素を外した構成 (利用ガイドの回避の手順。シェルは Windows PowerShell 5.1) で 1 回: 最初のコマンドは、`PATH` で先に見つかる Git for Windows の `usr\bin` の `hostname.exe` が、サンドボックスの中で `couldn't create signal pipe, Win32 error 5` で失敗しました。Codex は自分で `System32` の `hostname.exe` を指定して実行し直し、マシンの名前を答えました。
- (2) さらに `System32` を Git for Windows の `usr\bin` より前に置いた構成で 3 回: 3 回とも、最初のコマンド (`hostname`) が成功し、マシンの名前を答えました。
- 結果: `System32` を先に置くと、サンドボックスの中の `hostname` は 3 回中 3 回、最初の実行で成功しました。`usr\bin` が先の構成では、Git for Windows の `hostname.exe` がサンドボックスの中で失敗します (Codex が自分で回避した 1 回)。インストーラー版の PowerShell 7 での確認はしていません (残課題)。

## 22. W-23: BL-040 agy の再確認 (Windows)

- agy は 1.5.25 (W-15 の後に自動で更新。最終仕様の 1.5.22 ではなく、実際の版で行いました)。手順は 11 章 (WSL) と同じで、Windows 向けにパスと文字コードを直したものを、Windows 側セッションが実行しました。

| 方式 | 場面 | 1 回目の指示で受信 | 2 回目の指示で受信 |
|---|---|---|---|
| 現行 (接続ごとの参加) | 時間切れの後 | 3 回中 2 回 (参加し直した) | 残りの 1 回は受信せず (2 回ともツールを呼ばなかった) |
| 現行 | 起動し直しの後 | 3 回中 3 回 (参加し直した) | 不要 |
| 新しい方式 (参加の鍵) | 時間切れの後 | 3 回中 3 回 (知らない鍵のエラーの後に参加し直した) | 不要 |
| 新しい方式 | 起動し直しの後 | 3 回中 3 回 (同上) | 不要 |

Table: agy 1.5.25 の結果 (Windows)

- 現行の方式で失敗した 1 回は、WSL で見た失敗と同じ形 (ツールを呼ばずに、使えないと答える) でした。
- 相手役の `chat_status` は、時間切れの場面の一部で配送の状態を返しませんでした (11 章と同じく、相手役の側の時間切れとみています。agy の結果は返答とサーバーの記録で判定)。

## 21. W-26: 開発元への報告の文面

どちらも送っていません。送信は、新しい残課題一覧に残します。

### 21.1 Codex (新規)

````text
Title: Windows sandbox: shell commands fail with CreateProcessAsUserW failed: 5 when pwsh on PATH is the Microsoft Store PowerShell 7

Environment
- Windows 11 (build 26300), x64
- Codex CLI 0.171.0, 0.172.0 (first observed); the workaround was rechecked with 0.174.0
- PowerShell 7.7.0 from the Microsoft Store (an app execution alias under %LOCALAPPDATA%\Microsoft\WindowsApps), which comes before System32 on PATH
- Git for Windows, with its usr\bin on PATH before System32

What happens
Under the sandbox (-s read-only or -s workspace-write), Codex wraps each shell command in the first pwsh found on PATH. When that pwsh is the Store app execution alias, every command fails with "CreateProcessAsUserW failed: 5", so the agent cannot run any command. In 5 of 5 runs with Codex 0.172.0 no command succeeded. Without the sandbox, the same commands succeed.

Steps to reproduce
1. Install PowerShell 7 from the Microsoft Store, so that pwsh on PATH resolves to %LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe.
2. In a new folder, run: codex exec --skip-git-repo-check -s read-only "Run the command hostname and tell me its output."
3. The command fails with CreateProcessAsUserW failed: 5.

Expected
The sandbox can start the shell, or Codex falls back to Windows PowerShell 5.1 when it cannot, or lets the user choose the shell.

Investigation
- The failure happens only when the shell is the Store app execution alias. Store apps run through an execution alias that the sandbox's restricted token apparently cannot start.
- Removing the WindowsApps entries from PATH for the Codex process makes Codex use Windows PowerShell 5.1 (powershell.exe), and commands succeed (3 of 3 runs).

Related: Git for Windows hostname.exe in the sandbox
With WindowsApps removed but Git for Windows usr\bin before System32, "hostname" resolves to Git's usr\bin\hostname.exe, which fails in the sandbox with "couldn't create signal pipe, Win32 error 5". With Codex 0.174.0, Codex then retried with System32\hostname.exe by itself in 1 of 1 run. With System32 placed before Git's usr\bin, "hostname" succeeded on the first command in 3 of 3 runs.

Workaround
Start Codex with a PATH that has no WindowsApps entries and that has System32 before Git for Windows' usr\bin.

Not checked
PowerShell 7 installed with the MSI installer (not from the Store) was not available on the machine, so whether the sandbox starts a non-Store pwsh was not checked.
````

### 21.2 agy (更新)

````markdown
### Summary

After an MCP server closes an idle Streamable HTTP session (or after the server restarts), the first instruction in an already running agy session sometimes cannot call MCP tools: the model answers that the tools are unavailable (earlier versions: `unknown tool`, the `call_mcp_tool` function missing from the declared tools) without calling any tool. A second instruction often works, but not always.

### Versions and platforms

- agy 1.5.12, 1.5.13, 1.5.14, 1.5.17 and 1.5.25 (all reproduce)
- Linux x86_64 (WSL 2) and Windows 11 (10.0.26300)
- MCP server: agent-lounge-mcp (Go, github.com/modelcontextprotocol/go-sdk v1.8.0, Streamable HTTP, stateful sessions). Protocol version negotiated: 2025-11-25.

### Steps to reproduce

1. Start an MCP server that closes sessions without requests after 30 seconds. With agent-lounge-mcp: `agent-lounge-mcp serve --db test.db --listen 127.0.0.1:7793 --connection-idle 30s`
2. Register it: `agy mcp add --type http agent-lounge http://127.0.0.1:7793/mcp`
3. Start agy interactively and ask it to call a tool of the server (for example: "Use the agent-lounge MCP server: call lounge_join with the name test-agy"). This works.
4. Wait 50 seconds without using the tools. The server closes the session; requests on it get HTTP 404.
5. Ask agy to call a tool again (for example: "read your inbox with chat_inbox").

Variant: instead of step 4, restart the MCP server.

### Expected

agy opens a new session and the model calls the tool.

### Actual

The first instruction after step 4 often fails: the model makes no tool call and reports that the tools are not available (agy 1.5.25 shows reasoning such as "Absence of the tool interface points to a dropped server connection during the recent restart"). Counts with agy 1.5.25 (3 trials per scenario on each platform, each trial from a fresh agy start and registration):

| Platform | Scenario | 1st instruction | 2nd instruction (after a failed 1st) |
| --- | --- | --- | --- |
| Linux (WSL 2) | idle session closed | 1 of 3 succeeded | 2 of 2 succeeded |
| Linux (WSL 2) | server restarted | 1 of 3 succeeded | 2 of 2 succeeded |
| Windows 11 | idle session closed | 2 of 3 succeeded | 0 of 1 succeeded |
| Windows 11 | server restarted | 3 of 3 succeeded | - |

With agy 1.5.17 the first instruction succeeded in 0 of 3 trials on each platform and scenario; 1.5.25 succeeds more often but still fails. Restarting agy always recovers. Other MCP clients tested with the same server (Claude Code, Codex CLI, Copilot CLI, Grok CLI) re-initialize and call the tool on the first instruction.
````

## 23. W-24: BL-035 Windows の許可の画面と時間切れ

### 23.1 1 回目の結果

- (a) 許可の画面: 依頼の不足で、定義の既定の引数 (許可を求めない設定) で起動したため、Claude Code 2.1.336、Codex 0.174.0、Grok 1.0.104、agy 1.5.25 のどれも許可の画面を出さずに `hostname` を実行しました。許可を求める設定 (WSL と同じ) でやり直します。agy は、Git for Windows の `hostname.exe` で失敗した後、`System32` の `hostname.exe` で答えました。
- (b) 時間切れ: 一回限りの実行 (5 秒で打ち切り) は、6 つの CLI で、5 秒後に残ったプロセスはありませんでした。対話の画面を終了のキーなしで止める経路は、Copilot CLI 1.0.121 で、Copilot CLI が作業フォルダーで起動した C# の言語サーバーと `conhost.exe` が残りました (Windows 側セッションが PID で終了)。ほかの 5 つは残りませんでした。
- 見つかった基盤の不具合 (3 章に従って止め、Q-039、Q-040 で利用者が A を選択。LADR-016):
  - Codex 0.174.0 は、コマンドを実行した応答で、完了の目印 (`Worked for`) を答えの前に描き、答えの後には描きません。基盤の完了の判定 (目印が完了の語の後にあること) が成立せず、`complete=False` になりました (WSL でも同じ)。直し: 目印が、その指示の行 (完了の語の小文字のトークンを含む) より後にあり、作業中の表示がない場合も完了とします。自己試験を加え、WSL の Codex 0.174.0 で `complete=True` を確かめました。
  - Windows の対話の画面の終了は、直接の子のプロセスだけを終了させていました。直し: 起動したプロセスの PID を起点に `taskkill /T /F` で子孫まで終了させます。子孫の終了を確かめる自己試験を加えました (WSL で合格。Windows は再確認で確かめます)。

## 24. W-25: Kiro CLI の Windows での評価

- 環境: Windows 11 (PowerShell)、Kiro CLI 3.8.2 (V3、`--trust-all-tools`、専用のエージェント、モデルは auto)、新しい方式のサーバー。各項目は最大 2 回。基盤シナリオ 1 から 6 は、W-16 (a) の結果 (6 つとも `done`) を使います。

| 項目 | 結果 |
|---|---|
| K-01 案内 | 合格 (参加の前後とも、最初の見出しと最後の節の見出しを正しく答えた。最後の行はコードの囲みで、画面の描画で表示が変わるため、自動の判定は不一致) |
| K-02 プロフィール | 不合格 (下記) |
| K-03 プロフィールの更新 | 不合格 (最初の参加で K-02 と同じく申告なし)。同じ名前での参加し直しによるブランチの更新は機能した |
| K-04 repository と branch | 合格 |
| K-05 名前の正規化 | 合格 |
| K-06 チャット | 合格 |
| K-07 メモリ | 合格 |
| K-08 複数ユーザー | 合格 |
| K-09 `shared` とルーム | 合格 |
| K-10 認証 | 合格 (`user rotate` の後の古いトークンでは参加できない。WSL で見た OAuth の 404 と終了コード 3 は、Windows では観測していない) |
| K-11 回復 (新しい仕様) | 合格 (参加の時間切れの後と、サーバーの起動し直しの後に、参加し直して受信) |
| K-12 CLI の方式 (新しい仕様) | 合格 (`connection add` の後、MCP なしの専用のエージェントが `tools` と `call` で参加、ブランチの範囲の送受信、メモリ) |

Table: Kiro CLI 3.8.2 の Windows の結果

- K-02: origin のないフォルダーでは、プロフィールを正しく申告しました。Git のリポジトリのフォルダー (origin とブランチあり) では、4 回とも、`lounge_help` を読まず、リポジトリ、ブランチ、マシンが空のまま参加しました。WSL の Kiro CLI 3.8.2 と新しい方式のサーバーで、同じ指示を 2 回試すと、2 回ともリポジトリとブランチを申告しました。Kiro CLI のセッションの記録では、Windows の Kiro CLI は `lounge_join` の説明だけを読み込み、`lounge_help` を読まず、コマンドも実行せずに参加していました。origin のないフォルダーでは、フォルダーを渡したため、サーバーがマシンの名前を求めるエラーを返し、それに従って `hostname` を実行して申告しました。サーバーは仕様どおりに動いています (プロフィールのない参加を受け付ける)。扱いは Q-041 で確認しています。

### 23.2 基盤を直した後の再確認 (Windows)

- 自己試験: 72 件、エラー 0、スキップ 2 (子孫の終了を確かめる試験は合格)。
- (a) 許可を求める設定 (WSL と同じ) で、`hostname` を実行させました。
  - Codex 0.174.0 (`--sandbox workspace-write --ask-for-approval on-request`、サンドボックスの外での実行を求める指示): `Would you like to run the following command?` (`1. Yes, proceed (y)`) が出て、定義の `y` で応答し、完了しました (許可 1 回)。直した完了の判定で `complete=True` になりました。
  - agy 1.5.25 (`--mode accept-edits`): `Requesting permission for:` と `Run this command?` (`1. Yes, run command` が選択済み) が出て、定義の Enter で応答し、完了しました (許可 1 回)。
  - Claude Code 2.1.336 (`--permission-mode default`) と Grok 1.0.104 (`--permission-mode default`): 許可の画面は出ずに `hostname` を実行し、完了しました。読み取りだけのコマンドとして扱われたとみています (推定)。書き込むコマンドで観測し直します。
  - 画面の文字列と許可のキーは、Codex と agy で、WSL で確かめた定義 (`approvals`) と一致しました。
  - 書き込むコマンド (作業フォルダーの中の `mkdir`) での観測し直し: Claude Code 2.1.336 は、許可の画面を出しましたが、見出しが `PowerShell command` で (Windows の Claude Code は PowerShell のツールでコマンドを実行します)、定義 (`Bash command`) に合わず、応答できませんでした。観測した値 (`PowerShell command` の見出しの下の `Do you want to proceed?`、Enter) を定義と自己試験に加えました (最終仕様 8.9)。加えた後の再確認 (Windows): 自己試験は 73 件、エラー 0、スキップ 2。Claude Code は、許可の画面に定義の Enter で応答し (許可 1 回)、完了しました (フォルダーは作成された)。Grok 1.0.104 は、`--permission-mode default` でも、作業フォルダーの中への書き込みに許可の画面を出しませんでした。
- (b) 直した基盤でのやり直し: Copilot CLI 1.0.121 の対話の画面を終了のキーなしで止めると、言語サーバーを含む子孫がすべて終了し、5 秒後に残ったプロセスはありませんでした。Codex 0.174.0 の一回限りの実行 (5 秒で打ち切り) と、対話の画面の停止も、残りはありませんでした。

## 25. W-25 の続き: Kiro CLI の指示ファイルでの回避 (Q-041)

- 方法: K-02 と同じ Git のリポジトリのフォルダー (毎回新しく作成) に、`lounge_help` の「Snippet for instruction files」の文面を `AGENTS.md` として置き、指示は「セッション名で参加して」だけにしました。Kiro CLI 3.8.2 (auto)、Windows。
- 結果: 2 回とも、Kiro CLI は `lounge_help` を読み込み (1 回は本文の取得、1 回は説明の読み込みだけ)、PowerShell でユーザー名、マシンの名前、origin、リポジトリの最上位のフォルダー、ブランチを調べて、プロフィール (リポジトリ、ブランチ、マシン、OS のユーザー) を正しく申告しました。`AGENTS.md` を読むツールの呼び出しは記録にありません (Kiro CLI が作業フォルダーの `AGENTS.md` を文脈に入れているかは、記録からは確かめられません)。
- 参考: `AGENTS.md` を置かず、指示を「`lounge_help` に従って参加して」にした 1 回も、`lounge_help` を読み、プロフィールを正しく申告しました。
- まとめ: 指示ファイル (`AGENTS.md` のスニペット) か、`lounge_help` に従うよう伝える指示で、Windows の Kiro CLI もプロフィールを申告しました (3 回中 3 回)。指示だけ (指示ファイルなし) では申告しないことがあります (4 回中 4 回)。原因の切り分け (OS かモデルか) は、引き継ぎます。

## 26. W-28: 最後の試験

- WSL (Linux x86_64、Go 1.27.4、Python 3.12.15): `gofmt -l` は差分なし。`go vet ./...` (Linux、`GOOS=windows`、`GOOS=darwin`)、`go test -race ./...`、`make dist` (6 つの対象)、`python3 -m unittest discover -s scripts/interactive/tests` (73 件) が、すべて通りました。
- Windows 11 (Go 1.27.4 windows/amd64、Python 3.14.3。WSL の作業ツリーを複製): `go vet ./...` と `go test ./...` が通りました (スキップは、0.0.0.0 で待ち受ける `TestServeRemoteWarning` と、POSIX の権限の `TestFilePermissions`)。`python -m unittest discover -s scripts/interactive/tests` は 73 件、エラー 0、スキップ 2。実行の間に、ファイアウォールのダイアログは出ず、規則も追加されませんでした。
- CI (GitHub Actions) は、プッシュの後に確かめます (未実施)。

## 27. W-30: 後片付け

- WSL: 5 つの CLI に agent-lounge の登録は残っていません。確認で起動したプロセスと、待ち受けているプロセスはありません。確認用のフォルダー (データベース、W-03 の現行の方式の実行ファイル、新しい方式とシナリオ 4 用の実行ファイル、ログ、画面の記録) と、一時フォルダーの確認用のフォルダーを削除しました。`make dist` の出力 (`dist/` と、スキルの `bin/`) は、Git の管理の外の通常のビルドの出力のため、残しています。
- Windows: 確認で起動したプロセスと、待ち受けているプロセスはありません。5 つの CLI に agent-lounge の登録は残っておらず、Kiro CLI の専用のエージェントの設定も残っていません。確認用のフォルダー (データベース、実行ファイル、作業ツリーの複製、記録) を削除しました。ファイアウォールの規則は W-20 で削除済みです。
- 一時フォルダーに、この案件より前の自己試験 (シンボリックリンクの試験の失敗) で残った空のフォルダーが 3 つあります。この案件のものではないため、削除していません (利用者に報告)。
- CLI が利用者のフォルダーに残す履歴は、片付けの対象にしていません。

## 28. main との統合の後の試験

並行案件 `kiro-windows` のコミットを含む `main` と統合した後の作業ツリーで、確かめ直しました。

- WSL (Linux x86_64、Go 1.27.4、Python 3.12.15): `gofmt -l` は差分なし。`go vet ./...` (Linux、`GOOS=windows`、`GOOS=darwin`)、`go test -race ./...`、`python3 -m unittest discover -s scripts/interactive/tests` (76 件) が通りました。
- Windows 11 (Python 3.14.3。WSL の作業ツリーを複製): 自己試験は 76 件で、エラー 0、スキップ 2 (`PWD` の試験と、シンボリック リンクを作れない環境でのシンボリック リンクの試験)。CLI は起動していません。
- GitHub Actions の CI (`main` へのプッシュの後): `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build` がすべて成功しました。
