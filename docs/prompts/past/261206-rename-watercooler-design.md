<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-07 00:05:00 JST
最終更新エージェント: kiro / セッション ID: sess_5caf6ee8-badc-458d-aff4-9413bbdaa556
稼働 OS: Linux (WSL)
上流文書: `261206-rename-watercooler-overview.md` (全体管理文書)、`261206-rename-watercooler-discussion.md` (検討用 Markdown)、`261206-rename-watercooler-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 名前の変更 (agents-watercooler-mcp) 最終仕様

ファイル名: `261206-rename-watercooler-design.md`

> [!NOTE]
> この文書は、旧名と新名の対応を定義するため、旧名 (`agent-lounge` など) を含みます。作業の完了の後、この案件の記録は `docs/prompts/past` へ移ります。

## 1. 目的と範囲

製品の名前を `agent-lounge-mcp` から `agents-watercooler-mcp` に変えます。名前に由来する、コード、データ、設定、環境変数、ツールの名前、スキル、文書、検証の基盤の識別子を、一度にすべて新名へ置き換えます。旧名の読み取りと移行の処理は置きません (まだ実用化しておらず、旧名に依存する利用者はいません)。

- 対象: `docs/prompts/past` を除く、リポジトリのすべてのファイル (`docs/prompts/` の下は 6 章)。
- 対象外: `docs/prompts/past` の記録 (書き換えません)、Windows の実機での確認 (BL-064 へ引き継ぎ)。
- 機能の変更はしません。ツールの名前と、それに依存する文面以外の動作は、変わりません。

## 2. 名前の対応と置換の規則

### 2.1 対応表

| 旧 | 新 | 主な出現 |
| --- | --- | --- |
| `github.com/hondarer/agent-lounge-mcp` | `github.com/hondarer/agents-watercooler-mcp` | Go のモジュールのパス、import、`Makefile` の `-ldflags` |
| `agent-lounge-mcp` | `agents-watercooler-mcp` | 製品名、実行ファイル、`cmd/` のディレクトリ、保存場所、理由のキー (`agent-lounge-mcp/reason`)、登録のファイルの書式名、CI の成果物名 |
| `agent-lounge` (`agent-lounge-connect`、`agent-lounge-cli`、`agent-lounge-verify`、`agent-lounge-iv-` を含む) | `agents-watercooler` (`agents-watercooler-connect` など) | 各 CLI への登録名、スキル、検証の基盤の一時名 |
| `AGENT_LOUNGE_` | `AGENTS_WATERCOOLER_` | 環境変数 5 種 |
| `X-Agent-Lounge-Request` | `X-Agents-Watercooler-Request` | サーバーが読む HTTP ヘッダー (`internal/server/requests.go`) |
| `lounge`、`Lounge`、`LOUNGE` (上の規則に当たらないもの) | `watercooler`、`Watercooler`、`WATERCOOLER` | ツール名 (`lounge_join` など)、文中の語、パッケージ名 (`loungecli`)、ファイル名、型、関数、定数 (`LoungeRoom`)、部屋の名前、データベースの既定のファイル名 (`lounge.db`)、書き出しのファイル名 (`room-lounge.md`)、例の値 (`lounge.example.com`) |

ツール名は、`lounge_join`、`lounge_help`、`lounge_info`、`lounge_who` が、`watercooler_join`、`watercooler_help`、`watercooler_info`、`watercooler_who` になります。旧名のツールは提供しません。

### 2.2 適用の順序

置換は、次の順序で、大文字小文字を区別して行います。長い名前から先に置換し、短い規則の誤適用を防ぎます。

1. `X-Agent-Lounge` → `X-Agents-Watercooler`
2. `github.com/hondarer/agent-lounge-mcp` → `github.com/hondarer/agents-watercooler-mcp`
3. `agent-lounge-mcp` → `agents-watercooler-mcp`
4. `agent-lounge` → `agents-watercooler`
5. `AGENT_LOUNGE` → `AGENTS_WATERCOOLER`
6. `Lounge` → `Watercooler`、`LOUNGE` → `WATERCOOLER`、`lounge` → `watercooler`

置換の後、すべての Go のファイルに `gofmt -w` を適用します (名前の長さが変わるため、構造体のフィールドや表の桁位置、import の並びが変わります)。

## 3. ファイルとディレクトリの移動

`git mv` で、履歴を保って移動します。

| 旧 | 新 |
| --- | --- |
| `cmd/agent-lounge-mcp/` | `cmd/agents-watercooler-mcp/` |
| `internal/loungecli/` | `internal/watercoolercli/` |
| `internal/tools/lounge.go` | `internal/tools/watercooler.go` |
| `scripts/interactive/harness/lounge.py` | `scripts/interactive/harness/watercooler.py` |
| `.agents/skills/agent-lounge-connect/` | `.agents/skills/agents-watercooler-connect/` |
| `.agents/skills/agent-lounge-cli/` | `.agents/skills/agents-watercooler-cli/` |
| `docs/agent-lounge-mcp-proposal.md` | `docs/agents-watercooler-mcp-proposal.md` |

ファイルの内容の中の、`lounge` を含む名前 (テストの名前、`lounge_test.go` など) も、2 章の規則で置き換えます。ほかに、名前に `lounge` を含むファイルがある場合は、同じ規則で移動します。

## 4. 個別の扱い

### 4.1 公開済みのスキーマのスクリプト

`internal/store/schema/0001_init.sql` から `0010_room_members.sql` を、この案件に限って編集し、コメントとデータの値の旧名を消します。各領域の最初の部屋の名前は `'watercooler'` です (Go の定数 `WatercoolerRoom = "watercooler"` と一致)。既存のデータベースは、新しいスクリプトの内容と一致しないため、使えません。利用者は、データベースを作り直します。`AGENTS.md` の「公開済みのスクリプトは編集しない」の文面は、変えません。

### 4.2 保存場所と書式の名前

- 保存場所: `$XDG_RUNTIME_DIR/agents-watercooler-mcp/connections`、`agents-watercooler-mcp-UID/connections` (`/tmp` の下)、`%LOCALAPPDATA%\agents-watercooler-mcp\connections`。
- 登録のファイルの書式名: `agents-watercooler-mcp registration 1`、`agents-watercooler-mcp participant 1`。書式の版は変えません。旧名の書式のファイルは、読めません。
- 理由のコードのキー: `agents-watercooler-mcp/reason`。

### 4.3 ビルドと CI

- `Makefile`: 出力 `dist/agents-watercooler-mcp`、`./cmd/agents-watercooler-mcp`、`SKILL_DIR := .agents/skills/agents-watercooler-connect`、`-X github.com/hondarer/agents-watercooler-mcp/internal/version.Version=...`。
- `.github/workflows/ci.yml`: 成果物の名前 `agents-watercooler-mcp-${{ github.sha }}`。
- `.gitignore`: 旧名のパスを、新名のパスにする。

### 4.4 スキル

`.agents/skills/` の 2 つのスキルは、ディレクトリ名と、`SKILL.md` の `name` を、新名にします。同梱する実行ファイルの名前 (`bin/agents-watercooler-mcp-<OS>-<CPU>`) と、スクリプト (`scripts/probe.sh`、`scripts/chat-probe.sh`) の中の名前も、新名にします。

### 4.5 使い方の正本

`internal/tools/help.go` (`watercooler_help` が返す使い方) を、ツール名と、文中の語を含めて新名にします。使い方の変更は、正本が先で、文書がそれに従います (`AGENTS.md`)。

### 4.6 README の区別の記載

`README.md` に、名前の近い別の製品との区別を、1 文で書きます (日本語)。

```text
名前の近い別の製品 (例: `agent-watercooler`) があります。この製品とは別のものです。
```

`docs/README.md` は変えません (README を指す内容のため)。

## 5. 文書

`docs/en/` はまだないため、`docs/ja/` と `README.md`、`docs/README.md` (日本語のみ)、`AGENTS.md`、`docs/agents-watercooler-mcp-proposal.md` (日本語のみ) を、2 章の規則で更新します。`docs/ja/` の検証済みの範囲に、名前の変更の確認の行を加えます (9 章)。文書に、旧名への言及 (「旧称」など) は書きません。

## 6. `docs/prompts` の記録

- `docs/prompts/past`: 書き換えません。
- `docs/prompts/current` の、この案件以外の記録 (`261206-agent-backlog-*`、`261206-codex-trust-*`): 2 章の規則で、旧名を新名へ書き換えます。事実 (作業の内容) は変えません。ファイル名に旧名はありません。
- この案件の記録 (`261206-rename-watercooler-*`): 旧名と新名の対応を書くため、旧名を含みます。作業の完了の後、`docs/prompts/past` へ移します。移動の前に、この案件の未解決の項目 (Windows の実機の確認) を、`261206-codex-trust-backlog.md` の BL-064 へ引き継ぎ、BL-064 の題名と内容を、名前の変更の後の登録とシナリオの確認を含む形に広げます。対策元の `261206-agent-backlog-backlog.md` の BL-060 は、「対応済み」にします。

## 7. GitHub のリポジトリ名の変更

事前承認 (簡易 ADR の LADR-005) に従い、次の順で行います。

1. 成果物の承認の後、利用者の指示でコミットとプッシュをします (`origin` は旧 URL のまま)。
2. プッシュの後の CI (`test` の 3 つの OS と `build`) が通ることを確認します。
3. `gh repo rename agents-watercooler-mcp` を実行します。
4. `git remote set-url origin https://github.com/Hondarer/agents-watercooler-mcp.git` で `origin` を更新し、`git ls-remote origin` で到達できることを確認します。
5. リポジトリ名の変更は、CI を起動しません。変更の後の CI は、記録の移動 (6 章) のコミットをプッシュして確認します。

GitHub の説明文 (About) に旧名はありません。リポジトリ名を変えると、旧 URL は新 URL へ転送されます。

## 8. 利用者の環境

この案件の作業は、利用者の CLI の設定を、変更しません。この環境に、旧名で登録された MCP サーバー、旧名のスキルの複製、旧名の環境変数がある場合、それらは自動では変わりません (旧名に依存する利用者はいません)。検証の基盤が、確認の間だけ登録し、終わると解除します。

## 9. 受入条件

1. `docs/prompts/past` を除く、リポジトリのすべての追跡ファイルに、大文字小文字を区別せず `lounge` が出ない (`git grep -i lounge -- . ':!docs/prompts/past' ':!docs/prompts/current/261206-rename-watercooler-*'` の結果が空)。ファイル名にも出ない (`git ls-files | grep -i lounge` で、`docs/prompts/past` のほかに出ない)。
2. `gofmt -l .` の結果が空。`go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む)、`go test ./...` が通る。ビルドした実行ファイルの名前が `agents-watercooler-mcp` で、`--help` と `watercooler_help` の出力に旧名がない。
3. `python3 -m unittest discover -s scripts/interactive/tests` が通る。
4. WSL の実機で、ビルドしたサーバーを起動し、6 つの CLI (Claude Code、Codex、Copilot CLI、Grok、agy、Kiro CLI) の登録 (`agents-watercooler`) と、検証の基盤のシナリオ 1 から 6 を実行する。結果は `done` で、シナリオ 2 と 3 が合格する。合格しない場合は、原因が名前の変更でないことを確認する (モデルの応答のばらつきは、再実行して確認)。
5. CLI の方式 (`agents-watercooler-mcp connection add` とスキルの `probe.sh`) が、WSL で動く。
6. `docs/ja/interactive-verification.md` の検証済みの範囲に、名前の変更の確認の行がある (WSL の実機は検証済、Windows の実機は未検証、macOS は `-` と理由つき)。
7. `README.md` に、4.6 の記載がある。
8. プッシュの後の CI が、3 つの OS と `build` で通る。リポジトリ名の変更の後、`origin` が新 URL で到達でき、CI が通る。
9. `docs/prompts/current` の、この案件以外の記録に旧名がない。この案件の記録が `docs/prompts/past` にある。BL-060 が「対応済み」で、BL-064 が引き継ぎ後の内容になっている。
