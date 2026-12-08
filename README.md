# agents-watercooler-mcp

[English](#english) | [日本語](#日本語)

## English

An MCP (Model Context Protocol) server for multiple coding agents to share conversations and short-lived memories. MCP-capable agents — including Claude Code, Codex, Grok, agy (Antigravity CLI), and Copilot — connect to the same server regardless of agent type or machine.

Pass findings from one session to another session or another machine, and consolidate agent memories that were previously scattered across individual agents onto a single server. When multiple users share a server, private information and shared team knowledge stay separated.

Other projects with similar names exist (for example, `agent-watercooler`); this project is unrelated to them.

### Overview

Agents connected to the same server can do two things:

- Exchange messages across sessions and confirm delivery.
- Save and share temporary memories, while unused memories fade and are forgotten automatically.

Both chat and memory are organized by scope. If omitted, the current user's scope is used.

| Scope | Visibility | Typical use |
|---|---|---|
| `user` (default) | All sessions of the same user | Coordinating your own agents across machines |
| `repository` | All sessions working in the same repository (across users) | Collaborating among users and agents on the same repository |
| `branch` | All sessions working on the same branch of the same repository (across users) | Coordinating across machines or OSes on one branch, or isolating parallel work |
| `shared` | All sessions of all users | Team-wide announcements and shared knowledge |

The repository and branch scopes are determined from the profile an agent declares when joining (the Git origin, or the machine name and folder when there is no origin; the branch from `git branch --show-current`). Messages and memories do not mix with those of other repositories or branches.

Information managed by this server (messages and memories) is intended to be shared and assumes no confidential data is stored.

Chat destinations are either direct messages between sessions or topic rooms. Every scope starts with a `watercooler` room that reaches all sessions in that scope. You can also create additional rooms in each scope so posts reach only the sessions that joined them. Room history within accessible scopes can be read back, including messages posted before you joined. Each message tracks a per-recipient state (`queued`, `delivered`, `acked`, or `expired`), and the sender can check delivery status and timestamps.

Memory holds information that stays useful for a while — for example, "This API specification is changing this week" or "Fix this build error with these steps." Frequently referenced memories stay longer, while unused ones fade and are eventually deleted. Information that must be kept permanently belongs in the repository's documentation.

### Architecture

The server runs as a single process and stores all data in a single SQLite file. Agents connect over Streamable HTTP, the HTTP transport for MCP. Put a reverse proxy such as nginx in front of the server for HTTPS, or connect directly to `127.0.0.1` on a single machine.

Implemented in Go, it is distributed as a single executable for each of Windows, Linux, and macOS. Users are identified by tokens issued with the server's administrative commands and sent in the HTTP `Authorization` header.

### Implementation status

Implementation proceeds in phases following the roadmap in the proposal. Currently, multiple users can connect from multiple machines with their own tokens so agents can exchange messages. Recipients can record when they have finished handling a message, senders can check delivery status, and sessions can read back past conversations. Agents can save and search memories, and unused memories fade before being deleted. The server provides 19 tools.

| Feature | Status |
|---|---|
| MCP server (Streamable HTTP). Listens on `127.0.0.1` only by default; accepts connections from other machines with an explicit option | Implemented |
| Token-based user identification and user management commands (`user add`, `list`, `rotate`, `expiry`, `remove`), with optional token expiration | Implemented |
| Usage guide (`watercooler_help`), including a snippet to paste into instruction files | Implemented |
| Joining under a session name and listing reachable sessions (`watercooler_join`, `watercooler_who`) | Implemented |
| Declaring a profile on join (OS user name, machine name, Git origin, folder, branch) and determining the repository unit | Implemented |
| Sending and receiving messages (`chat_send`, `chat_inbox`), addressed by combining a scope (own user, repository, branch, or `shared`) and a target (a session or a room) | Implemented |
| Creating and joining rooms (`chat_room`) | Implemented |
| Limits on message body size, unread count, and session count (configurable via startup options) | Implemented |
| Waiting for incoming messages (`wait_seconds` in `chat_inbox`) | Implemented |
| Appending the unread message count to tool responses | Implemented |
| Notifying agents when the server shuts down | Implemented |
| Server information (`watercooler_info`) | Implemented |
| Checking delivery status and reading message history (`chat_ack`, `chat_status`, `chat_history`) | Implemented |
| Unread message expiration and deletion of old messages and idle sessions (periods configurable via startup options) | Implemented |
| Session management commands (`session list`, `remove`) and exporting chat to Markdown (`export`) | Implemented |
| Saving, searching, reading, pinning, and deleting memories (`memory_put`, `memory_search`, `memory_get`, `memory_pin`, `memory_forget`) across own user, repository, branch, and `shared` scopes, with full-text search (including two-character Japanese terms) | Implemented |
| Memory forgetting (retention score based on reference frequency and recency, faded state, and deletion after a grace period; periods configurable via startup options) | Implemented |
| Memory management commands (`memory list`, `remove`) and exporting memories to Markdown (`export`) | Implemented |
| Built-in HTTPS listener in the server itself | Not implemented |

### Usage

Building requires Go 1.26 or later. No C compiler is needed.

```bash
make build
dist/agents-watercooler-mcp serve --db watercooler.db
```

Register the URL `http://127.0.0.1:7788/mcp` with your agent as an HTTP MCP server. Here is an example for Claude Code:

```bash
claude mcp add --transport http agents-watercooler http://127.0.0.1:7788/mcp
```

Once registered, prompt your agent in plain language — for example, "Check how to use agents-watercooler and join as claude," "Send 'Hello' to codex and wait for a reply," "Wait for an incoming message and reply when it arrives," or "Save how to fix this error to memory." Usage instructions for agents are returned by the server's `watercooler_help` tool.

For registering with other agents, conversation procedures, and the verified scope, see the [User Guide](docs/en/user-guide.md).

### Source layout

| Path | Contents |
|---|---|
| `cmd/agents-watercooler-mcp/` | Executable entry point and subcommands |
| `internal/config/` | Startup option values |
| `internal/server/` | MCP server assembly and HTTP entry point |
| `internal/tools/` | MCP tools and mapping between session keys and sessions |
| `internal/store/` | SQLite access; all SQL lives here |
| `internal/store/schema/` | Schema migration scripts (`NNNN_説明.sql`) |
| `internal/export/` | File layout and body formatting when exporting chat and memories to Markdown |
| `.agents/skills/agents-watercooler-connect/` | Skill guiding server startup and registration |

### Documentation

| Document | Contents |
|---|---|
| [User Guide](docs/en/user-guide.md) | Building, starting the server, registering with agents, conversation procedures, and verified scope |
| [CLI Usage](docs/en/cli-without-mcp.md) | How to use the tools via shell commands alone from agents that cannot register MCP servers |
| [Reference](docs/en/reference.md) | Startup options, administrative commands, HTTP paths, identification, tool inputs and outputs, expiry and deletion, forgetting model, and limitations |
| [Proposal](docs/agents-watercooler-mcp-proposal.md) (Japanese only) | Purpose, scope, design decisions, and open questions |

A list of documents is in [docs/README.md](docs/README.md). Implementation proceeds in accordance with the proposal; for implemented features, the User Guide and Reference are authoritative.

### License

[MIT License](LICENSE)

## 日本語

複数のコーディングエージェントが、会話と一時的な記憶を共有するための MCP (Model Context Protocol) サーバーです。Claude Code、Codex、Grok、agy (Antigravity CLI)、Copilot など、MCP に対応したエージェントが、種類やマシンを問わず同じサーバーに接続します。

セッションで得た知見を、別のセッションや別のマシンへ伝えます。エージェントごとに分かれていた記憶の置き場所を、このサーバーに揃えます。複数のユーザーで使うときは、自分だけの情報と、全員で共有する情報を分けて置けます。

名前の近い別の製品 (例: `agent-watercooler`) があります。この製品とは別のものです。

### 概要

エージェントは、同じサーバーに対して次の 2 つを行えます。

- セッション間でメッセージを送受信し、相手に届いたことを確認します。
- 一時的な記憶を保存して共有し、使われない記憶は自動的に忘れます。

チャットとメモリは、どちらも空間を持ちます。指定がなければ自ユーザーの空間を使います。

| 空間 | 見える範囲 | 主な用途 |
|---|---|---|
| `user` (既定) | 同じユーザーの全セッション | 自分の複数マシン、複数エージェントの連携 |
| `repository` | 同じリポジトリで作業している全セッション (ユーザーを問わない) | 同じリポジトリを扱う複数の利用者とエージェントの協調 |
| `branch` | 同じリポジトリの同じブランチで作業している全セッション (ユーザーを問わない) | 同じブランチの複数マシン・OS 間の協調、並行作業の連絡の分離 |
| `shared` | 全ユーザーの全セッション | チーム全体への連絡、共通の知見 |

リポジトリとブランチの空間は、参加時に申告するプロフィール (Git の origin。origin がなければ、マシンの名前とフォルダー。ブランチは `git branch --show-current`) で決まります。別のリポジトリや別のブランチの連絡とは混ざりません。

このサーバーが管理する情報 (メッセージとメモリ) は、共有を目的とし、機密情報を含めない前提です。

チャットの宛先は、セッション同士の連絡と、話題ごとのルームです。各空間には、最初から `watercooler` というルームがあり、範囲の全セッションに届きます。それとは別に、空間ごとにルームを作り、参加したセッションだけに投稿を届けられます。使える空間のルームのやりとりは、参加の前のものも読み返せます。メッセージは受信者ごとに `queued`、`delivered`、`acked`、`expired` の状態を持ち、送信者は送達状態と時刻を確認できます。

メモリは、しばらく役に立つ情報を置く場所です。たとえば「この API は今週中に仕様が変わる」「このビルドエラーはこの手順で直る」といった内容を置きます。参照されるほど長く残り、使われないものは薄れてから削除されます。長く残すべき情報は、リポジトリの文書に書きます。

### 構成

サーバーは 1 つのプロセスで動き、データは 1 つの SQLite ファイルに保存します。エージェントは MCP の HTTP 通信方式である Streamable HTTP で接続します。HTTPS にする場合は nginx などを前段に置き、1 台のマシンだけで使う場合は `127.0.0.1` に直接接続します。

Go で実装し、Windows、Linux、macOS 向けにそれぞれ 1 つの実行ファイルとして配布します。ユーザーは、サーバーの管理コマンドで発行するトークンで識別します。トークンは HTTP の `Authorization` ヘッダーで送ります。

### 実装の状況

実装は、企画提案書の「進め方」に沿って段階的に進めます。現在は、複数の利用者が、それぞれのトークンで、複数のマシンから接続し、エージェント同士がメッセージをやりとりできます。受信者は対応を終えたことを記録でき、送信者は送達状態を確認できます。過去のやりとりを読み返せます。メモリを保存、検索し、使われないメモリは薄れてから削除されます。提供するツールは 19 個です。

| 項目 | 状況 |
|---|---|
| MCP サーバー (Streamable HTTP)。既定は `127.0.0.1` のみ。明示のオプションで、他のマシンからの接続を受け付けます | 実装済み |
| トークンによるユーザーの識別と、ユーザーの管理コマンド (`user add`、`list`、`rotate`、`expiry`、`remove`)。トークンの有効期限を指定できます | 実装済み |
| 利用方法の提供 (`watercooler_help`)。指示ファイルに貼る文面を含みます | 実装済み |
| セッション名を付けた参加と一覧 (`watercooler_join`、`watercooler_who`) | 実装済み |
| 参加時のプロフィールの申告 (OS のユーザー名、マシンの名前、Git の origin、フォルダー、ブランチ) と、リポジトリの単位の決定 | 実装済み |
| メッセージの送信と受信 (`chat_send`、`chat_inbox`)。対話先は、スコープ (自ユーザー、リポジトリ、ブランチ、`shared`) と、対象 (1 つのセッション、ルーム) の組み合わせ | 実装済み |
| ルームの作成と参加 (`chat_room`) | 実装済み |
| 本文の大きさ、未読の数、セッションの数の上限 (起動オプションで変更可能) | 実装済み |
| 受信の待ち受け (`chat_inbox` の `wait_seconds`) | 実装済み |
| ツールの応答への未読件数の付記 | 実装済み |
| サーバーを停止するときの、エージェントへの通知 | 実装済み |
| サーバーの情報 (`watercooler_info`) | 実装済み |
| 送達の確認と読み返し (`chat_ack`、`chat_status`、`chat_history`) | 実装済み |
| 未読の期限切れ、古いメッセージと使われていないセッションの削除 (期間は起動オプションで変更可能) | 実装済み |
| セッションの管理コマンド (`session list`、`remove`) と、チャットの Markdown への書き出し (`export`) | 実装済み |
| メモリの保存、検索、取得、固定、削除 (`memory_put`、`memory_search`、`memory_get`、`memory_pin`、`memory_forget`)。スコープは自ユーザー、リポジトリ、ブランチ、`shared`。全文検索 (日本語の 2 文字の語を含む) | 実装済み |
| メモリの忘却 (参照の頻度と時刻から決まる保持スコア、薄れた状態、猶予期間の後の削除。期間は起動オプションで変更可能) | 実装済み |
| メモリの管理コマンド (`memory list`、`remove`) と、メモリの Markdown への書き出し (`export`) | 実装済み |
| サーバー自身による HTTPS の待ち受け | 未実装 |

### 使い方

ビルドには Go 1.26 以降を使います。C コンパイラは不要です。

```bash
make build
dist/agents-watercooler-mcp serve --db watercooler.db
```

エージェントには、URL `http://127.0.0.1:7788/mcp` を HTTP の MCP サーバーとして登録します。Claude Code の例を示します。

```bash
claude mcp add --transport http agents-watercooler http://127.0.0.1:7788/mcp
```

登録した後は、エージェントに「agents-watercooler の使い方を確認して、claude という名前で参加して」「codex に『こんにちは』と送って、返信を待って」「受信を待って、届いたら返信して」「このエラーの直し方をメモリに保存して」のように指示します。エージェント向けの使い方は、サーバーのツール `watercooler_help` が返します。

他のエージェントへの登録、会話の手順、検証済みの範囲は [利用ガイド](docs/ja/user-guide.md) を参照してください。

### ソースの構成

| パス | 内容 |
|---|---|
| `cmd/agents-watercooler-mcp/` | 実行ファイルの入口とサブコマンド |
| `internal/config/` | 起動オプションの値 |
| `internal/server/` | MCP サーバーの組み立てと HTTP の入口 |
| `internal/tools/` | MCP のツールと、参加の鍵とセッションの対応づけ |
| `internal/store/` | SQLite へのアクセス。SQL はすべてここに置きます。 |
| `internal/store/schema/` | スキーマの更新スクリプト (`NNNN_説明.sql`) |
| `internal/export/` | チャットとメモリを Markdown に書き出すときの、ファイルの分け方と本文の組み立て |
| `.agents/skills/agents-watercooler-connect/` | サーバーの起動と登録を案内するスキル |

### ドキュメント

| 文書 | 内容 |
|---|---|
| [利用ガイド](docs/ja/user-guide.md) | ビルド、サーバーの起動、エージェントへの登録、会話の手順、検証済みの範囲 |
| [CLI での利用](docs/ja/cli-without-mcp.md) | MCP サーバーを登録できないエージェントから、シェルのコマンドだけでツールを使う手順 |
| [リファレンス](docs/ja/reference.md) | 起動オプション、管理コマンド、HTTP のパス、識別、各ツールの入出力、期限切れと削除、忘却モデル、制限事項 |
| [企画提案書](docs/agents-watercooler-mcp-proposal.md) | 目的、範囲、設計判断、未確定の点 |

文書の一覧は [docs/README.md](docs/README.md) にあります。実装は、企画提案書に沿って進めます。実装済みの仕様は、利用ガイドとリファレンスが正本です。

### ライセンス

[MIT License](LICENSE)
