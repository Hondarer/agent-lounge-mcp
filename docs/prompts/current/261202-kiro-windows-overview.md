<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-03 04:00:00 JST
最終更新エージェント: kiro / セッション ID: sess_6100962a-4b02-4035-a96d-45a4f0fda085
稼働 OS: Windows
上流文書: `../past/261202-kiro-backlog-backlog.md` (対策元の残課題一覧)
下流文書: `261202-kiro-windows-discussion.md` (検討用 Markdown)、`261202-kiro-windows-lightadr.md` (簡易 ADR)、`261202-kiro-windows-design.md` (最終仕様)、`261202-kiro-windows-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいるかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261202 Windows で進める残課題 全体管理

ファイル名: `261202-kiro-windows-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答は検討用 Markdown (`261202-kiro-windows-discussion.md`) に、決定事項は簡易 ADR (`261202-kiro-windows-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: kiro-windows

検討用 Markdown の版: 2

状態: 完了 (成果物は承認済み。残課題は `261202-kiro-windows-backlog.md`)

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (残課題一覧の読み取り、導入済み CLI の版・ログイン・Go・Python・pywinpty の読み取り確認、対策元 `../past/261202-kiro-backlog-backlog.md` の状態更新)
    - ✅ 1.2. 課題の論点の抽出と明確化のための確認項目 ([Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択) から [Q-007](261202-kiro-windows-discussion.md#q-007-bl-053-の対応方針)) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (Q-001 から Q-007)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261202-kiro-windows-lightadr.md`) への決定事項の反映 (LADR-001 から LADR-006)、WBS の見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261202-kiro-windows-design.md` の作成 (対策元 `../past/261202-kiro-backlog-backlog.md` に最終仕様のパスと対策方針を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様 (design.md) の承認の受付 (第 2 ゲート: 作業着手の合意)
- ✅ 4. 承認された最終仕様に従った作業の実施 (対象は最終仕様の 5 章から 11 章)
    - ✅ 4.1. Windows 向けのサーバーのビルドと基盤の実行条件の確認
    - ✅ 4.2. 選択された課題ごとの実機確認と確認記録 `261202-kiro-windows-validation.md` の作成 (課題ごとに小項目へ展開)
    - ✅ 4.3. 正本ドキュメント (`docs/ja/interactive-verification.md`、必要なら `docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md`、`SKILL.md`) の検証済みの範囲と制限事項の反映
    - ✅ 4.4. `go vet ./...`、`go test ./...`、基盤の自己試験の実施
    - ✅ 4.5. 受入条件への適合確認
    - ✅ 4.6. 簡易 ADR の最終確認
    - ✅ 4.7. 残課題一覧 (`261202-kiro-windows-backlog.md`) の再構築と整理、対策元 `../past/261202-kiro-backlog-backlog.md` の最終状態の確定
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: 確認記録 `261202-kiro-windows-validation.md`、`docs/ja/` の検証済みの範囲 (`interactive-verification.md`、`cli-without-mcp.md`、必要なら `user-guide.md`、`SKILL.md`)、`scripts/interactive/harness/agents.py` と `scripts/interactive/tests/`

今回の対象範囲: `../past/261202-kiro-backlog-backlog.md` の残課題のうち、Windows 11 のネイティブ環境のこの機械で、外部への送信なしに進められるもの (Q-001 で A から F を選択。G は対象外)

書き込み可能な検討文書: この文書、検討用 Markdown (`261202-kiro-windows-discussion.md`)、簡易 ADR (`261202-kiro-windows-lightadr.md`)、残課題一覧 (`261202-kiro-windows-backlog.md`)、対策元 `../past/261202-kiro-backlog-backlog.md`

参照資料と版:

- `../past/261202-kiro-backlog-backlog.md` (最終更新 2026-12-02 08:00:26 JST)
- `../past/261202-kiro-backlog-validation.md`、`../past/261202-kiro-backlog-design.md` (前回の手順と結果)
- `../past/261129-wsl-backlog-design.md` (K-01〜K-12 の定義)
- リポジトリの `AGENTS.md` (ドキュメント方針: `docs/ja/` が正本。`docs/en/` は未作成。macOS は `-`)
- 環境: Windows 11、PowerShell 5.1.26100。Go 1.27.4、Python 3.14.3、pywinpty 3.1.2 (`pyte` は import 不可)。Kiro CLI 3.7.1 (Builder ID でログイン済み)、Claude Code 2.1.333、Codex 0.172.0、Copilot CLI 1.0.115、Grok 1.0.92、agy 1.5.18。`pwsh` は Microsoft Store 版

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択) |
| 範囲・境界 | 確認済み | [Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択)、[Q-003](261202-kiro-windows-discussion.md#q-003-kiro-cli-の評価範囲)、[Q-004](261202-kiro-windows-discussion.md#q-004-許可画面と時間切れの対象-cli)、[Q-007](261202-kiro-windows-discussion.md#q-007-bl-053-の対応方針) |
| 入力・根拠 | 確認済み | [Q-005](261202-kiro-windows-discussion.md#q-005-agy-の確認に使う版)、[Q-006](261202-kiro-windows-discussion.md#q-006-agy-の試行回数) |
| 整合性・依存関係 | 確認済み | `AGENTS.md` のドキュメント方針との整合は最終仕様で確認。`pyte` は基盤が使わない (自前の `screen.py`) ため影響なし |
| 実現性・例外 | 確認済み | [Q-002](261202-kiro-windows-discussion.md#q-002-windows-実機操作の承認)。Grok の利用上限は LADR-004 (`../past/261125-windows-verification-lightadr.md`) に従い未検証として記録 |
| 受入条件・検証 | 確認済み | 最終仕様の 13 章 |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択) | 対象課題の選択 | 解決済み | Q-002 から Q-007 | LADR-001 |
| [Q-002](261202-kiro-windows-discussion.md#q-002-windows-実機操作の承認) | Windows 実機操作の承認 | 解決済み | Q-001 | LADR-002 |
| [Q-003](261202-kiro-windows-discussion.md#q-003-kiro-cli-の評価範囲) | Kiro CLI の評価範囲 | 解決済み | Q-001 | LADR-003 |
| [Q-004](261202-kiro-windows-discussion.md#q-004-許可画面と時間切れの対象-cli) | 許可画面と時間切れの対象 CLI | 解決済み | Q-001、Q-003 | LADR-004 |
| [Q-005](261202-kiro-windows-discussion.md#q-005-agy-の確認に使う版) | agy の確認に使う版 | 解決済み | Q-001、Q-006 | LADR-005 |
| [Q-006](261202-kiro-windows-discussion.md#q-006-agy-の試行回数) | agy の試行回数 | 解決済み | Q-005 | LADR-005 |
| [Q-007](261202-kiro-windows-discussion.md#q-007-bl-053-の対応方針) | BL-053 の対応方針 | 解決済み | Q-001、Q-004 | LADR-006 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261202-kiro-windows-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001 から Q-007 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-03、利用者が対話セッションで承認)

更新予定の成果物: 最終仕様の 12 章と同じ

受入条件: 最終仕様 `261202-kiro-windows-design.md` の 13 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-02 08:20 | 案件の開始 | 全体管理文書と検討用 Markdown を作成。対策元 `../past/261202-kiro-backlog-backlog.md` の候補課題の状態を更新 |
| 2026-12-02 08:30 | 回答の受領 | Q-001 から Q-007 の回答を記録 (版 2) |
| 2026-12-02 08:50 | 第 1 ゲート通過、最終仕様の作成 | LADR-001 から LADR-006、`261202-kiro-windows-design.md` |
| 2026-12-03 01:10 | 第 2 ゲート通過 | 利用者が最終仕様を承認し、残課題をできる限り消化するよう指示 |
| 2026-12-03 03:45 | 作業の完了、成果物の提示 | `261202-kiro-windows-validation.md`、`261202-kiro-windows-backlog.md`。案件 `kiro-backlog` の記録を `../past/` へ移動 |
| 2026-12-03 04:00 | 第 3 ゲート通過 | 利用者が成果物を承認。agy の既存の登録 `agent-lounge` は、作業の中止の残骸との利用者の判断により、利用者の指示で削除 |

## 反映と検証の記録

- 対応箇所: `scripts/interactive/harness/agents.py` (`server_args`、`without_server`、`Agent(registered=...)`、Claude Code と Grok の Windows の許可画面)、`scripts/interactive/tests/test_harness.py`、`scripts/interactive/tests/test_kiro.py` (シンボリック リンクを作れない Windows での省略)、`docs/ja/interactive-verification.md`、`docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md`、`.agents/skills/agent-lounge-connect/SKILL.md`、`.agents/skills/agent-lounge-cli/SKILL.md`。
- 検証結果: 確認記録 `261202-kiro-windows-validation.md`。`go vet`、`go test`、基盤の自己試験 (73 件のうち 71 件通過、2 件省略) が通過。
- 利用者への報告事項: agy の確認で、既存の登録 (`127.0.0.1:7811`) を変更せずに使ったこと (確認記録の 7 章。利用者の判断で、作業の中止の残骸として削除済み)。Kiro CLI のシナリオ 6 が 1 回止まったこと (BL-054)。
- 未完了事項: 残課題一覧 `261202-kiro-windows-backlog.md` の 11 件。
