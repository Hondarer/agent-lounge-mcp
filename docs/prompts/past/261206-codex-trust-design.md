<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-06 23:34:00 JST
最終更新エージェント: kiro / セッション ID: sess_5caf6ee8-badc-458d-aff4-9413bbdaa556
稼働 OS: Linux (WSL)
上流文書: `261206-codex-trust-overview.md` (全体管理文書)、`261206-codex-trust-discussion.md` (検討用 Markdown)、`261206-codex-trust-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 Codex の信頼の画面 最終仕様

ファイル名: `261206-codex-trust-design.md`

## 1. 目的と範囲

検証の基盤 (`scripts/interactive/`) が、Git のリポジトリを作業フォルダーにしても Codex の対話の画面を動かせ、確認用フォルダーの信頼の記録を、記録を書かない起動の指定が使える CLI (Codex、agy) の利用者の設定に書かないようにします。

- 対象: Codex、agy、Claude Code の対話の画面の起動。
- 記録を書かない起動の指定: Codex と agy。Claude Code には、観測で、記録を書かずに画面を出さない指定がなく、今のまま画面に応答します (3.4)。
- 対象外: Windows の実機での確認 (残課題 BL-064)、製品 (サーバー、Go のコード)、シナリオ。
- 変更するファイル: `scripts/interactive/harness/agents.py`、`scripts/interactive/tests/fake_agent.py`、`scripts/interactive/tests/test_harness.py`、`docs/ja/interactive-verification.md`。

## 2. 前提 (観測した事実)

環境は Linux x86_64 (WSL 2) です。

### 2.1 Codex 0.174.0

- Git のリポジトリを作業フォルダーにした起動で、`Trust this folder?` の画面が出ます。選択中の項目は `1. Trust and continue` で、`Enter` で応答します。応答すると、`config.toml` に `[projects."<作業フォルダー>"]` の `trust_level = "trusted"` が書かれます。
- 起動の指定 `-c 'projects={"<作業フォルダー>"={trust_level="trusted"}}'` (表の形) を付けると、画面は出ず、`config.toml` は変わりません。点で区切る形 (`projects."<作業フォルダー>".trust_level="trusted"`) では画面が出ます。
- 非対話の実行 (`codex exec --skip-git-repo-check`) には、この画面がありません。

### 2.2 agy 1.5.25

- 信頼されていない場所の新しいフォルダーで、`Do you trust the contents of this project?` の画面が出ます。選択中の項目は `> Yes, I trust this folder` で、`Enter` で応答します。信頼の記録は `~/.gemini/antigravity-cli/settings.json` の `trustedWorkspaces` (パスの配列) です。
- 起動のオプション `--settings` は、そのセッションだけで、保存しない設定です。`--settings '{"trustedWorkspaces":["<作業フォルダー>"]}'` を付けると、画面は出ず、`settings.json` は変わりません。

### 2.3 Claude Code 2.1.337

- 信頼されていない場所の新しいフォルダーで、`Quick safety check: Is this a project you created or one you trust?` の画面が出ます。選択中の項目は `❯ No, exit` で、`Yes, I trust this folder` は 2 つ目です。信頼の記録は `~/.claude.json` の `projects."<パス>".hasTrustDialogAccepted` です。
- `--settings '{"hasTrustDialogAccepted":true}'` を付けても、画面は出ます。信頼を表す `--settings` のキーは、公式の設定の資料にもありません。

> [!NOTE]
> 作業フォルダーの上の階層が信頼済みの場合は、画面が出ません。観測は、Claude Code と agy のどちらも、上の階層を信頼済みにしていない場所 (`/var/tmp` の下) で行いました。

## 3. 定義の変更 (`agents.py`)

### 3.1 作業フォルダーに依存する起動の引数と設定

`Definition` に次の 2 つの項目を加えます (既定は未設定)。

- `folder_args`: 作業フォルダーのパスから起動の引数を作る関数。`Agent.start` は、定義の対話の画面の起動の引数 (`interactive_args`) の後に付けて CLI を起動します。
- `folder_settings`: 作業フォルダーのパスから、設定のファイルへ加える内容 (辞書) を作る関数。`settings_args(cwd, trust_folder=True)` が、`settings` の内容に、この辞書の項目を加えて (同じキーは置き換えて)、設定のファイルを書き、それを渡すオプションを返します。`trust_folder` の既定は偽で、一回限りの実行 (`one_shot`) の呼び出しでは、この内容を加えません。`Agent.start` は `trust_folder=True` で呼びます。

Kiro CLI (adapter を使う起動) と一回限りの実行には、どちらも付けません。

### 3.2 Codex の定義

- `folder_args` は、Codex の対話の画面の起動すべてに、作業フォルダーを信頼する指定を付けます。作業フォルダーが Git のリポジトリかは判定しません。

```text
-c projects={"<作業フォルダー>"={trust_level="trusted"}}
```

- `<作業フォルダー>` は、`Path(cwd).resolve()` を文字列にし、TOML の基本文字列として書きます。`"`、`\`、制御文字は、TOML の基本文字列の規則で書き換えます (`json.dumps(..., ensure_ascii=False)` の結果は TOML の基本文字列として正しい)。
- 指定は、起動の間だけ有効です。`config.toml` は変わりません。起動の間、`projects` の表は指定の内容に置き換わるため、ほかのフォルダーの信頼の記録は、その起動では読まれません。
- `dialogs` に `("Trust this folder?", [ENTER])` を加えます。指定が効かず画面が出た場合に、`Enter` で応答します。応答の結果として `config.toml` に記録が書かれることは許容します。

> [!NOTE]
> 起動の指定を付けると、Codex は `Running without the shared background server: command-line configuration overrides ... requires embedded mode.` の警告を出します。この警告は、既存の `-c check_for_update_on_startup=false` だけでも出るため、この変更で新しく増えるものではありません。

### 3.3 agy の定義

- `folder_settings` は、`{"trustedWorkspaces": ["<作業フォルダー>"]}` を返します。`<作業フォルダー>` は `str(Path(cwd).resolve())` です。設定のファイルは JSON として書くため、パスの書き換えは `json.dumps` が行います。
- 設定のファイルは、既存の `permissions` と合わせて、agy の対話の画面の起動のたびに、`--settings` で渡します。利用者の `settings.json` には書きません。
- `dialogs` の `("Yes, I trust this folder", [ENTER])` は、指定が効かず画面が出た場合のために残します。応答の結果として `settings.json` に記録が書かれることは許容します。

### 3.4 Claude Code の定義

変更しません。画面 (`Yes, I trust this folder`、`[DOWN, ENTER]`) に、今のまま応答します。応答の結果として、`~/.claude.json` に確認用フォルダーの記録が書かれることは許容し、残課題にしません (試験機だけの内容で、製品の問題ではないため)。文書の制限事項に書きます。

## 4. 自己試験の追加

`scripts/interactive/tests/` に、次の試験を加えます。

| 試験 | 内容 |
|---|---|
| Codex の起動の引数の形 | `-c` の値が、パスに `\` と `"` を含む場合も含めて、`tomllib` で読み戻すと、そのパスを指す `projects` の表になること (Python が `tomllib` を持たない場合は省略) |
| Codex の定義の組み込み | Codex の定義が `folder_args` を持ち、`dialogs` に `Trust this folder?` と `Enter` があること。`folder_args` が、起動の引数の後に付くこと。一回限りの実行に付かないこと |
| agy の設定のファイル | `settings_args(cwd, trust_folder=True)` が書く設定のファイルに、既存の `permissions` と、作業フォルダーを指す `trustedWorkspaces` があること。既定 (`trust_folder` が偽) では `trustedWorkspaces` がないこと |
| 起動への付与 | `Agent.start` が、Codex では `folder_args` を、agy では `trustedWorkspaces` を含む設定のファイルを渡して起動すること。Claude Code など、ほかの定義の起動の引数が変わらないこと |
| 画面への応答 | 模擬の CLI (`fake_agent.py`) が `Trust this folder?` の画面を出し、基盤が `Enter` で応答して準備済みになること。模擬の CLI の確認の画面の文字列は、環境変数で指定できるようにする |

## 5. 文書の変更 (`docs/ja/interactive-verification.md`)

`docs/en/` はまだないため、`docs/ja/` だけを更新します。

- 「確認用の環境」の起動時の確認の記述に、Codex と agy は作業フォルダーを信頼する指定を付けて起動し、利用者の設定に記録を書かないこと、指定が効かずに画面が出た場合は応答し、記録が書かれることを書きます。Claude Code は、画面に応答し、記録が書かれることを書きます。
- 「CLI の定義の直し方」の表に `folder_args` と `folder_settings` の行を加えます。
- 「検証済みの範囲」に、次の行を加えます。結果は実施した確認に従って書きます。
    - Codex の起動の指定と信頼の画面 (実機。WSL 2、Codex 0.174.0)。
    - agy の起動の指定 (実機。WSL 2、agy 1.5.25)。
    - 指定が効かない場合の画面への応答 (Codex)。
    - 模擬の CLI を使った自己試験。
    - Windows の Codex と agy の起動の指定: 未検証。
    - macOS: `-` (実機がないため。CI の `macos-latest` の自己試験だけ)。
- 「制限事項」に、Claude Code の信頼の画面への応答が、`~/.claude.json` に確認用フォルダーの記録を残すことを書きます。

## 6. 受入条件

1. `go vet ./...`、`go test ./...`、`python3 -m unittest discover -s scripts/interactive/tests` が通る。自己試験の件数が、追加した試験の分だけ増える。
2. WSL の実機 (Codex 0.174.0) で、Git のリポジトリを作業フォルダーにして、基盤の `Agent.start` が信頼の画面に応答せずに準備済みになり、`Agent.ask` の応答が完了し、実行の前後で `~/.codex/config.toml` に差分がない。
3. 同じ作業フォルダーで、`folder_args` を外した Codex の定義の `Agent.start` が、`dialogs` により `Trust this folder?` に応答して準備済みになる (この確認で `config.toml` に記録が書かれることは許容する)。
4. WSL の実機 (agy 1.5.25) で、信頼されていない場所の新しいフォルダーを作業フォルダーにして、基盤の `Agent.start` が信頼の画面に応答せずに準備済みになり、`Agent.ask` の応答が完了し、実行の前後で `~/.gemini/antigravity-cli/settings.json` の `trustedWorkspaces` に差分がない。
5. 同じ作業フォルダーで、`folder_settings` を外した agy の定義の `Agent.start` が、`dialogs` により画面に応答して準備済みになる (記録が書かれることは許容する)。
6. WSL の実機 (Claude Code 2.1.337) で、信頼されていない場所の新しいフォルダーを作業フォルダーにして、基盤の `Agent.start` が、今のまま画面に応答して準備済みになる (記録が書かれることは許容する)。
7. `docs/ja/interactive-verification.md` に、5 章の変更が反映されている。Windows の Codex と agy は未検証、macOS は `-` と、理由つきで書かれている。
8. 残課題一覧に、Windows の Codex と agy の確認 (BL-064) と、CI の結果 (BL-065) が記録されている。Claude Code の記録が残ることは、残課題にしない。
