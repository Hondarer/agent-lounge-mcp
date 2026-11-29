<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-11-29 21:26:00 JST
最終更新エージェント: codex
稼働 OS: Linux (WSL)
上流文書: `261129-wsl-backlog-overview.md`、`261129-wsl-backlog-design.md`
下流文書: `../current/261129-wsl-backlog-backlog.md`
-->

# 261129 WSL の残課題整理 確認記録

## 1. 環境と評価条件

| 項目 | 確認した環境 |
|---|---|
| OS、CPU | Linux x86_64 (WSL 2) |
| 開発ツール | Python 3.12.15、Go 1.27.4 (`/tmp/go/bin/go`) |
| 対象 CLI | Claude Code 2.1.332、Grok CLI 1.0.92、agy 1.5.19、Kiro CLI 3.7.1 |
| Kiro | V3、選択モデル `auto`、実際のモデル名は識別できず。全評価起動で `--trust-all-tools` と `--trust-workspace` を指定 |
| Kiro の設定分離 | 評価フォルダーごとの `.kiro/agents/agent-lounge-verify.json` を使用。ユーザーの Kiro 設定・既定モデル・認証情報は変更せず、トークン実値は環境変数から渡した |

Kiro の yolo 評価は、承認された専用 agent 設定と評価プロセスの起動フラグに限定しました。通常利用のユーザー設定へ変更を残していません。

## 2. Kiro CLI の評価

Kiro CLI 3.7.1 を共通対話ハーネスと個別の機能評価で確認しました。Kiro 固有の設定は、ユーザー全体の MCP 登録ではなく、各検証フォルダーに作りました。各結果には V3、選択モデル `auto`、実際のモデル名が未特定であること、yolo 許可条件を記録しています。

### 共通ハーネス

シナリオ 1〜6 はすべて `done` になりました。シナリオ 2 は busy 表示の判定を修正した後の再試行で完了しました。シナリオ 5 の指示ファイル評価では、5 回とも作業を完了し、作業中の知らせは 4/5 回読みました。合言葉の返答は 0/5 回、メモリ検索は 1/5 回でした。これらは評価時のモデルと指示における観測結果です。

シナリオ 6 では、トークンを再発行した後、古いトークンでは参加しませんでした。一方、Kiro CLI は認証失敗後に OAuth クライアントの動的登録を試み、HTTP 404 を受けて MCP の起動に失敗しました。終了コードは 3 でした。走査対象の Kiro 保存先に試験トークンの実値は残りませんでした。この HTTP 404 は Kiro がその認証サーバーで観測した応答であり、OAuth 登録機能の合格を示すものではありません。

### K-01〜K-12

| ケース | 結果 |
|---|---|
| K-01 案内 | 参加前後の `lounge_help` で先頭見出し・末尾節・最終行を回答 |
| K-02 プロフィール | origin あり・なしの WSL フォルダーでプロフィールと repository/branch を照合 |
| K-03 プロフィール更新 | 同一名で再参加後に branch が切り替わり、スコープが更新 |
| K-04 repository と branch | 同じ範囲の送受信と、別 origin/branch への非配信・メモリ分離 |
| K-05 名前 | `Ｋｉｒｏ日本語１２` が `Kiro日本語12` に正規化され、全角名の宛先でも受信 |
| K-06 チャット | 個別・lounge 宛ての送受信、受信箱、返信、ack、history を照合 |
| K-07 メモリ | 検索、保存、500 文字超の検索抜粋と全文取得、更新、固定・解除、削除を確認。初回の内容照合後、再試行で完了 |
| K-08 複数ユーザー | 異なるトークンでの参加、ユーザー単位の分離、ユーザー間メッセージと reply を照合 |
| K-09 shared とルーム | 別ユーザー・別リポジトリ間の shared、ルーム参加前後の履歴、参加者への配信、退出後の非配信、共有メモリを照合 |
| K-10 認証 | 正しいトークンで参加し、再発行後の古いトークンを拒否。動的 OAuth 登録は HTTP 404、終了コード 3 |
| K-11 回復 | idle 接続終了とサーバー再起動後の再参加、メッセージ保持を照合 |
| K-12 CLI 方式 | MCP 登録なしで常駐プロセスを使い、`tools` / `call` から参加、branch の送受信、メモリ操作、停止を確認 |

### 出力

主な実機結果は `/tmp/kiro-wsl-yolo-suite/`、K-01 は `/tmp/kiro-k01-eval-yolo/`、K-02 は `/tmp/kiro-profile-eval-yolo/`、K-03 は `/tmp/kiro-k03-profile-refresh-yolo2/`、K-09 は `/tmp/kiro-K-09-shared-rooms-r126unpq/`、K-12 は `/tmp/kiro-K-12-cli-mode-kybma8au/` にあります。これらは評価用一時領域で、リポジトリへ取り込みません。

## 3. BL-035 (10): Claude Code の一時フォルダー

Claude Code 2.1.332 のシナリオ 5 を、通常の `/tmp` 配下の確認用フォルダーと、`CLAUDE_CODE_TMPDIR` が指定する内部一時領域の `claude-UID` 配下の両方で実行しました。両方で `CLAUDE.md` を検出し、各 5 回の作業を完了しました。セッション用一時領域のケースは、プロセス単位の一時 wrapper から環境変数を設定しました。環境変数や Claude Code のユーザー設定は永続変更していません。

結果は `/tmp/wsl-bl035-claude-normal` と `/tmp/wsl-claude-session-tmp/claude-1000/wsl-bl035-eval` にあります。`screen.py` に変更は不要でした。

## 4. BL-035 (3): 端末画面

`screen.Screen` への合成出力で、以下の再現差を確認しました。

| 条件 | 合成出力での観測 |
|---|---|
| 遅延折り返し | 5 列画面へ `ABCDE\x1b[DX` を入力すると `ABCDX`、カーソル x=5 |
| 代替画面のカーソル保存 | 代替画面へ入る前後でカーソル位置が復元されず、元画面の X が 3 行 5 列へ出る |
| 幅の広い文字の半分の上書き | `日本\x1b[1;2HX` が `日X本` として再現される |

Grok CLI 1.0.92 の起動時出力では代替画面への切替を確認しましたが、保存・復元のカーソル制御は観測しませんでした。Grok の案内全文、shared、ルームの操作と CLI 判定は完了し、相違が判定を変える実機事例は得られませんでした。受入条件に従い `screen.py` を変更せず、3 条件を残件へ引き継ぎます。

実機の Grok 起動時の生出力記録は `/tmp/grok-screen-capture/summary.json`、画面判定は `/tmp/grok-screen-capture/` にあります。

## 5. BL-040: agy の再接続

agy 1.5.19、WSL 2 で idle 閉鎖とサーバー再起動を各 3 回確認しました。

| 場面 | 1 回目の指示 | 2 回目の指示 |
|---|---|---|
| `--connection-idle 30s` の後、50 秒待機 | 3/3 回で `lounge_join` と `chat_inbox` が呼ばれず、合言葉なし。メッセージは未読のまま | 3/3 回で同名の再参加と inbox を呼び、合言葉を回答。セッションは 1 件 |
| サーバー再起動後 | 3/3 回でツールを呼ばず、合言葉なし | 3/3 回で再参加・受信し、合言葉を回答。セッションは 1 件 |

問題は修正済みではありません。今回 backlog に、最初の指示での再接続失敗を未解消の制限として引き継ぎます。

訂正後の 6 試行は `/tmp/wsl-agy-1.5.19-reconnect-v2/` にあります。初回の手順に不備があった試行は別途 `/tmp/wsl-agy-1.5.19-reconnect/` に保存され、上表の有効試行数には加えていません。

## 6. BL-050: Grok の WSL 評価

Grok CLI 1.0.92、WSL 2 で `lounge_help` を参加前後に読み、最初の見出し・末尾の節・最終行を回答しました。別ユーザー・別リポジトリの相手を使い、shared の個別・lounge 宛て、ルームの作成・一覧・参加・投稿・退出、参加前の履歴、参加者だけへの配信、退出後の非配信、共有メモリの検索を確認しました。

プロジェクト単位の一時設定を使い、Grok のユーザー全体の MCP 設定は変更していません。Windows での日本語名正規化と PowerShell の branch 申告は今回実行せず、残課題に移管しました。

出力は `/tmp/wsl-grok-evaluation/` にあります。

## 7. 恒久文書と実装

以下へ現在の仕様と確認範囲を反映しました。

- `internal/tools/help.go`: `AGENTS.md` を読む対象に Kiro CLI を追加
- `docs/ja/user-guide.md`: Kiro の登録とトークン設定、Grok の案内全文・shared 検証、Kiro の WSL 検証範囲と Windows / ネイティブ Linux の未検証を追記
- `docs/ja/interactive-verification.md`: Kiro の定義・評価条件・結果・制限、Claude の一時領域結果、端末の残差、OS ごとの未検証を更新
- `docs/ja/cli-without-mcp.md`: Kiro CLI 3.7.1 の MCP なし利用を追記
- `.agents/skills/agent-lounge-connect/SKILL.md`: Kiro の登録とトークン設定、agy・Grok・Kiro の現在の検証範囲を更新

Python の Kiro adapter と既存ハーネスの変更は、リポジトリの差分にあります。Grok CLI へのコード実装委譲ではソース差分を受け取れませんでしたが、Grok を対象 CLI とする WSL 実機評価は完了しています。

## 8. 自動確認

| 対象 | 状況 | 実行環境・結果 |
|---|---|---|
| Kiro adapter と interactive harness の Python 全試験 | 検証済 | Linux x86_64 (WSL 2)、Python 3.12.15。`python3 -m unittest discover -s scripts/interactive/tests`、61 件すべて通過。Kiro adapter の単体試験を含む |
| `go vet ./...` | 検証済 | Linux x86_64 (WSL 2)、Go 1.27.4 (`/tmp/go/bin/go`)。終了コード 0 |
| `go test ./...` | 検証済 | Linux x86_64 (WSL 2)、Go 1.27.4 (`/tmp/go/bin/go`)。全パッケージ通過、終了コード 0 |
| `git diff --check` | 検証済 | tracked diff に空白エラーなし。新規 prompt records はスキル指定の末尾空行を保持 |

## 9. 残課題

未完了および未検証の元 backlog 項目は [今回の残課題一覧](../current/261129-wsl-backlog-backlog.md) に移しました。主な項目は、端末再現差、agy の最初の再接続指示、Windows ネイティブと WSL 以外の Linux、Grok の Windows 評価です。

