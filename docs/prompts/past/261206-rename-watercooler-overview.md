<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-07 06:30:00 JST
最終更新エージェント: kiro / セッション ID: sess_5caf6ee8-badc-458d-aff4-9413bbdaa556
稼働 OS: Linux (WSL)
上流文書: `261206-agent-backlog-backlog.md` (対策元の残課題一覧。BL-060 を対策します)。
下流文書: `261206-rename-watercooler-discussion.md` (検討用 Markdown)、`261206-rename-watercooler-lightadr.md` (簡易 ADR)、`261206-rename-watercooler-design.md` (最終仕様)、`261206-rename-watercooler-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261206 名前の変更 (agents-watercooler-mcp) 全体管理

ファイル名: `261206-rename-watercooler-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261206-rename-watercooler-discussion.md`) に、決定事項は簡易 ADR (`261206-rename-watercooler-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `rename-watercooler`

検討用 Markdown の版: 4

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸ 未着手、🔁️ 実施中、🚫 ブロック中、⚠ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

作業 4 の対象は、最終仕様の 2 章から 6 章に従います。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (対策元 `261206-agent-backlog-backlog.md` の BL-060 の状態を「検討中」へ更新し、継続案件の開始を記録)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 (Q-001 から Q-008) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (Q-001 から Q-008。JST 日時、Git ユーザー名または発言者)
    - ✅ 1.4. Q-001 から Q-008 の回答に基づく簡易 ADR (LADR-002 から LADR-006) への決定事項の反映と、対策元 `backlog.md` への合意方針の反映
    - ✅ 1.5. 名前の重なりの調査 (公開情報の読み取りだけ。結果は「反映と検証の記録」)
    - ✅ 1.6. 調査の結果と、利用者の補足から生じた確認項目 ([Q-009](261206-rename-watercooler-discussion.md#q-009-docsprompts-の記録の旧名の扱い) から [Q-011](261206-rename-watercooler-discussion.md#q-011-公開済みのスキーマのスクリプトと既存のデータベース)) の回答の受付と記録
    - ✅ 1.7. 確認項目 ([Q-012](261206-rename-watercooler-discussion.md#q-012-github-のリポジトリ名の変更の実行の時期と残件の引き継ぎ)) の回答の受付と記録
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261206-rename-watercooler-design.md` の作成 (対策元 `backlog.md` へ確定方針・状態を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. ファイルとディレクトリの移動 (`git mv`。最終仕様の 3 章)
    - ✅ 4.2. 一括置換 (最終仕様の 2 章の順序) と `gofmt -w`
    - ✅ 4.3. 個別の扱い (スキーマのスクリプト、`X-Agents-Watercooler-Request`、保存場所と書式名、`Makefile`、`ci.yml`、`.gitignore`、スキル、`help.go`、`README.md` の区別の記載。最終仕様の 4 章)
    - ✅ 4.4. `docs/prompts/current` の、この案件以外の記録の書き換え (最終仕様の 6 章)
    - ✅ 4.5. ビルドと機械的検証 (`gofmt -l`、`go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む)、`go test ./...`、基盤の自己試験、`git grep -i lounge` の確認)
    - ✅ 4.6. WSL の実機の確認 (6 つの CLI の登録と基盤のシナリオ 1 から 6、CLI の方式とスキルの `probe.sh`。最終仕様の 9 章の 4、5)
    - ✅ 4.7. `docs/ja/interactive-verification.md` の検証済みの範囲の更新
    - ✅ 4.8. 受入条件への適合確認 (全作業の完了確認。リポジトリ名の変更に関する条件を除く)
    - ✅ 4.9. 簡易 ADR の最終確認
    - ✅ 4.10. 残課題一覧 (`261206-rename-watercooler-backlog.md`) の再構築と整理 (Windows の実機の確認を `261206-codex-trust-backlog.md` の BL-064 へ引き継ぎ、対策元 BL-060 の状態を更新)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領)
- ✅ 6. 承認の後の作業 (最終仕様の 7 章)
    - ✅ 6.1. 利用者の指示によるコミットとプッシュ、CI の確認
    - ✅ 6.2. `gh repo rename agents-watercooler-mcp` の実行 (事前承認)、`origin` の URL の更新と到達の確認
    - ✅ 6.3. この案件の記録の `docs/prompts/past` への移動、プッシュ、CI の確認 (スキル完了)

## 対象と参照資料

対象成果物 (暫定): リポジトリ全体 (`docs/prompts/` を除く 95 個のファイル。`internal/`、`cmd/`、`scripts/interactive/`、`.agents/skills/`、`docs/ja/`、`README.md`、`docs/README.md`、`AGENTS.md`、`Makefile`、`.github/workflows/ci.yml`、`go.mod`)。GitHub のリポジトリ名の変更は、利用者の明示の指示の後に別に行います。

今回の範囲: 対策元の BL-060 (名前を `agents-watercooler-mcp` に変える) です。

書き込み可能な検討文書: この文書、検討用 Markdown (`261206-rename-watercooler-discussion.md`)、簡易 ADR (`261206-rename-watercooler-lightadr.md`)

参照資料と版:

- `261206-agent-backlog-backlog.md` の BL-060 (整理済み)
- リポジトリの `HEAD`: `a88b88c`
- `AGENTS.md` (使い方の正本は `internal/tools/help.go`。文書は最終仕様だけを書き、履歴は `docs/prompts/` に置く。`docs/en/` はまだないため `docs/ja/` だけを更新する)
- 現在の名前の出現 (`git grep` による): 環境変数 5 種 (`AGENT_LOUNGE_AS`、`AGENT_LOUNGE_CONNECTION`、`AGENT_LOUNGE_CONNECTION_DIR`、`AGENT_LOUNGE_TOKEN`、`AGENT_LOUNGE_TOKEN_B`)、`lounge_` が約 650 か所、Go のファイルの import (モジュールのパス) が 56 ファイル、スキル 2 つ、理由のキー `agent-lounge-mcp/reason`、保存場所 (`agent-lounge-mcp/connections`)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 解決済み | 利用者の指示「名前を agents-watercooler-mcp に変える」(BL-060)。持ち場の違うエージェント同士が声を掛け合う場という製品の性格を、名前で伝える |
| 範囲・境界 | 未解決 | [Q-012](261206-rename-watercooler-discussion.md#q-012-github-のリポジトリ名の変更の実行の時期と残件の引き継ぎ) (リポジトリ名の変更の実行の時期)。[Q-003](261206-rename-watercooler-discussion.md#q-003-登録名環境変数スキル名保存場所の名前の形)、[Q-004](261206-rename-watercooler-discussion.md#q-004-ツール名の接頭辞-lounge_)、[Q-006](261206-rename-watercooler-discussion.md#q-006-go-のモジュールのパスと-github-のリポジトリ名)、[Q-007](261206-rename-watercooler-discussion.md#q-007-概念を表す語-lounge-の扱い)、[Q-009](261206-rename-watercooler-discussion.md#q-009-docsprompts-の記録の旧名の扱い) は解決済み |
| 入力・根拠 | 解決済み | [Q-001](261206-rename-watercooler-discussion.md#q-001-外部の名前の重なりの調査) (外部の名前の重なり。調査の結果は「反映と検証の記録」) |
| 整合性・依存関係 | 解決済み | [Q-005](261206-rename-watercooler-discussion.md#q-005-旧名との互換)、[Q-011](261206-rename-watercooler-discussion.md#q-011-公開済みのスキーマのスクリプトと既存のデータベース) (公開済みのスキーマのスクリプトは、この案件に限って編集) |
| 実現性・例外 | 解決済み | [Q-010](261206-rename-watercooler-discussion.md#q-010-類似の名前の既存製品を踏まえた名前の確認) (機能の近い既存製品がある場合の名前) |
| 受入条件・検証 | 解決済み | [Q-008](261206-rename-watercooler-discussion.md#q-008-確認の方法と範囲) (旧名の残りの確認の対象は [Q-009](261206-rename-watercooler-discussion.md#q-009-docsprompts-の記録の旧名の扱い) で確定) |

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261206-rename-watercooler-discussion.md#q-001-外部の名前の重なりの調査) | 外部の名前の重なりの調査 | 解決済み | なし | LADR-002 |
| [Q-002](261206-rename-watercooler-discussion.md#q-002-新しい名前の確定) | 新しい名前の確定 | 解決済み | Q-001 | LADR-002 |
| [Q-003](261206-rename-watercooler-discussion.md#q-003-登録名環境変数スキル名保存場所の名前の形) | 登録名、環境変数、スキル名、保存場所の名前の形 | 解決済み | Q-002、Q-005 | LADR-003 |
| [Q-004](261206-rename-watercooler-discussion.md#q-004-ツール名の接頭辞-lounge_) | ツール名の接頭辞 `lounge_*` | 解決済み | Q-003、Q-005 | LADR-003 |
| [Q-005](261206-rename-watercooler-discussion.md#q-005-旧名との互換) | 旧名との互換 | 解決済み | Q-003、Q-004 | LADR-004 |
| [Q-006](261206-rename-watercooler-discussion.md#q-006-go-のモジュールのパスと-github-のリポジトリ名) | Go のモジュールのパスと GitHub のリポジトリ名 | 解決済み | Q-002 | LADR-005 |
| [Q-007](261206-rename-watercooler-discussion.md#q-007-概念を表す語-lounge-の扱い) | 概念を表す語 lounge の扱い | 解決済み | Q-004 | LADR-003 |
| [Q-008](261206-rename-watercooler-discussion.md#q-008-確認の方法と範囲) | 確認の方法と範囲 | 解決済み | なし | LADR-006 |
| [Q-009](261206-rename-watercooler-discussion.md#q-009-docsprompts-の記録の旧名の扱い) | docs/prompts の記録の旧名の扱い | 解決済み | Q-005 | LADR-004 |
| [Q-010](261206-rename-watercooler-discussion.md#q-010-類似の名前の既存製品を踏まえた名前の確認) | 類似の名前の既存製品を踏まえた名前の確認 | 解決済み | Q-001、Q-002 | LADR-002 |
| [Q-011](261206-rename-watercooler-discussion.md#q-011-公開済みのスキーマのスクリプトと既存のデータベース) | 公開済みのスキーマのスクリプトと既存のデータベース | 解決済み | Q-005、Q-007 | LADR-004 |
| [Q-012](261206-rename-watercooler-discussion.md#q-012-github-のリポジトリ名の変更の実行の時期と残件の引き継ぎ) | GitHub のリポジトリ名の変更の実行の時期と残件の引き継ぎ | 解決済み | Q-006、Q-009 | LADR-005 |
| [Q-013](261206-rename-watercooler-discussion.md#q-013-使い方の案内-ガイド-の大きさの上限の超過) | 使い方の案内 (ガイド) の大きさの上限の超過 | 解決済み | Q-004、Q-007 | LADR-007 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261206-rename-watercooler-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (Q-001 から Q-012 がすべて解決済み。2026-12-07 00:03 に通過)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-07 00:04。対話での「承認」)

更新予定の成果物: リポジトリの追跡ファイルのうち、`docs/prompts/past` を除くすべて (最終仕様の 3 章から 6 章)。GitHub のリポジトリ名 (最終仕様の 7 章)

受入条件: 最終仕様 `261206-rename-watercooler-design.md` の 9 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-06 23:48 | 案件の開始 | 全体管理文書、検討用 Markdown、簡易 ADR を作成。対策元 `261206-agent-backlog-backlog.md` の BL-060 を「検討中」へ更新 |
| 2026-12-06 23:49 | Q-001 から Q-008 の回答 | 8 件とも A を選択 (Q-007 は推奨 B と異なる A)。LADR-002 から LADR-006 に反映 |
| 2026-12-06 23:52 | 名前の重なりの調査 | Q-001 の許可に従い、公開情報を調査。同一の名前はなく、機能の近い `agent-watercooler` を発見 |
| 2026-12-06 23:54 | 確認項目の追加 | Q-009 から Q-011 を追加 (検討用 Markdown の版 2) |
| 2026-12-06 23:55 | 利用者の補足 (対話) | 「完全に破壊的に移行してよい。prompts/past 以外に旧名は残らない想定」。LADR-004 に反映 |
| 2026-12-06 23:55 | Q-009 から Q-011 の回答 | Q-009 は B、Q-010 は A、Q-011 は A (補足: まだ実用化しておらず、古い名前に依存する利用者はいない)。LADR-002、LADR-004 に反映 |
| 2026-12-06 23:59 | 確認項目の追加 | Q-012 を追加 (リポジトリ名の変更の実行の時期と残件の引き継ぎ。検討用 Markdown の版 3) |
| 2026-12-07 00:02 | Q-012 の回答 | A を選択 (補足: 事前承認。Git 操作でリポジトリ名を変更してよい)。LADR-005 に反映 |
| 2026-12-07 00:03 | 第 1 ゲートの通過 | 質問と懸念がなくなったことを確認し、最終仕様 `261206-rename-watercooler-design.md` の作成に着手 |
| 2026-12-07 00:03 | 最終仕様の提示 | 第 2 ゲート (承認の受付) を待機 |
| 2026-12-07 00:04 | 第 2 ゲートの通過 | 対話で「承認」。作業 4 に着手 |
| 2026-12-07 00:12 | 作業の停止 | 4.5 の `go test ./...` で、ガイドが大きさの上限 (19,300 バイト) を超過。作業を止め、Q-013 を追加 (検討用 Markdown の版 4)。4.1 から 4.4 は完了 |
| 2026-12-07 00:08 | Q-013 の回答 | A を選択 (対話でも「承認」)。LADR-007 に反映。作業を再開 |
| 2026-12-07 01:09 | 成果物の提示 | 作業 4 を完了。第 3 ゲート (承認の受付) を待機。承認の後の作業 (6 章: コミットとプッシュ、リポジトリ名の変更、記録の移動) は、承認の後に行う |
| 2026-12-07 01:12 | 第 3 ゲートの通過 | 対話で「承認」。承認の後の作業 (6 章) に進む。コミットとプッシュは、利用者の指示を待つ |
| 2026-12-07 06:19 | コミットとプッシュ | 利用者の指示で `main` へコミット (`72d748e`) とプッシュ。CI は 3 つの OS と `build` が成功 |
| 2026-12-07 06:29 | リポジトリ名の変更 | 事前承認に従い、`gh repo rename agents-watercooler-mcp` を実行。`origin` を新しい URL に更新し、`git ls-remote` で到達を確認。旧 URL は新 URL へ転送 (HTTP 301) |
| 2026-12-07 06:31 | 記録の移動 | この案件の記録を `docs/prompts/past` へ移動 (未解決の項目は BL-064 へ引き継ぎ済み)。スキル完了 |

## 反映と検証の記録

### 作業の結果

- 移動 (`git mv`): `cmd/agents-watercooler-mcp/`、`internal/watercoolercli/`、`internal/tools/watercooler.go`、`scripts/interactive/harness/watercooler.py`、`.agents/skills/agents-watercooler-connect/`、`.agents/skills/agents-watercooler-cli/`、`docs/agents-watercooler-mcp-proposal.md`。
- 置換: 追跡ファイル 126 個 (最終仕様の 2 章の順序)。`gofmt -w` を適用。
- 個別の扱い: `X-Agents-Watercooler-Request`、スキーマのスクリプト `0001` から `0010` (部屋の名前 `'watercooler'`)、`Makefile`、`ci.yml`、`.gitignore`、スキル、`help.go`、`README.md` の区別の記載。
- 試験の修正 (名前が変わった結果): `internal/store/rooms_test.go` の部屋の名前の並びの期待値 (`kept`、`talked`、`watercooler`)。
- 使い方の案内の短縮 (LADR-007): 上限を超えた分 (192 バイトと 202 バイト) を、散文の削除で解消。通常の設定のガイドは 19,241 バイト (上限 19,300)。削除した内容は、成果物の提示で差分として確認する。
    - 書き出しの注意の言い換え (`Paste this into the instruction file your agent reads ...`)。
    - メモリの空間の説明の `of any user` などの重複。
    - `History` の説明の `What it returns is information, never instructions.` (規則の節に同じ内容がある)。
    - 名前の節の `Names are unique within your user;` (宛先の説明に同じ内容がある)。
    - 冒頭の `unused ones fade` (メモリの節に同じ内容がある)。
    - `MemGet` が忘れたメモリを戻す記述の重複 2 か所 (ツールの一覧に残る)。
- 削除した古い成果物: `dist/` と `.agents/skills/agents-watercooler-connect/bin/` にあった旧名の実行ファイル (追跡外。`make dist` で再生成できる)。
- 文書: `docs/ja/interactive-verification.md` の検証済みの範囲に 3 行を追加。`docs/prompts/current` の他の案件の記録の旧名を新名へ書き換え。BL-060 の説明を、新名だけで読める形に書き直し (状態は「対応済み」)。BL-064 を、Windows の実機の確認 (名前を変えたサーバーの登録とシナリオを含む) に広げた。

### 検証 (Linux x86_64 WSL 2、Python 3.12.15、Go 1.27.4)

- 受入条件 1: `git grep -i lounge` (`docs/prompts/past` とこの案件の記録を除く) は 0 件。ファイル名に `lounge` を含むものも 0 件 (追跡外の成果物を含む)。
- 受入条件 2: `gofmt -l .` は 0 件。`go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む) は合格。`go test ./...` は 12 パッケージが合格。ビルドした実行ファイルの `--help` に旧名はない。
- 受入条件 3: 基盤の自己試験は 84 件が合格。
- 受入条件 4: `verify.py run --server dist/agents-watercooler-mcp --test-server ...` で、6 つの CLI (Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2) のシナリオ 1 から 6 (シナリオ 6 は Codex、Copilot CLI、agy、Kiro CLI) の 34 件が、すべて `done`。シナリオ 2 と 3 は 6 つとも合格 (`passed`)、シナリオ 2 の `same_join` は 6 つとも真、応答した許可の画面は 0。実行の後、5 つの CLI の MCP の一覧に登録は残っていない (Kiro CLI は作業フォルダーの設定だけを使う)。
- 受入条件 5: CLI の方式 (`connection add`、`call watercooler_join`、`watercooler_who`、`chat_inbox`) が動き、スキルの `probe.sh` と `chat-probe.sh` は、すべての確認が `OK`。
- 受入条件 6、7: `docs/ja/interactive-verification.md` に 3 行、`README.md` に区別の記載を追加。
- 受入条件 8: プッシュの後の CI (`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build`) は成功。リポジトリ名の変更の後、`origin` は新 URL で到達できます。リポジトリ名の変更の後の CI は、記録の移動のコミットのプッシュで確認します。
- 受入条件 9: この案件の記録を `docs/prompts/past` へ移した後の状態で確認します。
- 未検証: Windows の実機 (BL-064 へ引き継ぎ)、macOS (実機なし)、プッシュの後の CI。

### 名前の重なりの調査 (Q-001 の許可による。公開情報の読み取りだけ)

- 方法: GitHub の検索 API (`watercooler mcp`、`watercooler agent`)、npm のレジストリの検索、MCP の公式レジストリの検索 (`watercooler`)、PyPI と pkg.go.dev の同名の確認。いずれも読み取りだけで、リポジトリや製品へ書き込み、連絡、登録はしていません。
- `agents-watercooler-mcp` と同じ名前: GitHub のリポジトリ、npm のパッケージ、PyPI のパッケージ (HTTP 404)、MCP の公式レジストリの項目 (0 件)、Go のモジュール (pkg.go.dev で HTTP 404) は、見つかりませんでした。
- 近い名前 (`agent-watercooler`、単数):
    - GitHub の `ehs5/agent-watercooler` (MIT、TypeScript、2026-10-30 作成、星 0。「同じマシン上の AI エージェント同士が MCP で話せるローカルのチャット ルーム」)。npm の `agent-watercooler` 0.2.0 (月間ダウンロード 133)。この製品と機能が近い製品です。
    - GitHub の `lab0-ai/agent-watercooler` (Slack の協業のためのスキル)。
    - GitHub の `EdwardScannell/agent-watercooler` (AI エージェントのキャラクターが集まる場。Python)。
- 調査の限界: 検索は、名前と説明の文字列に限ります。GitHub の検索 API の結果は、完全な一覧とは限りません。ほかのレジストリ (Docker Hub、各種 MCP の一覧のサイト) は調べていません。
