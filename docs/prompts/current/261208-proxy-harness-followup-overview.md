<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-09 05:38:58 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `../past/261208-remaining-backlog-backlog.md` (対策元の残課題一覧。10 件を検討の対象とします)。
下流文書: `261208-proxy-harness-followup-discussion.md` (検討用 Markdown)、`261208-proxy-harness-followup-lightadr.md` (簡易 ADR)、`261208-proxy-harness-followup-design.md` (最終仕様)、`261208-proxy-harness-followup-backlog.md` (残課題一覧)、`261208-proxy-harness-followup-validation.md` (確認記録)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261208 プロキシと基盤の続き 全体管理

ファイル名: `261208-proxy-harness-followup-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261208-proxy-harness-followup-discussion.md`) に、決定事項は簡易 ADR (`261208-proxy-harness-followup-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `proxy-harness-followup`

検討用 Markdown の版: 6

状態: 作業中

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後にこの文書を更新します。決定事項は、Q を解決済みにした時点、またはユーザーが決定を明示した時点で簡易 ADR へ反映します。見送りの決定や範囲外の気付きは、生じた時点で `261208-proxy-harness-followup-backlog.md` に追記します。対策元 `../past/261208-remaining-backlog-backlog.md` の状態と経緯も、案件の開始時から随時更新します。作業 4 の項目は、[Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) から [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方) の回答に合わせて見直します。

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (Fable による立案と、このセッションによる根拠の確認。対策元 `../past/261208-remaining-backlog-backlog.md` の 10 件の状態を「検討中」へ更新し、継続案件の開始を記録)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 ([Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) から [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方)) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、WBS の見直し (ルートレスの podman で nginx の接続元を保てるかの事前調査 (セッション用の一時フォルダーでの試行) と、Windows の側の事実の調査 (watercooler-sub-Win) を含む。対策元 `../past/261208-remaining-backlog-backlog.md` へ合意方針や見送り決定を随時反映)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認 (Q-001 から Q-012 はすべて解決済み)
    - ✅ 2.2. 方針・前提条件の合意確定 (LADR-001 から LADR-006 が、解決済みの Q の回答と利用者の指示に一致することを確認)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261208-proxy-harness-followup-design.md` の作成 (項目ごとの章と受入条件。対策元 `../past/261208-remaining-backlog-backlog.md` へ確定方針・状態を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (`verify.py run` の既存のオプション、自己試験の構成、前の案件の手での確認の 16 項目と照合)
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート) (利用者の「承認」)
- 🔄 4. 承認された最終仕様に従った作業の実施 (最終仕様の 2 章の順序)
    - ✅ 4.1. 未検証の行 (最終仕様の 7 章)
        - ✅ 4.1.1. WSL の確認 (`cli-without-mcp.md` の終了コードの行、`user-guide.md` の即時終了の行) と、arm64 の行の書き換え (確認記録の 1 章)
        - ✅ 4.1.2. 文書の更新 (`docs/ja/`、`docs/en/`)、コミット、プッシュ、CI の確認 (コミット 30b35c7、CI 成功)
    - ✅ 4.2. BL-066 と BL-030 の一部 (最終仕様の 3 章)
        - ✅ 4.2.1. nginx (podman) とサーバーの準備、WSL からの P1 から P8 (新しい例で P1 から P8 は期待どおり。確認記録の 2.3)
        - ✅ 4.2.2. Windows のホストからの接続 (watercooler-sub-Win) (確認記録の 2.4)
        - ✅ 4.2.3. 片付け、文書の更新、コミット、プッシュ、CI の確認 (対策元の BL-066、BL-030 を更新) (コミット 4ad6454、CI 成功)
    - ✅ 4.3. BL-067 (最終仕様の 4 章。watercooler-sub-Win)
        - ✅ 4.3.1. watercooler-sub-Win への依頼と結果の受領 (確認記録の 3 章)
        - ✅ 4.3.1a. 4 つの一覧のコマンドの表示を列をそろえた形に変える (`cmd/agents-watercooler-mcp/`、自動テスト、リファレンス、基盤の `session list` の読み方。LADR-008) (コミット 56d6a30、CI 成功)
        - ✅ 4.3.2. 文書の更新、コミット、プッシュ、CI の確認 (対策元の BL-067 を更新) (コミット 4ad6454、CI 成功)
    - ✅ 4.4. 基盤の変更 (最終仕様の 5 章と 6 章。Grok の途中までの実装をこのセッションが引き継ぐ。Fable がレビュー)
        - ✅ 4.4.1. `ready_settle` と Codex の定義、偽の CLI の自己試験 (5.2、5.3) (Grok が途中まで実装し、このセッションが仕上げた。自己試験 96 件が Linux で成功)
        - ✅ 4.4.2. `model_args` と `verify.py run --model` (5.5) (Grok が途中まで実装し、このセッションが仕上げた。自己試験 96 件が Linux で成功)
        - ✅ 4.4.3. `--stack-after` と `stack.txt`、走査の上限 (6.1、6.2) (Grok が途中まで実装し、このセッションが仕上げた。自己試験 96 件が Linux で成功)
        - ✅ 4.4.4. Fable のレビューと指摘の修正、自己試験の全件 (Linux) (指摘 5 件を修正。自己試験 100 件が成功。コミット 76eaded。確認記録の 5.1)
        - ✅ 4.4.5. 信頼の指定を外した Codex の確認 (Linux) (準備済みの後の問いに応答し、指示が完了。確認記録の 5.2)
        - ✅ 4.4.6. Windows の確認 (自己試験、信頼の指定を外した Codex、6 つの CLI のシナリオ 1。watercooler-sub-Win) (自己試験の後片付けの順序を直し (コミット 71ba6cc)、再実行で 98 件が通過し 2 件は省略。Codex とシナリオ 1 は期待どおり。確認記録の 5.3)
        - ✅ 4.4.7. 文書の更新、コミット、プッシュ、CI の確認 (対策元の BL-068、BL-054 を更新) (コミット 6d68036、CI は 3 つの OS で成功)
    - ✅ 4.4b. 要求を送っていない接続と停止 (Q-016 A、LADR-009。修正と自動テスト、文書の更新、コミット、CI の確認) (コミット 750ad00、CI は 3 つの OS で成功)
    - ✅ 4.5. 物理的なキーボードでの Ctrl+C (利用者の操作。watercooler-sub-Win が記録) と、文書の更新、コミット (1 回目と 2 回目の Ctrl+C が期待どおり。確認記録の 7 章)
    - ✅ 4.6. 受入条件への適合確認 (全作業の完了確認) (最終仕様の 10 章の 9 項目に適合。「反映と検証の記録」に記載)
    - ✅ 4.7. 簡易 ADR の最終確認 (LADR-008 の決定を、実装した表の形に合わせて更新。ほかは案件終了時点の決定と一致)
    - ✅ 4.8. 残課題一覧 (`261208-proxy-harness-followup-backlog.md`) の再構築と整理 (対策元の未対処項目の転記と、対策元の最終状態の確定。対策元の案件の記録の `../past/` への移動) (BL-030、BL-035 の (1) と (9)、Kiro CLI native Linux、BL-054 を転記。対策元の 10 件は解消 6 件、次フェーズへ転記 4 件。対策元の案件の記録 6 件を `../past/` へ移動)
- 🔄 5. 成果物の承認の受付 (第 3 ゲート)
    - 🔄 5.1. 成果物・検証結果・残課題の提示 ← **CURRENT**
    - ⏸️ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: `docs/ja/` と `docs/en/` の `user-guide.md`、`reference.md`、`cli-without-mcp.md`、`interactive-verification.md`。`cmd/agents-watercooler-mcp/` (一覧の表示の `table.go` と各一覧のコマンド、`serve` の停止の処理と試験)。`scripts/interactive/` (`harness/agents.py`、`harness/report.py`、`harness/scenarios/`、`verify.py`、`tests/`)。

今回の対象範囲: BL-066、BL-030 の一部 (nginx 経由の待ち受けと中断)、BL-067、BL-068、BL-054 の一部 (LADR-002)、および未検証の行のうち `cli-without-mcp.md` の 309 行、`user-guide.md` の 650 行、651 行 (- に変更)、676 行 (LADR-005)。BL-035 の (3)、(13)、(17) は残課題から外します (LADR-004)。BL-051、BL-055、BL-040 は送らないと決めて残課題から外し (LADR-003)、BL-030 の物理的に別のマシン、BL-035 の (1) と (9)、Kiro CLI native Linux は残課題に残します (LADR-002)。

書き込み可能な検討文書: この文書、検討用 Markdown (`261208-proxy-harness-followup-discussion.md`)、簡易 ADR (`261208-proxy-harness-followup-lightadr.md`)、残課題一覧 (`261208-proxy-harness-followup-backlog.md`、対策元 `../past/261208-remaining-backlog-backlog.md`)

参照資料と版: リポジトリの `main` (コミット 9ba130a 以降)。`AGENTS.md`、`docs/ja/` の 4 文書、対策元の残課題一覧、前の案件の確認記録 `../past/261208-remaining-backlog-validation.md`、Fable の立案 (このセッションの会話。読むだけで作成)。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 利用者の指示「次の案件をFableに立案させて」「案件開始して」。扱う項目は [Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) |
| 範囲・境界 | 確認済み | LADR-002 (扱う項目と残す項目)、LADR-003 (報告)、LADR-004 (再発を待つ課題)、LADR-005 (未検証の行) |
| 入力・根拠 | 確認済み | 対策元の残課題一覧と、文書の行 (利用ガイドの 683、743、744 行など) をこのセッションで確かめた |
| 整合性・依存関係 | 確認済み | LADR-006 (進め方。Codex と agy は確かめる対象としてだけ動かす)。`AGENTS.md` の状態の書き方 (LADR-005 の 651 行) と制限事項 (LADR-004 の (3)) と整合する |
| 実現性・例外 | 確認済み | ルートレスの podman 4.9.4 (CNI) の nginx を `--network host` で動かすと、接続元 (127.0.0.1、WSL の eth0 のアドレス、`::1`) が `X-Forwarded-For` に載ることを、セッション用の一時フォルダーで確かめた (2026-12-08。コンテナーは削除済み)。Windows から WSL のアドレスへの接続元は NAT のアドレスになる見込みで、作業で確かめて条件を記録する。agy の `--model` とモデル `claude-sonnet-5-5-medium` の存在を確かめた。Codex と agy の利用枠が足りない場合は回復を待つ |
| 受入条件・検証 | 確認済み | 項目ごとの受入条件を最終仕様で定める (検証の方法と環境は LADR-002、LADR-005、LADR-006 で確定) |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) | この案件で扱う項目 | 解決済み | なし | LADR-002 |
| [Q-002](261208-proxy-harness-followup-discussion.md#q-002-物理的に別のマシンからの接続の扱い) | 物理的に別のマシンからの接続の扱い | 解決済み | Q-001 | LADR-002 |
| [Q-003](261208-proxy-harness-followup-discussion.md#q-003-codex-の開発元への報告-bl-051) | Codex の開発元への報告 (BL-051) | 解決済み | Q-001 | LADR-003 |
| [Q-004](261208-proxy-harness-followup-discussion.md#q-004-copilot-cli-の開発元への報告-bl-055) | Copilot CLI の開発元への報告 (BL-055) | 解決済み | Q-001 | LADR-003 |
| [Q-005](261208-proxy-harness-followup-discussion.md#q-005-agy-の開発元への報告-bl-040) | agy の開発元への報告 (BL-040) | 解決済み | Q-001 | LADR-003 |
| [Q-006](261208-proxy-harness-followup-discussion.md#q-006-wsl-ではない-linux-での確認の扱い) | WSL ではない Linux での確認の扱い | 解決済み | Q-001 | LADR-002 |
| [Q-007](261208-proxy-harness-followup-discussion.md#q-007-再発を待つ基盤の課題の扱い) | 再発を待つ基盤の課題の扱い (BL-035 の (3)、(13)、(17)) | 解決済み | Q-001、Q-010 | LADR-004 |
| [Q-008](261208-proxy-harness-followup-discussion.md#q-008-残課題にない未検証の行の扱い) | 残課題にない未検証の行の扱い | 解決済み | Q-001、Q-011 | LADR-005 |
| [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方) | 作業の進め方 | 解決済み | Q-012 | LADR-006 |
| [Q-010](261208-proxy-harness-followup-discussion.md#q-010-端末の再現の相違の文書の記載) | 端末の再現の相違の文書の記載 (BL-035 の (3)) | 解決済み | Q-007 | LADR-004 |
| [Q-011](261208-proxy-harness-followup-discussion.md#q-011-linux-arm64-の行の書き方) | Linux arm64 の行の書き方 | 解決済み | Q-008 | LADR-005 |
| [Q-012](261208-proxy-harness-followup-discussion.md#q-012-codex-と-agy-を確かめる対象として動かすか) | Codex と agy を確かめる対象として動かすか | 解決済み | Q-001、Q-009 | LADR-006 |
| [Q-013](261208-proxy-harness-followup-discussion.md#q-013-プロキシと同じマシンからの接続元の偽装) | プロキシと同じマシンからの接続元の偽装 (BL-066) | 解決済み | なし | LADR-007 |
| [Q-014](261208-proxy-harness-followup-discussion.md#q-014-user-list-の列のそろい) | user list の列のそろい (BL-067) | 解決済み | Q-015 | LADR-008 |
| [Q-015](261208-proxy-harness-followup-discussion.md#q-015-列をそろえる一覧のコマンドの範囲) | 列をそろえる一覧のコマンドの範囲 | 解決済み | Q-014 | LADR-008 |
| [Q-016](261208-proxy-harness-followup-discussion.md#q-016-停止がまれに-5-秒かかる件-ci-の試験の不安定) | 停止がまれに 5 秒かかる件 (CI の試験の不安定) | 解決済み | なし | LADR-009 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261208-proxy-harness-followup-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-08 20:07 時点の `261208-proxy-harness-followup-design.md` (利用者の「承認」)

更新予定の成果物: 最終仕様の 1 章の表と 9 章 (`docs/ja/` と `docs/en/` の `user-guide.md`、`cli-without-mcp.md`、`interactive-verification.md`、`scripts/interactive/harness/agents.py`、`scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`、`scripts/interactive/tests/`)。作業中の Q で加わったもの: `docs/ja/` と `docs/en/` の `reference.md` (LADR-007、LADR-008、LADR-009)、`cmd/agents-watercooler-mcp/` (LADR-008、LADR-009)

受入条件: 最終仕様の 10 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-08 19:29 | 立案 | 利用者の指示「次の案件をFableに立案させて」で、Fable が対策元の 10 件から計画案を作成 (読むだけ)。このセッションが根拠の行を確かめ、未検証の行の 1 件 (`cli-without-mcp.md` の 311 行) の誤りを除いた |
| 2026-12-08 19:44 | 案件の開始 | 利用者の指示「案件開始して」。全体管理文書と検討用 Markdown (Q-001 から Q-009) を作成し、対策元の 10 件を「検討中」に更新。簡易 ADR の LADR-001 |
| 2026-12-08 19:51 | 第 1 ターンの回答 | 利用者が Q-001 から Q-009 に回答 (検討用 Markdown の保存時刻)。Q-001 から Q-006 を解決済みにし、簡易 ADR の LADR-002、LADR-003 に反映。Q-007、Q-008、Q-009 は補足との食い違いがあり未解決とし、Q-010 から Q-012 を追加 (版 2)。WBS に 4.4a を追加 |
| 2026-12-08 19:56 | 第 2 ターンの回答 | 利用者が Q-010 から Q-012 に回答。Q-007 から Q-012 を解決済みにし、簡易 ADR の LADR-004 から LADR-006 に反映 (版 3) |
| 2026-12-08 19:57 | 実現性の事前調査 | ルートレスの podman の nginx (`--network host`) で接続元が保たれることを、セッション用の一時フォルダーで確認 |
| 2026-12-08 19:58 | 第 1 ゲートの通過 | 未解決の Q と観点がないことを確認し、最終仕様の作成に着手 |
| 2026-12-08 20:00 | 最終仕様の作成 | `261208-proxy-harness-followup-design.md` を作成し、作業 WBS の 4 を最終仕様の章に合わせて見直し。第 2 ゲートの承認を依頼 |
| 2026-12-08 20:07 | 第 2 ゲートの承認 | 利用者が最終仕様を承認 (「承認」)。作業に着手 |
| 2026-12-08 20:09 | 作業の並行 | 基盤の変更 (4.4.1 から 4.4.3) を Grok に、BL-067 (4.3.1) を watercooler-sub-Win に依頼。Grok 1.0.104 では `-p` と `--prompt-file` を併用できないため、`--prompt-file` だけで起動 |
| 2026-12-08 20:12 | 作業の停止 | 4.1 のコミット 30b35c7 をプッシュ。BL-067 の結果を受領 (16 項目は WSL と一致、確認 C の列のずれ)。P4 で期待と違う結果。最終仕様の 1 章に従い作業を止め、Q-013、Q-014 を追加 (版 4) |
| 2026-12-08 20:21 | Q-013、Q-014 の回答 | Q-013 は A (LADR-007)、Q-014 は B (LADR-008)。Q-014 の範囲を確かめる Q-015 を追加 (版 5)。BL-066 の確認を再開 |
| 2026-12-08 20:23 | Q-015 の回答 | B (4 つの一覧のコマンドすべて)。LADR-008 に反映 |
| 2026-12-08 20:24 | Grok の取りやめ | 利用者の指示 (利用の上限が近い) で Grok を止め、LADR-006 を変更。途中までの基盤の変更 (6 ファイル) をこのセッションが引き継ぐ |
| 2026-12-08 21:59 | BL-066 の確認と一覧の表示の変更 | 上書きの形の nginx で P1 から P8 と Windows のホストからの接続が期待どおり。一覧の 4 つのコマンドを列をそろえた表示に変更 (コミット 56d6a30) |
| 2026-12-08 22:07 | 基盤の変更の引き継ぎ | Grok の途中の実装を確かめ、シナリオのフォルダーの計算を `Result.folder` にまとめ、空の `stack.txt` を残さないように修正。自己試験 96 件が成功。Fable にレビューを依頼 |
| 2026-12-08 22:15 | 基盤のレビューと Linux の確認 | Fable の指摘 5 件を修正し、自己試験 100 件が成功 (コミット 76eaded)。信頼の指定を外した Codex が Linux で完了。Windows の確認を watercooler-sub-Win に依頼 |
| 2026-12-08 22:25 | CI の失敗の調査 | `76eaded` の CI で Go の試験がまれに失敗 (再実行で成功)。原因を特定し、扱いを確かめる Q-016 を追加 (版 6) |
| 2026-12-09 04:09 | Q-016 の回答 | A (LADR-009)。`serve` で要求を送っていない接続を参加の待ちの後に閉じる修正と自動テストを追加。修正なしでは新しい試験が 5.01 秒で失敗、修正ありで 2 つの停止の試験の 200 回の繰り返しが成功 |
| 2026-12-09 05:19 | Windows の確認 | watercooler-sub-Win の報告で、信頼の指定を外した Codex と 6 つの CLI のシナリオ 1 が期待どおり。自己試験の 2 件の後片付けのエラーを直し (71ba6cc)、再実行で通過。検証の手順の文書を更新し、対策元の BL-068 を解消、BL-054 に経過を追記 |
| 2026-12-09 05:36 | 物理的なキーボードでの Ctrl+C | 利用者が Windows Terminal の Windows PowerShell 5.1 で確かめ、1 回目 (参加なし) と 2 回目 (参加あり) が期待どおり。利用ガイドの行を検証済にした |
| 2026-12-09 05:38 | 受入確認と整理 | 受入条件の 9 項目に適合。LADR-008 を実装に合わせて更新。残課題一覧を作り 4 件を転記、対策元の残課題の最終状態を確定し、対策元の案件の記録を `../past/` へ移動 |

## 反映と検証の記録

| 受入条件 (最終仕様の 10 章) | 結果 | 根拠 |
| --- | --- | --- |
| 1. コミットの前の `go vet` (3 つの OS) と `go test`、基盤の自己試験 (Linux と Windows) | 適合 | Go を変えたコミット (56d6a30、750ad00) の前に実行。基盤の自己試験は Linux 100 件、Windows 98 件が通過し 2 件は省略 (確認記録の 5.1、5.3) |
| 2. プッシュの後の CI | 適合 | 各プッシュの CI が 3 つの OS と `build` で成功。76eaded の 1 回目の失敗は Go の試験の不安定で、再実行で成功し、原因を Q-016 (LADR-009、750ad00) で直した |
| 3. nginx の P1 から P8 と文書 | 適合 | 確認記録の 2 章、4ad6454 |
| 4. Windows の 16 項目と追加の 3 項目 | 適合 | 確認記録の 3 章、4ad6454 (一覧の表示は LADR-008、56d6a30) |
| 5. 5.3 の自己試験と 5.4 の確認、5.6 の文書 | 適合 | 確認記録の 5 章、76eaded、71ba6cc、6d68036 |
| 6. 6.2 の自己試験と 6.3 の文書 | 適合 | 確認記録の 5.1、6d68036。実機の `stack.txt` は止まるシナリオがなく未検証と記載 (BL-054 を転記) |
| 7. 7 章の 4 行 | 適合 | 309 行と 650 行は検証済 (30b35c7)、651 行は - と理由 (30b35c7)、Ctrl+C の行は検証済 (確認記録の 7 章、de27588) |
| 8. 文書の方針 | 適合 | 各コミットで `docs/ja/` と `docs/en/` を同時に変更。表の行数は日本語と英語で一致。状態は 検証済 / 未検証 / - |
| 9. 確認で加えたものの片付け | 適合 | nginx のコンテナーとサーバーのプロセスなし、一時的なデータベースとトークンは削除、CLI の登録の残りは 0 件。Codex の信頼の記録は件数だけを記録 (確認記録の 5.2、5.3) |

