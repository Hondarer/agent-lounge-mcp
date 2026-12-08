<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-08 19:53:42 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-remaining-backlog-backlog.md` (対策元の残課題一覧。10 件を検討の対象とします)。
下流文書: `261208-proxy-harness-followup-discussion.md` (検討用 Markdown)、`261208-proxy-harness-followup-lightadr.md` (簡易 ADR)、`261208-proxy-harness-followup-design.md` (最終仕様)、`261208-proxy-harness-followup-backlog.md` (残課題一覧)、`261208-proxy-harness-followup-validation.md` (確認記録)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261208 プロキシと基盤の続き 全体管理

ファイル名: `261208-proxy-harness-followup-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261208-proxy-harness-followup-discussion.md`) に、決定事項は簡易 ADR (`261208-proxy-harness-followup-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `proxy-harness-followup`

検討用 Markdown の版: 2

状態: 検討中

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後にこの文書を更新します。決定事項は、Q を解決済みにした時点、またはユーザーが決定を明示した時点で簡易 ADR へ反映します。見送りの決定や範囲外の気付きは、生じた時点で `261208-proxy-harness-followup-backlog.md` に追記します。対策元 `261208-remaining-backlog-backlog.md` の状態と経緯も、案件の開始時から随時更新します。作業 4 の項目は、[Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) から [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方) の回答に合わせて見直します。

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- 🔄 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (Fable による立案と、このセッションによる根拠の確認。対策元 `261208-remaining-backlog-backlog.md` の 10 件の状態を「検討中」へ更新し、継続案件の開始を記録)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 ([Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) から [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方)) の作成
    - 🔄 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者) ← **CURRENT**
    - ⏸️ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、WBS の見直し (ルートレスの podman で nginx の接続元を保てるかの事前調査 (セッション用の一時フォルダーでの試行) と、Windows の側の事実の調査 (watercooler-sub-Win) を含む。対策元 `261208-remaining-backlog-backlog.md` へ合意方針や見送り決定を随時反映)
- ⏸️ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ⏸️ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ⏸️ 2.2. 方針・前提条件の合意確定
- ⏸️ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ⏸️ 3.1. `261208-proxy-harness-followup-design.md` の作成 (項目ごとの章と受入条件。対策元 `261208-remaining-backlog-backlog.md` へ確定方針・状態を反映)
    - ⏸️ 3.2. 最終仕様における受入条件と整合性の確認
    - ⏸️ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート)
- ⏸️ 4. 承認された最終仕様に従った作業の実施 (Q-001 の回答で見直し済み。Q-010 から Q-012 の回答で更新する)
    - ⏸️ 4.1. BL-066 と BL-030 の一部: nginx (podman) の構成、接続元の確認 (WSL と Windows から)、待ち受けと中断の確認、片付け
    - ⏸️ 4.2. BL-067: Windows の実行ファイルでの手での確認 (watercooler-sub-Win)
    - ⏸️ 4.3. BL-068: `scripts/interactive/harness/agents.py` と自己試験、Linux と Windows の実機
    - ⏸️ 4.4. BL-054 の一部: 止まったときの証拠と時間の上限 (`scripts/interactive/`) と自己試験
    - ⏸️ 4.4a. 未検証の行: `cli-without-mcp.md` の 309 行と `user-guide.md` の 650 行 (WSL の実行ファイル)、676 行 (利用者による物理的なキーボードでの Ctrl+C)
    - ⏸️ 4.5. 文書の更新 (`docs/ja/` を先に、同じコミットで `docs/en/`)、`go vet ./...`、`go test ./...`、基盤の自己試験、コミット、プッシュ、CI の確認 (対策元の該当項目を随時更新)
    - ⏸️ 4.6. 受入条件への適合確認 (全作業の完了確認)
    - ⏸️ 4.7. 簡易 ADR の最終確認
    - ⏸️ 4.8. 残課題一覧 (`261208-proxy-harness-followup-backlog.md`) の再構築と整理 (対策元の未対処項目の転記と、対策元の最終状態の確定。対策元の案件の記録の `../past/` への移動)
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: 未確定 (Q-001 の回答で確定)。候補は `docs/ja/user-guide.md` と `docs/en/user-guide.md` の検証済みの範囲、`docs/ja/interactive-verification.md` と `docs/en/interactive-verification.md` の検証済みの範囲と制限事項、`docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の検証済みの範囲、`scripts/interactive/harness/agents.py`、`scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`、`scripts/interactive/tests/`、確認の結果によっては `internal/server/source.go`。

今回の対象範囲: BL-066、BL-030 の一部 (nginx 経由の待ち受けと中断)、BL-067、BL-068、BL-054 の一部、および利用ガイドと CLI の文書の未検証の行のうち `cli-without-mcp.md` の 309 行、`user-guide.md` の 650 行と 676 行 (LADR-002。未検証の行は Q-008 の補足)。BL-051、BL-055、BL-040 は送らないと決めて残課題から外し (LADR-003)、BL-030 の物理的に別のマシン、BL-035 の (1) と (9)、Kiro CLI native Linux は残課題に残します (LADR-002)。

書き込み可能な検討文書: この文書、検討用 Markdown (`261208-proxy-harness-followup-discussion.md`)、簡易 ADR (`261208-proxy-harness-followup-lightadr.md`)、残課題一覧 (`261208-proxy-harness-followup-backlog.md`、対策元 `261208-remaining-backlog-backlog.md`)

参照資料と版: リポジトリの `main` (コミット 9ba130a 以降)。`AGENTS.md`、`docs/ja/` の 4 文書、対策元の残課題一覧、前の案件の確認記録 `261208-remaining-backlog-validation.md`、Fable の立案 (このセッションの会話。読むだけで作成)。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 利用者の指示「次の案件をFableに立案させて」「案件開始して」。扱う項目は [Q-001](261208-proxy-harness-followup-discussion.md#q-001-この案件で扱う項目) |
| 範囲・境界 | 未解決 | 扱う項目と残す項目は LADR-002 で確定。BL-035 の 3 件と未検証の 4 行の扱いは [Q-010](261208-proxy-harness-followup-discussion.md#q-010-端末の再現の相違の文書の記載)、[Q-011](261208-proxy-harness-followup-discussion.md#q-011-linux-arm64-の行の書き方) で確認中 |
| 入力・根拠 | 確認済み | 対策元の残課題一覧と、文書の行 (利用ガイドの 683、743、744 行など) をこのセッションで確かめた |
| 整合性・依存関係 | 未解決 | [Q-012](261208-proxy-harness-followup-discussion.md#q-012-codex-と-agy-を確かめる対象として動かすか) (Codex と agy を確かめる対象として動かすか)。`AGENTS.md` の状態の書き方は [Q-011](261208-proxy-harness-followup-discussion.md#q-011-linux-arm64-の行の書き方)、文書の制限事項は [Q-010](261208-proxy-harness-followup-discussion.md#q-010-端末の再現の相違の文書の記載) |
| 実現性・例外 | 未解決 | ルートレスの podman で接続元を保てるか (1.4 で調査)、Codex と agy の利用枠 |
| 受入条件・検証 | 未解決 | Q-001 の回答の後に、項目ごとに最終仕様で定める |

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
| [Q-007](261208-proxy-harness-followup-discussion.md#q-007-再発を待つ基盤の課題の扱い) | 再発を待つ基盤の課題の扱い (BL-035 の (3)、(13)、(17)) | 未解決 | Q-001、Q-010 | 未反映 (Q-010 の回答の後) |
| [Q-008](261208-proxy-harness-followup-discussion.md#q-008-残課題にない未検証の行の扱い) | 残課題にない未検証の行の扱い | 未解決 | Q-001、Q-011 | 未反映 (Q-011 の回答の後) |
| [Q-009](261208-proxy-harness-followup-discussion.md#q-009-作業の進め方) | 作業の進め方 | 未解決 | Q-012 | 未反映 (Q-012 の回答の後) |
| [Q-010](261208-proxy-harness-followup-discussion.md#q-010-端末の再現の相違の文書の記載) | 端末の再現の相違の文書の記載 (BL-035 の (3)) | 未回答 | Q-007 | 未反映 |
| [Q-011](261208-proxy-harness-followup-discussion.md#q-011-linux-arm64-の行の書き方) | Linux arm64 の行の書き方 | 未回答 | Q-008 | 未反映 |
| [Q-012](261208-proxy-harness-followup-discussion.md#q-012-codex-と-agy-を確かめる対象として動かすか) | Codex と agy を確かめる対象として動かすか | 未回答 | Q-001、Q-009 | 未反映 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261208-proxy-harness-followup-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 未確定

最終仕様 (design.md) の合意版 (第 2 ゲート): 未承認

更新予定の成果物: 未確定

受入条件: 未確定

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-08 19:29 | 立案 | 利用者の指示「次の案件をFableに立案させて」で、Fable が対策元の 10 件から計画案を作成 (読むだけ)。このセッションが根拠の行を確かめ、未検証の行の 1 件 (`cli-without-mcp.md` の 311 行) の誤りを除いた |
| 2026-12-08 19:44 | 案件の開始 | 利用者の指示「案件開始して」。全体管理文書と検討用 Markdown (Q-001 から Q-009) を作成し、対策元の 10 件を「検討中」に更新。簡易 ADR の LADR-001 |
| 2026-12-08 19:51 | 第 1 ターンの回答 | 利用者が Q-001 から Q-009 に回答 (検討用 Markdown の保存時刻)。Q-001 から Q-006 を解決済みにし、簡易 ADR の LADR-002、LADR-003 に反映。Q-007、Q-008、Q-009 は補足との食い違いがあり未解決とし、Q-010 から Q-012 を追加 (版 2)。WBS に 4.4a を追加 |

## 反映と検証の記録

未着手。
