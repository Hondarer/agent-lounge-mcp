<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-08 20:09:56 JST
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
