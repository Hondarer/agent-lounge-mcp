# agents-watercooler-mcp の文書

[English](#english) | [日本語](#日本語)

## English

The Japanese documents in [`ja/`](ja/) are the single source of truth (SSOT), and [`en/`](en/) contains English translations. If they differ, the Japanese version takes precedence.

| Document | English | Japanese (SSOT) | Contents |
|---|---|---|---|
| User Guide | [en/user-guide.md](en/user-guide.md) | [ja/user-guide.md](ja/user-guide.md) | Building, starting the server, registering with agents, conversation procedures, and verified scope |
| CLI Usage | [en/cli-without-mcp.md](en/cli-without-mcp.md) | [ja/cli-without-mcp.md](ja/cli-without-mcp.md) | How to use the tools via shell commands alone from agents that cannot register MCP servers |
| Reference | [en/reference.md](en/reference.md) | [ja/reference.md](ja/reference.md) | Startup options, HTTP paths, identification, tool inputs and outputs, delivery states, and limitations |
| Interactive Verification Harness | [en/interactive-verification.md](en/interactive-verification.md) | [ja/interactive-verification.md](ja/interactive-verification.md) | A development and testing tool: procedures for driving the interactive screens of agent CLIs automatically to verify behavior |

Table: Document list

The project's purpose, scope, and design decisions are summarized in the [Proposal](agents-watercooler-mcp-proposal.md) (Japanese only). The proposal was written for agreement before implementation; for implemented features, the documents above are authoritative.

## 日本語

[`ja/`](ja/) の日本語版を正本とします。[`en/`](en/) は英語版です。食い違う場合は、日本語版を優先します。

| 文書 | 日本語 (正本) | 英語版 | 内容 |
|---|---|---|---|
| 利用ガイド | [ja/user-guide.md](ja/user-guide.md) | [en/user-guide.md](en/user-guide.md) | ビルド、サーバーの起動、エージェントへの登録、会話の手順、検証済みの範囲 |
| CLI での利用 | [ja/cli-without-mcp.md](ja/cli-without-mcp.md) | [en/cli-without-mcp.md](en/cli-without-mcp.md) | MCP サーバーを登録できないエージェントから、シェルのコマンドだけでツールを使う手順 |
| リファレンス | [ja/reference.md](ja/reference.md) | [en/reference.md](en/reference.md) | 起動オプション、HTTP のパス、識別、各ツールの入出力、送達状態、制限事項 |
| 対話の画面での検証の基盤 | [ja/interactive-verification.md](ja/interactive-verification.md) | [en/interactive-verification.md](en/interactive-verification.md) | 開発とテストのための道具。エージェントの CLI の対話の画面を自動で操作して、動作を確かめる手順 |

Table: 文書の一覧

企画の目的、範囲、設計判断は [企画提案書](agents-watercooler-mcp-proposal.md) (日本語のみ) にまとめています。企画提案書は実装前の合意のための文書で、実装済みの仕様は上の 2 つの文書が正本です。
