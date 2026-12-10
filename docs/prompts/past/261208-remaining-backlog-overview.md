<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-08 18:44:26 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `../past/261206-codex-trust-backlog.md` (対策元の残課題一覧。BL-064 を対策します)、`../past/261206-agent-backlog-backlog.md` (対策元の残課題一覧。BL-051、BL-031、BL-013 を対策します)。
下流文書: `261208-remaining-backlog-discussion.md` (検討用 Markdown)、`261208-remaining-backlog-lightadr.md` (簡易 ADR)、`261208-remaining-backlog-design.md` (最終仕様)、`261208-remaining-backlog-validation.md` (確認記録)、`261208-remaining-backlog-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261208 残課題の続き 全体管理

ファイル名: `261208-remaining-backlog-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261208-remaining-backlog-discussion.md`) に、決定事項は簡易 ADR (`261208-remaining-backlog-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `remaining-backlog`

検討用 Markdown の版: 3

状態: 検討中

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

最終仕様は、4 件の合意がそろってから、まとめて 1 回で承認を受けます (LADR-003)。承認の後は、課題ごとにコミットしてプッシュし、CI を確かめます。BL-051 の作業は、test-bed を使う back-wsl の作業の後になります (LADR-005)。Windows の側の作業は、Windows の側のエージェント (watercooler-sub-Win) が実行し、このセッションが結果を記録します (簡易 ADR の LADR-002)。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (対策元 `../past/261206-codex-trust-backlog.md` の BL-064、`../past/261206-agent-backlog-backlog.md` の BL-051、BL-031、BL-013 の状態を「検討中」へ更新し、継続案件の開始を記録)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 ([Q-001](261208-remaining-backlog-discussion.md#q-001-最終仕様の承認の単位) から [Q-017](261208-remaining-backlog-discussion.md#q-017-確認の後の仮想マシンの状態)) の作成と、Windows の側の事実の調査 (watercooler-sub-Win) の反映
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、WBS の見直し (対策元の 2 つの `backlog.md` へ合意方針や見送り決定を随時反映)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261208-remaining-backlog-design.md` の作成 (課題ごとの章。対策元 `backlog.md` へ確定方針・状態を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施 (最終仕様の 2 章の順序)
    - ✅ 4.1. BL-031 (最終仕様の 3 章)
        - ✅ 4.1.1. スキーマ `internal/store/schema/0011_user_roles.sql` と `internal/store/users.go` (区分、許可の一覧。Grok が実施し、レビュー済み)
        - ✅ 4.1.2. トークンの接頭辞 (`internal/auth/auth.go`) と、接頭辞を含む既存の試験 (Grok が実施し、レビュー済み)
        - ✅ 4.1.3. 管理コマンド (`cmd/agents-watercooler-mcp/user.go`: `--admin`、`user role`、`user allow-from`、`user list` の列) (Grok が実施し、レビュー済み)
        - ✅ 4.1.4. `--trusted-proxy` (`internal/config/`、`main.go`) と接続元の判定・403 (`internal/server/auth.go`) (Grok が実施し、レビュー済み)
        - ✅ 4.1.5. 管理のツール 4 つと `chat_inbox` の確認、`watercooler_help` の案内 (`internal/tools/`) (Fable のレビューの指摘を修正。Q-034 の A を反映)
        - ✅ 4.1.6. 試験 (最終仕様の 3.9) と、`go vet ./...`、`go test ./...`、自己試験 (各手順で追加。Fable の指摘の試験を含む)
        - ✅ 4.1.7. WSL での実行ファイルの手での確認 (受入条件 4) (確認記録の 2 章)
        - ✅ 4.1.8. `docs/ja/reference.md`、`docs/ja/user-guide.md` の更新 (Grok が作成し、レビュー済み。SKILL.md、README.md、cli-without-mcp.md を含む)
        - ✅ 4.1.9. コミット、プッシュ、CI の確認と反映 (対策元 `../past/261206-agent-backlog-backlog.md` の BL-031 を更新) (コミット a0cae40、CI 成功)
    - ✅ 4.2. BL-064 (最終仕様の 4 章。watercooler-sub-Win)
        - ✅ 4.2.1. watercooler-sub-Win への依頼 (準備、確認の項目) (Codex 以外の 5 つの CLI は全シナリオ done。Codex は信頼の指定が届かず中断し、修正後に再実行)
            - ✅ 4.2.1.1. Q-035 の A: `_codex_trust` を TOML のリテラル文字列に直し、Codex の確認の再実行を依頼 (コミット c06ac5d、CI 成功。Windows で Codex のシナリオ 1〜6 は done)
        - ✅ 4.2.2. 結果の受領と確認記録 `261208-remaining-backlog-validation.md` への記録
        - ✅ 4.2.3. `docs/ja/interactive-verification.md`、`docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md`、`SKILL.md` の検証済みの範囲の更新
        - ✅ 4.2.4. コミット、プッシュ、CI の確認 (対策元 `../past/261206-codex-trust-backlog.md` の BL-064 を更新) (コミット f1ef832、CI 成功)
    - ✅ 4.3. BL-051 (最終仕様の 5 章。back-wsl の作業の後。4.1 と並行)
        - ✅ 4.3.1. back-wsl の知らせの受領と、チェックポイントの作成 (watercooler-sub-Win。`before-remaining-backlog-bl051`、2026-12-08 6:56:29)
        - ✅ 4.3.2. 仮想マシンの準備 (PowerShell 7 の MSI、Node.js、Codex) と、利用者による Codex のログイン (PowerShell 7.6.10 の MSI、Node.js v26.14.0、Codex 0.174.0。ログインは利用者)
        - ✅ 4.3.3. `hostname` の確認 (`read-only`、`workspace-write` の各 3 回) と確認記録への記録、報告の文面の更新 (SSH、デスクトップのセッション、同じ仮想マシンでの Store 版との比較、ホストでの切り分け。失敗の条件は起動元のパッケージ ID と `elevated`)
        - ✅ 4.3.4. チェックポイントへの復元と停止 (watercooler-sub-Win)、back-wsl への知らせ (利用者が watercooler-sub-Win のセッションで許可して実行。State は Off)
        - ✅ 4.3.5. `docs/ja/user-guide.md` の更新、コミット、プッシュ、CI の確認 (対策元の BL-051 を更新) (コミット 8192317、CI 成功)
    - ✅ 4.4. BL-013 (最終仕様の 6 章)
        - ✅ 4.4.1. agy による `docs/en/reference.md` の英訳と確認 (Fable の読み比べの指摘 23 件を agy が修正。修正は 13:33 までに済んでいた)
        - ✅ 4.4.2. agy による `docs/en/user-guide.md` の英訳と確認 (Fable の読み比べの指摘 13 件を agy が修正)
        - ✅ 4.4.3. agy による `docs/en/cli-without-mcp.md` の英訳と確認 (指摘 8 件を agy が修正)
        - ✅ 4.4.4. agy による `docs/en/interactive-verification.md` の英訳と確認 (指摘 4 件を agy が修正)
        - ✅ 4.4.5. agy による `README.md`、`docs/README.md` の併記と確認 (確認記録の 4 章)
        - ✅ 4.4.6. `AGENTS.md`、`SKILL.md` の更新 (英訳と同じコミット 4fca7ed)
        - ✅ 4.4.7. コミット、プッシュ、CI の確認、GitHub の概要の設定 (対策元の BL-013 を更新) (コミット 4fca7ed、CI 成功。概要は英語の文面に設定済み)
    - ✅ 4.5. 受入条件への適合確認 (全作業の完了確認) (8 項目に適合。BL-013 のコミットの前にも `go vet` (3 つの OS) と `go test` が通過)
    - ✅ 4.6. 簡易 ADR の最終確認 (Q-033、Q-035 と、その後の対話での指示 (ホストでの切り分け、追加の試行、agy の回復を待つ) を反映)
    - ✅ 4.7. 残課題一覧 (`261208-remaining-backlog-backlog.md`) の再構築と整理 (対策元の 2 つの `backlog.md` の未対処項目の転記と、対策元の最終状態の確定) (整理済み、10 件。対策元の 2 案件はすべて対応済みか転記済みのため、記録を `../past/` へ移動)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (Tetsuo Honda、2026-12-08 18:44 JST、「承認。」)

## 対象と参照資料

対象成果物: 最終仕様の 3.8、4.3、5.2、6.1、6.4 (`docs/ja/`、`docs/en/` (新規)、`README.md`、`docs/README.md`、`AGENTS.md`、`.agents/skills/*/SKILL.md`、`internal/auth/`、`internal/store/`、管理コマンド、`scripts/interactive/`)

今回の対象範囲: BL-064、BL-051、BL-031、BL-013 (利用者の指示。簡易 ADR の LADR-001)。対策元のほかの未対処の項目 (BL-055、BL-030、BL-035、BL-040、Kiro CLI native Linux、BL-054) は対象外です。

書き込み可能な検討文書: この文書、検討用 Markdown (`261208-remaining-backlog-discussion.md`)、簡易 ADR (`261208-remaining-backlog-lightadr.md`)

参照資料と版:

- `../past/261206-codex-trust-backlog.md` の BL-064、`../past/261206-agent-backlog-backlog.md` の BL-051、BL-031、BL-013 (いずれも整理済み)
- リポジトリの `HEAD`: `064346b`
- `AGENTS.md` (文書の方針、`docs/en/` の規定)
- この環境 (Linux x86_64、WSL 2): Codex 0.174.0、agy 1.5.25、Claude Code 2.1.337、Copilot CLI 1.0.121、Kiro CLI 3.8.2。Windows の相互運用が使え、Windows 11 Pro for Workstations の側に 6 つの CLI、Python、Go があります。Hyper-V の仮想マシン `test-bed` (停止中) があります。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 利用者の指示 (LADR-001)。BL-031 は [Q-010](261208-remaining-backlog-discussion.md#q-010-権限の区分で分ける操作) の補足 |
| 範囲・境界 | 確認済み | [Q-003](261208-remaining-backlog-discussion.md#q-003-bl-064-の確認の範囲)、[Q-009](261208-remaining-backlog-discussion.md#q-009-bl-031-で扱う機能)、[Q-014](261208-remaining-backlog-discussion.md#q-014-英訳する文書の範囲)、[Q-020](261208-remaining-backlog-discussion.md#q-020-mcp-で提供する管理の操作)、[Q-027](261208-remaining-backlog-discussion.md#q-027-github-の概要の英語化) |
| 入力・根拠 | 確認済み | Windows の側 (watercooler-sub-Win の調査)、test-bed (back-wsl の回答)、参考のリポジトリ `/home/user/backscratcher-mcp` |
| 整合性・依存関係 | 確認済み | [Q-022](261208-remaining-backlog-discussion.md#q-022-プロキシ経由でのユーザーごとの接続元の制限) で Q-011 と Q-012 の組み合わせを解消。[Q-024](261208-remaining-backlog-discussion.md#q-024-旧い接頭辞のトークンの扱い) は名前の変更の方針と一致 |
| 実現性・例外 | 確認済み | [Q-028](261208-remaining-backlog-discussion.md#q-028-信頼するプロキシの指定の形) から [Q-032](261208-remaining-backlog-discussion.md#q-032-接続元の制限を設定していないユーザーの扱い)、[Q-018](261208-remaining-backlog-discussion.md#q-018-test-bed-を戻す先)、[Q-026](261208-remaining-backlog-discussion.md#q-026-ssh-での確認の条件)、[Q-025](261208-remaining-backlog-discussion.md#q-025-agy-に英訳させる方法)、[Q-021](261208-remaining-backlog-discussion.md#q-021-ユーザー-local-の権限の区分) |
| 受入条件・検証 | 確認済み | LADR-003、LADR-004、LADR-005 (SSH の条件) |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261208-remaining-backlog-discussion.md#q-001-最終仕様の承認の単位) | 最終仕様の承認の単位 (案件全体) | 解決済み | Q-016 | LADR-003 |
| [Q-002](261208-remaining-backlog-discussion.md#q-002-コミットとプッシュの時期) | コミットとプッシュの時期 (案件全体) | 解決済み | なし | LADR-003 |
| [Q-003](261208-remaining-backlog-discussion.md#q-003-bl-064-の確認の範囲) | BL-064 の確認の範囲 (BL-064) | 解決済み | Q-004 | LADR-004 |
| [Q-004](261208-remaining-backlog-discussion.md#q-004-windows-に残る旧名の登録と保存場所) | Windows に残る旧名の登録と保存場所 (BL-064) | 解決済み | Q-003 | LADR-004 |
| [Q-005](261208-remaining-backlog-discussion.md#q-005-windows-の確認で-cli-の設定に加わる記録の扱い) | Windows の確認で CLI の設定に加わる記録の扱い (BL-064) | 解決済み | なし | LADR-004 |
| [Q-006](261208-remaining-backlog-discussion.md#q-006-仮想マシン-test-bed-の操作の方法) | 仮想マシン test-bed の操作の方法 (BL-051) | 解決済み | Q-007 | LADR-002、LADR-005 |
| [Q-007](261208-remaining-backlog-discussion.md#q-007-仮想マシンに入れるもの) | 仮想マシンに入れるもの (BL-051) | 解決済み | Q-006 | LADR-005 |
| [Q-008](261208-remaining-backlog-discussion.md#q-008-codex-の開発元への報告の送信) | Codex の開発元への報告の送信 (BL-051) | 解決済み | なし | LADR-005 |
| [Q-009](261208-remaining-backlog-discussion.md#q-009-bl-031-で扱う機能) | BL-031 で扱う機能 (BL-031) | 解決済み | Q-010 から Q-012 | LADR-006、LADR-007 |
| [Q-010](261208-remaining-backlog-discussion.md#q-010-権限の区分で分ける操作) | 権限の区分で分ける操作 (BL-031) | 解決済み | Q-009 | LADR-006 |
| [Q-011](261208-remaining-backlog-discussion.md#q-011-接続元の制限の単位) | 接続元の制限の単位 (BL-031) | 解決済み | Q-009、Q-012 | LADR-007 |
| [Q-012](261208-remaining-backlog-discussion.md#q-012-リバース-プロキシ経由の接続元) | リバース プロキシ経由の接続元 (BL-031) | 解決済み | Q-009、Q-011 | LADR-007 |
| [Q-013](261208-remaining-backlog-discussion.md#q-013-トークンの接頭辞-alm_) | トークンの接頭辞 alm_ (BL-031) | 解決済み | Q-009 | LADR-008 |
| [Q-014](261208-remaining-backlog-discussion.md#q-014-英訳する文書の範囲) | 英訳する文書の範囲 (BL-013) | 解決済み | なし | LADR-009 |
| [Q-015](261208-remaining-backlog-discussion.md#q-015-readme-の言語の構成) | README の言語の構成 (BL-013) | 解決済み | なし | LADR-009 |
| [Q-016](261208-remaining-backlog-discussion.md#q-016-英訳の作業の順序) | 英訳の作業の順序 (BL-013) | 解決済み | Q-001 | LADR-009 |
| [Q-017](261208-remaining-backlog-discussion.md#q-017-確認の後の仮想マシンの状態) | 確認の後の仮想マシンの状態 (BL-051) | 解決済み | Q-006、Q-007 | LADR-005 |
| [Q-018](261208-remaining-backlog-discussion.md#q-018-test-bed-を戻す先) | test-bed を戻す先 (BL-051) | 解決済み | Q-006、Q-017 | LADR-005 |
| [Q-019](261208-remaining-backlog-discussion.md#q-019-管理者の区分の指定の方法) | 管理者の区分の指定の方法 (BL-031) | 解決済み | Q-010 | LADR-006 |
| [Q-020](261208-remaining-backlog-discussion.md#q-020-mcp-で提供する管理の操作) | MCP で提供する管理の操作 (BL-031) | 解決済み | Q-010、Q-019 | LADR-006 |
| [Q-021](261208-remaining-backlog-discussion.md#q-021-ユーザー-local-の権限の区分) | ユーザー local の権限の区分 (BL-031) | 解決済み | Q-010 | LADR-006 |
| [Q-022](261208-remaining-backlog-discussion.md#q-022-プロキシ経由でのユーザーごとの接続元の制限) | プロキシ経由でのユーザーごとの接続元の制限 (BL-031) | 解決済み | Q-011、Q-012 | LADR-007 |
| [Q-023](261208-remaining-backlog-discussion.md#q-023-トークンの新しい接頭辞) | トークンの新しい接頭辞 (BL-031) | 解決済み | Q-013 | LADR-008 |
| [Q-024](261208-remaining-backlog-discussion.md#q-024-旧い接頭辞のトークンの扱い) | 旧い接頭辞のトークンの扱い (BL-031) | 解決済み | Q-013、Q-023 | LADR-008 |
| [Q-025](261208-remaining-backlog-discussion.md#q-025-agy-に英訳させる方法) | agy に英訳させる方法 (BL-013) | 解決済み | Q-014 | LADR-009 |
| [Q-026](261208-remaining-backlog-discussion.md#q-026-ssh-での確認の条件) | SSH での確認の条件 (BL-051) | 解決済み | Q-006 | LADR-005 |
| [Q-027](261208-remaining-backlog-discussion.md#q-027-github-の概要の英語化) | GitHub の概要の英語化 (BL-013) | 解決済み | Q-014、Q-015 | LADR-009 |
| [Q-028](261208-remaining-backlog-discussion.md#q-028-信頼するプロキシの指定の形) | 信頼するプロキシの指定の形 (BL-031) | 解決済み | Q-022 | LADR-007 |
| [Q-029](261208-remaining-backlog-discussion.md#q-029-x-forwarded-for-から接続元を選ぶ規則) | X-Forwarded-For から接続元を選ぶ規則 (BL-031) | 解決済み | Q-028 | LADR-007 |
| [Q-030](261208-remaining-backlog-discussion.md#q-030-x-forwarded-for-がない場合の扱い) | X-Forwarded-For がない場合の扱い (BL-031) | 解決済み | Q-029 | LADR-007 |
| [Q-031](261208-remaining-backlog-discussion.md#q-031-forwarded-ヘッダーの扱い) | Forwarded ヘッダーの扱い (BL-031) | 解決済み | Q-022 | LADR-007 |
| [Q-032](261208-remaining-backlog-discussion.md#q-032-接続元の制限を設定していないユーザーの扱い) | 接続元の制限を設定していないユーザーの扱い (BL-031) | 解決済み | Q-011 | LADR-007 |
| [Q-033](261208-remaining-backlog-discussion.md#q-033-bl-051-のデスクトップのセッションでの確認) | BL-051 のデスクトップのセッションでの確認 | 解決済み | Q-026 | LADR-005 |
| [Q-034](261208-remaining-backlog-discussion.md#q-034-読めない-x-forwarded-for-の扱い-q-030-の見直し) | 読めない X-Forwarded-For の扱い (BL-031) | 解決済み | Q-029、Q-030 | LADR-007 |
| [Q-035](261208-remaining-backlog-discussion.md#q-035-windows-で-codex-に信頼の指定が届かない件の扱い-bl-064) | Windows で Codex に信頼の指定が届かない件の扱い (BL-064) | 解決済み | Q-033 | LADR-004 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261208-remaining-backlog-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (Q-001 から Q-032 がすべて解決済み。2026-12-08 06:25 に通過)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-08 06:33、対話での「承認」)

更新予定の成果物: 最終仕様の 3.8、4.3、5.2、6.1、6.4 の各ファイル

受入条件: 最終仕様 `261208-remaining-backlog-design.md` の 8 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-08 05:21 以降 | 対象の選定 | 対話で意向を確認。BL-064、BL-031、BL-013、BL-051 を選択 (BL-051 は Hyper-V のマシンで検証)。LADR-001 |
| 2026-12-08 05:21 以降 | 連携の指示 | 利用者の指示「watercooler-sub-Win という名前のエージェントが Windows 側に待機しているので、連携して作業してください」。LADR-002。Windows の側の事実の調査 (読むだけ) を依頼 |
| 2026-12-08 05:54 以前 | 案件の開始 | 全体管理文書、検討用 Markdown (版 1)、簡易 ADR を作成。対策元の BL-064、BL-051、BL-031、BL-013 を「検討中」へ更新 |
| 2026-12-08 05:54 以前 | Windows の側の事前調査の反映 | watercooler-sub-Win の調査の結果で、Q-004 を書き直し、Q-003、Q-006 の **Context** を補い、Q-017 を追加。検討用 Markdown の版 1 を提示 |
| 2026-12-08 05:54 | Q-001 から Q-017 の回答 | 検討用 Markdown 上のチェック (回答日時はファイルの保存時刻)。14 件を解決済みにし、LADR-003 から LADR-009 に反映。Q-012、Q-017 は未解決 |
| 2026-12-08 06:02 以前 | test-bed の利用状況の問い合わせ | Q-006 の補足により back-wsl に問い合わせ、回答を受領 (接続は SSH、ゲストの中身、チェックポイント、作業の終わりは未確定) |
| 2026-12-08 06:02 以前 | 確認項目の追加 | Q-018 から Q-027 を追加 (検討用 Markdown の版 2) |
| 2026-12-08 06:02 以前 | back-wsl との取り決め | back-wsl が、BL-134 の検証の後に知らせること、SSH の設定 (OpenSSH Server、ファイアウォールの規則、管理者の公開鍵、`~/.ssh/config` の `Host test-bed`、ホストの `%TEMP%` の中継) を残すことを了承。中継は `%TEMP%` にあり、一時ファイルの削除で消える場合があり、その場合は back-wsl が作り直す |
| 2026-12-08 06:02 | Q-018 から Q-027 の回答 | 検討用 Markdown 上のチェック (回答日時はファイルの保存時刻)。すべて解決済み。Q-022 の B で Q-012 の方針を見直し、Q-012、Q-017 も解決済みにした。LADR-005 から LADR-009 を更新 |
| 2026-12-08 06:04 | 確認項目の追加 | Q-028 から Q-032 を追加 (検討用 Markdown の版 3。信頼するプロキシの細部と、制限を設定していないユーザーの扱い) |
| 2026-12-08 06:24 | Q-028 から Q-032 の回答 | 検討用 Markdown 上のチェック。すべて解決済み。LADR-007 を更新 |
| 2026-12-08 06:25 | 第 1 ゲートの通過 | Q-001 から Q-032 がすべて解決済みで、観点別の確認がすべて確認済み、簡易 ADR の決定が回答と一致することを確認。最終仕様 `261208-remaining-backlog-design.md` の作成に着手 |
| 2026-12-08 06:28 | 最終仕様の提示 | `261208-remaining-backlog-design.md` を作成し、作業 WBS の 4 を詳細化。第 2 ゲート (承認の受付) を待機 |
| 2026-12-08 06:33 | 第 2 ゲートの通過 | 対話で「承認」。作業の分担の指示を LADR-010 に記録。作業 4.1 (BL-031) に着手 |
| 2026-12-08 06:56 | back-wsl の作業の終わり | back-wsl から、test-bed の作業 (BL-134、BL-137) の終わりと、SSH の設定を残したこと、チェックポイントが 3 つ (最新は before-bl134-verify) であることの知らせを受領 |
| 2026-12-08 06:56 | 作業 WBS の見直し | Codex の利用の上限が近く、test-bed が空いたため、4.3 (BL-051) を 4.1 (BL-031、Grok が実施中) と並行して進める |
| 2026-12-08 07:31 | Q-033 の回答 | 対話で A。デスクトップのセッションでの確認を実施 |
| 2026-12-08 07:31 以降 | BL-051 の追加の調査 | 利用者が、Store 版とインストーラー版の結果の差を試験の環境の問題と疑い、Fable による深掘りを指示。同じ仮想マシンでの比較で、成否はサンドボックスの方式 (`windows.sandbox`) と起動元のセッションで決まり、Store 版の失敗は `elevated` だけで再現。文書の変更を取り消し、確認記録の評価を書き直した |
| 2026-12-08 07:56 | ホストでの切り分けの許可 | 利用者が、ホストで `codex sandbox` を `unelevated` と `elevated` で 1 回ずつ試すこと (ローカル ユーザーとファイアウォールの規則が作られる可能性を含む) を許可。watercooler-sub-Win に依頼 |
| 2026-12-08 08:44 | Q-034 の回答 | A。BL-031 の実装で、右から辿る途中の読めない値を「不明」とする |
| 2026-12-08 11:05 | BL-064 の中断 | watercooler-sub-Win から、Codex 以外の 5 つの CLI はすべて done、Codex は Windows で信頼の指定 (`-c projects=...`) が TOML として読まれず起動しないとの報告。設計 4.4 に従い中断し、Q-035 を追加 |
| 2026-12-08 12:41 | Q-035 の回答 | 対話で A。`_codex_trust` を直し、Codex の確認をやり直す |
| 2026-12-08 13:15 | BL-064 の結果の受領 | watercooler-sub-Win から、c06ac5d で Codex を含むすべての項目が合格との最終報告。確認記録の 3 章に記録し、文書の検証済みの範囲を更新 |
| 2026-12-08 13:20 以降 | BL-013 の英訳 | agy (1.5.25) で 4 つの文書を並行して英訳。構成 (見出し、表、コード ブロック) とリンクは、スクリプトで正本と一致。Fable 3 体が読み比べ、誤訳と付け足しを指摘。正本の不備 3 件 (`--as` の必須の例外、`chat_history` の `session_key`、壊れた文) は日本語版を直した |
| 2026-12-08 13:34 | agy の利用の上限 | user-guide.md の修正の後、agy が利用の上限 (429、回復は約 4 時間 43 分後) に達し、残りの修正と README の併記が未了。利用者の判断で、agy の回復を待って再開 (Grok、kiro-cli への切り替えはしない) |
| 2026-12-08 18:20 | agy の作業の再開 | agy の利用の上限の回復を待ち、reference.md、cli-without-mcp.md、interactive-verification.md の指摘の修正と、README 2 つの併記を並行して再開 |
| 2026-12-08 18:25 | BL-013 の英訳の確認 | 3 文書の修正は 13:33 までに済んでいたことを確認。README 2 つの併記が完了。構成、リンク、日本語の側の文面を確かめ、確認記録の 4 章に記録 |
| 2026-12-08 18:33 | BL-013 の完了と整理 | コミット 4fca7ed (CI 成功)、GitHub の概要を設定。受入条件の確認、簡易 ADR の最終確認、残課題一覧の整理を行い、対策元の 2 案件の記録を `../past/` へ移動。第 3 ゲートへ |
| 2026-12-08 18:43 | Windows の後片付け | 利用者の指示で、watercooler-sub-Win が 6 つの CLI の MCP の登録を消した。Setup.exe は終わっていた。確認記録の 3.6 に記録 |
| 2026-12-08 18:44 | 第 3 ゲートの承認 | 利用者が成果物を承認 (「承認。」)。合意フローは完了。残課題一覧に未着手の 10 件があるため、記録は `current/` に残す |

## 反映と検証の記録

### Windows の側の事前調査 (第 1 ゲートの前、読むだけ)

- 実施: watercooler-sub-Win (Windows 11 Pro for Workstations)。設定ファイルのキーの名前とフォルダーの一覧を読むだけで、何も変更していません。トークンと資格情報の値は読んでいません。
- 結果の要旨は、検討用 Markdown の Q-003、Q-004、Q-006、Q-017 の **Context** に記載しました。
