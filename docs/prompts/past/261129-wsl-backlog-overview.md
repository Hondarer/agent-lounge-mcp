<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-11-29 21:26:00 JST
最終更新エージェント: codex
稼働 OS: Linux (WSL)
上流文書: `../current/261125-backlog-followup-backlog.md`
下流文書: `261129-wsl-backlog-discussion.md`、`261129-wsl-backlog-lightadr.md`、`261129-wsl-backlog-design.md`、`261129-wsl-backlog-validation.md`、`../current/261129-wsl-backlog-backlog.md`。
再開手順: agree-before-implement スキルと AGENTS.md を読み、`../current/261129-wsl-backlog-backlog.md` とこの完了記録を確認します。残件は current の backlog から再開します。
-->

# 261129 WSL の残課題整理 全体管理

## 案件の識別

検討 ID: wsl-backlog

検討用 Markdown の版: 4

状態: 完了 (成果物受入済み)

利用者は最終仕様を承認し、実装・評価を開始しました。コード作業を Grok CLI に委譲する試行は応答が得られず、Grok からのソース差分はありません。後続の実機評価では Grok CLI 1.0.92 が起動し、WSL で案内全文と shared・ルームの評価が完了しました。Kiro adapter は GPT-6.1-Sol High のサブエージェントが作成し、親がレビュー・統合しました。

追加指示により Kiro CLI を Windows と Linux の評価対象に加えます。保存された回答で、既存 CLI と同じ広い評価範囲、対話・非対話の V3、WSL 先行と他の環境の順次実施を選択済みです ([LADR-002](261129-wsl-backlog-lightadr.md#ladr-002-kiro-cli-の評価対象への追加))。設定・許可・モデル・確認回数と条件付きの事前許可も確定し、合意版 3 の最終仕様へ記載しました。

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。

- ✅ 1. 調査と前提合意
    - ✅ 1.1. 元 backlog、関連記録、実装、WSL 環境を読み取り調査
    - ✅ 1.2. discussion、簡易 ADR、元 backlog の継続案件参照を作成・更新
    - ✅ 1.3. 文書の差分・参照と必要なチェックを確認
    - ✅ 1.4. 保存された回答を受け付け、依存条件・補足・既存仕様と照合して決定を記録
    - ✅ 1.5. 未解決の対象選択と、Kiro の広い評価に必要な追加質問を作成
    - ✅ 1.6. 改版した文書の差分・回答保持・参照整合を確認
    - ✅ 1.7. 保存された追加回答と条件付きの事前許可を検証し、決定へ反映
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート)
    - ✅ 2.1. 全質問と観点別の未解決事項の解消を確認
    - ✅ 2.2. 簡易 ADR と回答の一致を確認し、合意版 3 を確定
- ✅ 3. 最終仕様の作成と承認 (第 2 ゲート)
    - ✅ 3.1. 合意した対象・受入条件・検証方法を最終仕様へ記載
    - ✅ 3.2. 最終仕様と回答・受入条件・参照の整合を確認
    - ✅ 3.3. [最終仕様](261129-wsl-backlog-design.md) の承認を受付 (2026-11-29 12:46 JST)
- ✅ 4. 承認された範囲の作業
    - ✅ 4.1. Kiro の検証用設定アダプターと自己試験を実装。Grok へのコード委譲は応答が得られず、GPT-6.1-Sol High のサブエージェントが作成したアダプターを親がレビュー・統合
    - ✅ 4.2. Kiro を共通ハーネスへ統合し、対話・非対話の専用エージェント準備経路と 6 シナリオを実装。後続 yolo 条件で全シナリオを再確認
    - ✅ 4.3. 実機評価
        - ✅ 4.3.1. Kiro K-01〜K-12 の WSL 評価。K-10 の OAuth 動的クライアント登録 HTTP 404 を制限として記録
        - ✅ 4.3.2. BL-035 (10) Claude Code 2.1.332 の通常・セッション用一時領域内での指示ファイル読み込みを確認
        - ✅ 4.3.3. BL-035 (3) 端末の 3 種の合成再現差を確認。実機判定への影響を示せず、未修正で継続 backlog へ移管
        - ✅ 4.3.4. BL-040 agy 1.5.19 の idle 閉鎖・サーバー再起動を各 3 回実行。最初の指示失敗は残る
        - ✅ 4.3.5. BL-050 Grok 1.0.92 の WSL 案内全文と shared・ルームを確認。Windows 項目は残る
    - ✅ 4.4. 必須の自動テスト、差分、受入条件の確認
    - ✅ 4.5. 恒久的な仕様と検証済み範囲を日本語の正本文書・スキル・`lounge_help` に反映
    - ✅ 4.6. 元 backlog の最新状態と全残件を今回 backlog へ引き継ぎ
- ✅ 5. 第 3 ゲート: 成果物の確認と受入
    - ✅ 5.1. 検証記録と残課題を確定し、概要と WBS を更新
    - ✅ 5.2. 成果物・検証結果・残課題一覧を提示し、利用者の受入を確認 (2026-11-29 21:26 JST)
    - ✅ 5.3. 完了した task records を `past/` へ移動し、current backlog の参照先を更新

第 2 ゲートで利用者の承認を受けたため、工程 4 を開始しました。Grok CLI はセッションを作成した後に応答せず、短い疎通確認でも停止したため、実装の委譲は完了していません。利用者の指示で Grok への委譲を試みた後、同じ限定作業を GPT サブエージェントへ委譲しています。親エージェントが差分を確認してから本作業ツリーへ統合します。

## 対象と参照資料

対策元は [残課題一覧](../current/261125-backlog-followup-backlog.md) の 10 件です。読み取り調査の結果と実行対象の提案を以下に記載します。

第 1 ゲート通過後の書き込み対象は、この overview、discussion、簡易 ADR、最終仕様、元 backlog の継続作業の状況です。対象成果物への反映は第 2 ゲートの承認後です。

対象候補は [Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) に示します。Kiro CLI の評価は追加要件として [Q-008](261129-wsl-backlog-discussion.md#q-008-kiro-cli-の最初の評価範囲) 以降で整理します。製品・基盤の実装、正本文書とスキルの更新、MCP 設定の変更、CLI の更新・インストール、外部への送信は今回実施しません。

### 読み取りで確認した環境と版

2026-11-29 のローカルコマンドとソースの読み取り結果です。利用可能なモデル、ログイン状態、利用上限、実際の MCP 接続は、エージェントによる実行では確認していません。Grok は [Q-006](261129-wsl-backlog-discussion.md#q-006-grok-の利用上限の確認) の補足で、利用者から「すでに利用可能。」との情報を受け付けました。

| 対象 | 確認した内容 |
| --- | --- |
| 実行環境 | Linux x86_64、WSL 2 (`/proc/version` の Microsoft WSL2 カーネル)。Windows ネイティブの環境と混同しない |
| 開発環境 | Go 1.27.4 (`/tmp/go/bin/go`)、Python 3.12.15。`go` は現在の PATH では見つからない |
| CLI | Claude Code 2.1.332、Codex 0.172.0、Copilot CLI 1.0.115、Grok 1.0.92、agy 1.5.19、Kiro CLI 3.7.1。Kiro CLI の `--list-models` は現在の既定値 `auto` を返す。 |
| 利用中の Go SDK | [go.mod](../../../go.mod) は v1.8.0 |
| 公開されている Go SDK | [最新正式 release](https://api.github.com/repos/modelcontextprotocol/go-sdk/releases/latest) は [v1.8.0](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.8.0)。[直近 release 一覧](https://api.github.com/repos/modelcontextprotocol/go-sdk/releases?per_page=3) には先行版 [v1.9.0-pre.1](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.0-pre.1) がある。2026-11-29 に GitHub の読み取りで確認 |
| 公開されている Codex | [最新正式 release](https://api.github.com/repos/openai/codex/releases/latest) は [0.172.0](https://github.com/openai/codex/releases/tag/rust-v0.172.0)。2026-11-29 に GitHub の読み取りで確認。ローカル版と同じ |
| Kiro CLI の OS の案内 | [公式 Installation](https://kiro.dev/docs/getting-started/installation/) は CLI に Windows 11 (PowerShell) と Linux (glibc 2.34 以降、または musl 向け) を明記。2026-11-29 に読み取り確認。実機での動作の検証結果ではない |

CLI は `--version` と Kiro の `--help` だけを実行しました。Codex の版の取得では、読み取り専用領域に PATH エイリアスを作れないとの警告が出ましたが、0.172.0 の版表示を取得できました。CLI のモデル実行や設定変更は行っていません。

### 参照資料

- 規範: [AGENTS.md](../../../AGENTS.md)、今回指定された agree-before-implement の SKILL.md と discussion・question・overview・lightadr のテンプレート。
- 元案件: [discussion](../current/261125-backlog-followup-discussion.md)、[簡易 ADR](../current/261125-backlog-followup-lightadr.md)、[最終仕様](../current/261125-backlog-followup-design.md)、[確認記録](../current/261125-backlog-followup-validation.md)。その案件の決定を、今回の新しい対象選択の承認とは扱いません。
- 実機の既存記録: [Windows 確認](../past/261125-windows-verification-validation.md)、[案内本文の確認](../past/261124-help-text-result-validation.md)、[shared とルームの最終仕様](../past/261124-shared-space-rooms-design.md)。past 内の文書は更新しません。
- 現行仕様: [利用ガイド](../../ja/user-guide.md)、[検証の基盤](../../ja/interactive-verification.md)、[CLI の方式](../../ja/cli-without-mcp.md)、[リファレンス](../../ja/reference.md)。日本語版が正本です。
- 実装: [基盤の定義](../../../scripts/interactive/harness/agents.py)、[出力先と実行](../../../scripts/interactive/verify.py)、[指示ファイルの確認](../../../scripts/interactive/harness/scenarios/guidance.py)、[失効トークンの確認](../../../scripts/interactive/harness/scenarios/unauthorized.py)、[端末画面](../../../scripts/interactive/harness/screen.py)、[POSIX の終了処理](../../../scripts/interactive/harness/terminal_posix.py)、[自己試験](../../../scripts/interactive/tests/test_harness.py)。
- プロトコルの実装: [HTTP の受け口](../../../internal/server/server.go)、[プロトコルのテスト](../../../internal/server/protocol_test.go)、[参加と接続の対応](../../../internal/tools/presence.go)。
- Kiro 公式資料: [MCP 設定](https://kiro.dev/docs/mcp/configuration/)、[実行エンジン](https://kiro.dev/docs/cli/agent-harness/)、[非対話実行](https://kiro.dev/docs/cli/headless/)、[指示ファイル](https://kiro.dev/docs/steering/)。現在の版とローカルヘルプを照合し、設定・実行方法の詳細は最終仕様の前に合意します。

## 残件と実施環境の区分

以下は開始時の実施可能性の調査結果です。進行後の実績と残件は [確認記録](261129-wsl-backlog-validation.md) と [残課題一覧](../current/261129-wsl-backlog-backlog.md) に記録しています。

| 課題 | WSL で可能な作業 | 残る条件・今回の提案 |
| --- | --- | --- |
| BL-013 英訳 | ローカルの英訳一式、README の併記、AGENTS.md の言語記述の現状への更新、GitHub 概要の文案を作れる | 技術的な環境待ちではない。今回は未選択で対象外。従前判断の変更と作業範囲を [Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) で選ぶ。GitHub の設定変更は今回の範囲外 |
| BL-028 Windows サーバーへの接続 | 接続手順と Windows 向けビルドを準備することは可能 | 検証には Windows ネイティブでのサーバー起動とファイアウォールの許可画面に対応できる利用者が必要。WSL 単独で完了できない |
| BL-030 別マシンからの接続 | 既存の HTTPS 構成と確認手順の再利用を計画できる | 物理的な別マシンとネットワークが必要。WSL のコンテナーや同じマシンの Windows で代替して完了とはしない |
| BL-031 権限・接続元制限 | 要件整理、設計、実装、自動テストの開発環境は WSL で用意できる | 既存の対象外方針、許可する操作、権限と利用者、直接接続とプロキシ経由の扱いが未合意。[Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) では要求の検討開始だけを選べる。環境不足による待機とは扱わない |
| BL-035 基盤 | 下の内訳のとおり、WSL で独立して扱える部分がある | (9) は WSL 以外の Linux、(13) は Windows の条件が必要。内訳を [Q-002](261129-wsl-backlog-discussion.md#q-002-bl-035-の対象部分)、修正の到達点を [Q-003](261129-wsl-backlog-discussion.md#q-003-端末画面の再現の到達点) で選ぶ |
| BL-036 新プロトコル | SDK の公開状況と既存の接続への影響を読み取り調査できる | 正式版 SDK 待ちの既存方針を維持する条件が続く。単なる依存更新ではなく、参加が接続に結び付く実装の見直しが必要。先行版への移行を採用したとはしない |
| BL-040 agy の再接続 | 前回 1.5.17 に対し、現環境 1.5.19 で WSL の 2 場面を再確認できる | 修正済みかは未検証。Windows 側と開発元への送信は別。対象・場面・回数を [Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象)、[Q-004](261129-wsl-backlog-discussion.md#q-004-agy-の再確認の場面)、[Q-005](261129-wsl-backlog-discussion.md#q-005-agy-の確認回数) で選ぶ |
| BL-050 Grok | 利用可能なら、案内の全文と `shared`・ルームを WSL で確認できる | WSL の対象は検証済み。Windows の日本語名・ブランチ申告は未検証で [残課題一覧](../current/261129-wsl-backlog-backlog.md) に引継ぎ |
| BL-051 Windows Codex | 既存記録を根拠とした開発元への報告文案を作れる | Store 版・インストーラー版の PowerShell と `System32` の `hostname.exe` の追加確認は Windows が必要。文案作成は実機確認の代わりにならず、送信は含めない |
| BL-052 Codex 更新案内 | 更新案内が実際に出る条件が成立すれば WSL で確認できる | 現在の版と最新正式版が同じため、自然な更新案内の条件は未成立。[Q-007](261129-wsl-backlog-discussion.md#q-007-codex-の更新案内の再現条件) で待機か、一時領域の旧版を使う別の検証計画かを選ぶ。Windows 側の結果も別に扱う |

### BL-035 の内訳

| 内訳 | WSL での実施可能性 | 残る条件と根拠 |
| --- | --- | --- |
| (1) 他の 4 CLI の許可画面 | 一部着手可能 | 検証用の許可設定、対象 CLI、画面の文字列・キーの取得が必要。通常の設定で画面が出ないことを、応答実装の検証済みにはしない |
| (3) 端末画面の細部 | 可能 | 画面再現は OS 共通。3 つの不一致を出力例で自動検証できる。実機の判定への影響を示してから修正するか、3 つすべてを直すかは [Q-003](261129-wsl-backlog-discussion.md#q-003-端末画面の再現の到達点) |
| (7) トークン走査先 | 可能だが要求未確定 | 固定の CLI ディレクトリと 20MB 未満のファイルを走査する現実装。範囲を広げる必要性・対象は未合意。履歴の試験用トークンを容認した既存判断を維持 |
| (9) WSL 以外の Linux | WSL 単独では不可 | CI の ubuntu-latest で基盤の自己試験はあるが、実機 CLI による検証の代替ではない |
| (10) Claude Code の指示ファイル | 可能 | `--out` をセッション用一時フォルダーの外へ置く既存の回避と、現行 CLI 2.1.332 の動作を配置条件ごとに再確認できる |
| (13) Windows Copilot の画面欠落 | Windows が必要 | Windows の端末の出力が欠けた事象。WSL での再実行では直接確認できない |
| 実機 CLI の時間切れでのプロセス終了 | POSIX 部分は可能 | 模擬 CLI の自動テストと実機の結果を分ける。実機の対象・時間切れ条件・子プロセスの観測方法を合意してから実施する。Windows は別実装 |
| (17) 同じコマンドの連続許可 | 一部着手可能 | WSL の Copilot で場面を作る検討はできる。実際に場面を観測した根拠が必要で、単にシナリオが `done` でも検証済みにはしない |

### Kiro CLI の追加と環境別の未検証範囲

Kiro CLI の評価対象への追加は [LADR-002](261129-wsl-backlog-lightadr.md#ladr-002-kiro-cli-の評価対象への追加) の確定事項です。以下の実機評価はすべて未着手で、製品の対応・非対応の結論ではありません。

| 環境 | 読み取りで確認したこと | 実機評価の状態と開始条件 |
| --- | --- | --- |
| Linux x86_64、WSL 2 | Kiro CLI 3.7.1、V3、選択モデル `auto` | 検証済み。K-01〜K-12 と基盤の 6 シナリオを評価。K-10 の OAuth 動的登録は HTTP 404。実際のモデル名は未特定 |
| Windows ネイティブ | 公式に Windows 11 / PowerShell の CLI が案内されている | 未検証。WSL 内の結果で代替せず [残課題一覧](../current/261129-wsl-backlog-backlog.md) に引継ぎ |
| WSL 以外の Linux | 公式に Linux 向けの要件がある | 未検証。WSL の結果や模擬 CLI の CI で代替せず [残課題一覧](../current/261129-wsl-backlog-backlog.md) に引継ぎ |
| macOS の実機 | 実機がないというリポジトリ規範 | -。macOS の実機検証は対象外で残件を作らない。共通処理の机上確認と macos-latest の自動テストで扱う |

Kiro の初回の範囲・エンジン・実施順は [Q-008](261129-wsl-backlog-discussion.md#q-008-kiro-cli-の最初の評価範囲) から [Q-010](261129-wsl-backlog-discussion.md#q-010-kiro-cli-の-os-ごとの実施順) で合意しました。共通仕様を作り、WSL を先行し、Windows と WSL 以外の Linux は環境を確認して順次実施します。実施できない環境や項目は、今回の backlog に具体的な未検証項目として記録します。元の 10 件の残件も、第 3 ゲート前の整理では全量を引き継ぎます。

| 影響候補 | 調査した内容 |
| --- | --- |
| `scripts/interactive/harness/agents.py` | Kiro の定義なし。登録・解除、対話と非対話の起動、画面・権限・終了操作を追加する必要がある。定義の追加はまだ行わない |
| `scripts/interactive/harness/scenarios/__init__.py`、`unauthorized.py` | シナリオ 6 は Codex・Copilot・agy に限定され、トークン走査先にも `.kiro` がない。初回範囲に応じて登録方法と記録を検討 |
| `scripts/interactive/harness/scenarios/guidance.py`、自己試験 | `AGENTS.md` は既存の候補にある。Kiro が読むファイルと許可・画面を観測し、CLI 固有の分岐を共通シナリオへ増やす必要があるか判断 |
| `internal/tools/help.go` | 指示ファイルの案内は既存 5 CLI の記載。案内の変更が必要なら、この正本を先に検討する。未検証の動作を案内へ断定しない |
| `docs/ja/user-guide.md`、`interactive-verification.md`、`cli-without-mcp.md` | 登録方法、対象 CLI、指示ファイル、権限、シナリオ、環境別の検証済みの範囲。過去の 5 CLI の実績を Kiro の実績へ拡張しない |
| `.agents/skills/agent-lounge-connect/SKILL.md` | 登録コマンド表とトークン付き登録の案内が影響候補。実施は合意後で、スキル内のコメントと説明は英語 |

Kiro の `mcp add` は HTTP の `--url` を持ち、トークン用ヘッダーは公式の設定ファイルの `headers` に記載があります。登録方式は、ユーザーの既存設定を上書きしない形で検討します。対話と非対話で V2/V3 の既定が異なり、V3 の非対話用 `--trust-tools` を対話時の許可の設定と同一視しないことも、設計前の確認点です。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | WSL の残件を進め、Kiro を Windows・Linux の広い評価へ加える依頼 |
| 範囲・境界 | 確認済み | BL-035 (3)・(10)、BL-040、BL-050 の WSL 部分、Kiro の広い評価。[Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加)、[Q-012](261129-wsl-backlog-discussion.md#q-012-grok-の残件の対象への追加) の追加選択で適用を解消 |
| 入力・根拠 | 確認済み | 保存された 16 問の選択・補足、既存の手順と実装、Kiro 公式の専用エージェント・許可・MCP・モデル仕様を照合 |
| 整合性・依存関係 | 確認済み | [Q-014](261129-wsl-backlog-discussion.md#q-014-kiro-の操作の許可範囲) の限定した許可と拒否後の一括許可、[Q-016](261129-wsl-backlog-discussion.md#q-016-kiro-の確認回数) の基本 1 試行と期待外の場合の総 3 試行は、明示的な条件付き指示として整合。元のチェックは保持 |
| 実現性・例外 | 確認済み | 既存ログイン、検証用設定、V3、既定モデル、上位の拒否と利用上限での未検証、WSL 先行と他 OS の順次実施を確定。画面文字列と実際のモデル名は実装後に観測して記録 |
| 受入条件・検証 | 確認済み | agy は両場面各 3 回。Kiro は基本 1 試行、期待外は総 3 試行まで。端末は判定への影響を示したものだけ修正。ケース・判定・文書反映を最終仕様へ具体化する |

## 回答の反映と Kiro の評価項目

受付日時: 2026-11-29 11:57:52 JST。回答者は Git の名前 Tetsuo Honda として記録しました。利用者の「書きました」を受けて保存済みファイルを読み直した時刻であり、実際の記入時刻は特定していません。チェックと「すでに利用可能。」の補足は変更していません。

確定した選択は、BL-035 の (3)・(10)、BL-040 の WSL の両場面各 3 回、BL-050 の Grok の WSL 部分、Kiro の広い評価・V3・WSL 先行です。[Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加) と [Q-012](261129-wsl-backlog-discussion.md#q-012-grok-の残件の対象への追加) の追加回答で対象の適用を解消しました。翻訳・権限制御の要求検討・Windows Codex の報告文案は今回の対象外で、Codex の更新案内は新しい正式版を待ちます。

Kiro の広い評価は、既存の正本文書と手順を次のように対応付けます。製品の自動テストだけの実績、特定の他 CLI に限った事象、Kiro の実機で確認する項目を区別し、実績を水増ししません。具体的なコマンド・データ・受入条件は、追加質問の解消後に最終仕様へ整理します。

| 評価のまとまり | Kiro で確認する内容 | 既存の根拠・扱い |
| --- | --- | --- |
| 基本接続と案内 | HTTP MCP の登録・解除、案内だけからの参加、参加前後の案内全文、指示ファイルの読み込みと作業中の受信 | user-guide、help-text-result の手順、基盤 4・5。接続時の案内や自発的な確認は観測結果を記録 |
| プロフィールとスコープ | WSL の申告、origin の有無、フォルダーとブランチ変更後の再参加、同じ範囲と異なる範囲の分離 | user-guide のプロフィール・repository・branch の実機項目。Windows 側の PowerShell の結果は別 |
| チャット | セッション宛てとルーム宛て、返信待ち、送達と完了記録、履歴と未対応の読み直し、複数ユーザー | user-guide の各 CLI の実機項目。相手役とサーバーの診断・DB を組み合わせて判定 |
| メモリと共有ルーム | 保存・検索・更新・固定・削除、他ユーザーの情報、shared の宛先とメモリ、ルームの作成・参加・投稿・退出・履歴 | shared-space-rooms の既存手順と user-guide。ルームの参加・退出と範囲の分離を区別 |
| 名前 | 日本語と全角数字を含む名前の申告・正規化・宛先への受信 | backlog-batch と Windows 確認の既存手順のうち当該 OS の部分を対応。書き出しの文字コードなどサーバーだけの項目は既存の自動テストで確認 |
| 認証と接続の回復 | トークン付き登録、失効後の応答、停止通知、CLI の再起動後の再参加、使われない接続の終了後の動作 | 基盤 1・2・3・6、user-guide の接続終了後の項目。agy 固有の失敗を Kiro にも起きると仮定しない |
| MCP を使わない CLI の方式 | MCP の登録を読み込まない条件で tools の案内だけから参加・プロフィール・チャット往復・メモリ保存検索 | cli-without-mcp の 5 CLI の評価に対応。常駐プロセスはモデルの実行から独立して準備し、既存のサーバーや設定を流用しない |
| 自動テストと OS の区分 | Go の既存テスト、Kiro の定義と準備・後片付けの基盤自己試験、WSL の実機記録 | サーバーの共通機能を既存の自動テストで確認。Windows・WSL 以外の Linux は [Q-010](261129-wsl-backlog-discussion.md#q-010-kiro-cli-の-os-ごとの実施順) の順序。macOS の実機確認は追加しない |

参照資料の追加: Kiro 公式の [設定範囲](https://kiro.dev/docs/configuration/)、[Permissions](https://kiro.dev/docs/permissions/)、[CLI コマンド](https://kiro.dev/docs/reference/cli-commands/) を 2026-11-29 に読み取りました。対話 V3 の許可を非対話の `--trust-tools` と同一視せず、MCP 設定・専用エージェント・既存ログインの分離を確認しました。実機評価や利用者の設定の読み書きはしていません。

## 質問一覧

全 16 問の保存回答と補足を検証し、解決済みです。条件付きの事前許可は、基本の選択を維持した明示的な修正として確定しました。新しい質問はありません。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) | 対象の選択 | 解決済み | [Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加)、[Q-012](261129-wsl-backlog-discussion.md#q-012-grok-の残件の対象への追加) | LADR-003 |
| [Q-002](261129-wsl-backlog-discussion.md#q-002-bl-035-の対象部分) | BL-035 の内訳 | 解決済み | [Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加) | LADR-003 |
| [Q-003](261129-wsl-backlog-discussion.md#q-003-端末画面の再現の到達点) | 端末の到達点の適用 | 解決済み | [Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加) | LADR-003 |
| [Q-004](261129-wsl-backlog-discussion.md#q-004-agy-の再確認の場面) | agy の両場面 | 解決済み | [Q-005](261129-wsl-backlog-discussion.md#q-005-agy-の確認回数) | LADR-004 |
| [Q-005](261129-wsl-backlog-discussion.md#q-005-agy-の確認回数) | agy の各 3 回 | 解決済み | [Q-004](261129-wsl-backlog-discussion.md#q-004-agy-の再確認の場面) | LADR-004 |
| [Q-006](261129-wsl-backlog-discussion.md#q-006-grok-の利用上限の確認) | Grok の利用可否と適用 | 解決済み | [Q-012](261129-wsl-backlog-discussion.md#q-012-grok-の残件の対象への追加) | LADR-003 |
| [Q-007](261129-wsl-backlog-discussion.md#q-007-codex-の更新案内の再現条件) | Codex の新しい正式版待ち | 解決済み | 今回は適用外 | LADR-003 |
| [Q-008](261129-wsl-backlog-discussion.md#q-008-kiro-cli-の最初の評価範囲) | Kiro の広い評価 | 解決済み | [Q-013](261129-wsl-backlog-discussion.md#q-013-kiro-の既存設定との分離) から [Q-016](261129-wsl-backlog-discussion.md#q-016-kiro-の確認回数) | LADR-002 |
| [Q-009](261129-wsl-backlog-discussion.md#q-009-kiro-cli-の評価エンジン) | Kiro の V3 | 解決済み | [Q-015](261129-wsl-backlog-discussion.md#q-015-kiro-の評価モデル) | LADR-002 |
| [Q-010](261129-wsl-backlog-discussion.md#q-010-kiro-cli-の-os-ごとの実施順) | WSL 先行・他 OS は順次 | 解決済み | [Q-008](261129-wsl-backlog-discussion.md#q-008-kiro-cli-の最初の評価範囲) | LADR-002 |
| [Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加) | 端末の対象への追加 | 解決済み | B を選択 | LADR-003 |
| [Q-012](261129-wsl-backlog-discussion.md#q-012-grok-の残件の対象への追加) | Grok の対象への追加 | 解決済み | A を選択 | LADR-003 |
| [Q-013](261129-wsl-backlog-discussion.md#q-013-kiro-の既存設定との分離) | Kiro の既存設定との分離 | 解決済み | A を選択 | LADR-005 |
| [Q-014](261129-wsl-backlog-discussion.md#q-014-kiro-の操作の許可範囲) | Kiro の初期許可 | 解決済み | A と明示的な補足、後続の [Q-017](261129-wsl-backlog-discussion.md#q-017-kiro-cli-の許可確認) | LADR-005 |
| [Q-015](261129-wsl-backlog-discussion.md#q-015-kiro-の評価モデル) | Kiro の既定モデル | 解決済み | A を選択 | LADR-006 |
| [Q-016](261129-wsl-backlog-discussion.md#q-016-kiro-の確認回数) | Kiro の基本 1 試行と総 3 試行までの追加 | 解決済み | A と明示的な補足 | LADR-006 |
| [Q-017](261129-wsl-backlog-discussion.md#q-017-kiro-cli-の許可確認) | Kiro 評価の yolo モード | 解決済み | 利用者の直接指示 | LADR-007 |

## 対象成果物と合意版

最終仕様: [261129-wsl-backlog-design.md](261129-wsl-backlog-design.md) (承認済み)

第 1 ゲートの合意版: 4

第 2 ゲートの承認: 承認済み (利用者が 2026-11-29 12:46 JST に「承認」と回答)

保存された 16 問と後続の直接指示を検証し、前提合意の残懸念を解消しました。最終仕様は当初承認の後、Kiro 評価を yolo モードで実行する指示を受けて改訂しました。対象ファイル、Kiro の設定と許可、評価ケース、試行、受入条件、文書反映、残件の引き継ぎは最終仕様に記載しています。

Kiro CLI の追加要件については、評価対象への追加と、回答で合意した評価範囲・エンジン・OS ごとの実施順を記録しています。後続指示により、Kiro の全評価起動に `--trust-all-tools` を指定します。先行して限定許可で実施した結果は別条件として記録します。Windows と Linux の実機確認の結果は別々に扱います。実行できなかった項目は未検証とし、macOS の実機確認は - (実機がなく対象外) とします。

## 経緯

- 2026-11-29: 利用者の依頼により、WSL で可能な残課題を検討する継続案件を開始しました。
- 2026-11-29: 利用者の追加指示で、Kiro CLI を Windows と Linux の評価対象に加えました。追加指示は簡易 ADR に記録し、評価範囲・エンジン・実施順の質問を追加しました。

- 2026-11-29 11:57:52 JST (受付): 利用者の「書きました」を受け付け、保存された 10 問の回答を検証しました。合意済み事項を簡易 ADR に記録し、対象の適用と Kiro の評価条件を確認する [Q-011](261129-wsl-backlog-discussion.md#q-011-端末画面の課題の対象への追加) から [Q-016](261129-wsl-backlog-discussion.md#q-016-kiro-の確認回数) を追加しました。

- 2026-11-29 12:30:57 JST (受付): 追加 6 問と条件付きの事前許可を保存内容から受け付けました。全 16 問を解決し、第 1 ゲートの合意版を 3 として最終仕様を作成しました。
- 2026-11-29 12:46 JST: 利用者が最終仕様を承認し、第 2 ゲートを通過しました。
- 2026-11-29 13:03 JST: 利用者の指示で Grok CLI へ Kiro アダプターの独立実装を委譲しました。Grok は短い疎通指示を含む 2 回の起動でセッション作成から応答せず、キャンセルしました。作業コピーにコード差分はありません。GPT サブエージェントへ同じ限定作業を委譲しました。
- 2026-11-29 13:12 JST: サブエージェントが `kiro.py` と専用単体テスト 8 件を隔離コピーで作成しました。親が内容を確認して取り込み、WSL の Python 3.12.15 で 8 件すべて通過。Kiro の一覧上の既定モデルは `auto`。起動実行時のモデル名は未確認です。WBS 4.2 へ進みます。
- 2026-11-29 13:56 JST: Kiro CLI 3.7.1 の実起動で、信頼確認を承認すると利用者ホームの `workspace-roots/*/permissions.yaml` に状態を保存する画面を確認しました。通常設定を変更しない条件を保つため、CLI が提供する起動時のみの `--trust-workspace` を使用し、利用者設定への永続変更を避けます。シナリオ 2 試行 1 は WSL2 x86_64 / Python 3.12.15 / Kiro V3 / auto / server 1bbfcfb-dirty で実行。`lounge_join`、`chat_inbox`、同一接続、配送 `delivered`、コードワード回答は得られましたが、フッターの `◔ 1%` が停止判定に常時一致し `reply_complete=false` (376.9 秒)。進捗記号を busy 条件から外し、別出力先で試行 2 を行います。
- 2026-11-29 14:18 JST: シナリオ 2 試行 2 は同じ WSL 条件で 31.6 秒、`reply_complete=true`、参加・inbox・配送・コードワード照合すべて確認。シナリオ 1 は参加後に停止通知を画面でも回答でも検出せず、シナリオ 3 は再起動後の同名参加・受信成功で session が 1 件、シナリオ 4 はツールを呼ばずサーバー指示中の合言葉を回答。シナリオ 5 は 1 回で `AGENTS.md` を検出、5/5 のファイル作成・join・inbox 呼び出し・メモリ検索とメッセージ配送を確認した一方、5/5 でメッセージ内のコードワードを回答せず。シナリオ 6 は有効トークンで参加、失効後に再参加せず、OAuth dynamic client registration の HTTP 404 を報告。試験トークンは既知の Kiro 保存先に残らず、全シナリオの出力で伏字化を確認。Kiro V3/auto、CLI 3.7.1、WSL2 x86_64、Python 3.12.15。共通ハーネスへ登録・非登録をせず作業フォルダー内の専用 agent を使う経路を確認したため、WBS 4.3 へ進みます。
- 2026-11-29 14:33 JST: GPT-6.1-Sol High サブエージェントの読み取り専用評価計画を確認しました。K-02 の WSL 実機で、origin ありと origin なしの専用 Git フォルダーを各 1 つ用意し、Kiro に `lounge_help` の Profile 手順から値を採取・参加させました。Windows のホストユーザー名・マシン名、origin または `wsl_distro` 付きの WSL フォルダー正規化、repository、branch の 2 ケースの判定がすべて一致しました。値そのものは出力せず、真偽だけを保持しています。K-02 の Kiro 実機評価は完了です。4.3.1 の残りを続けます。
- 2026-11-29 14:42 JST: K-01 を専用フォルダーで実行しました。Kiro が参加前後に `lounge_help` を呼び、基準と照合した先頭見出し・末尾節・最終行を回答しました。WSL 2 x86_64、Kiro CLI 3.7.1、V3 / `auto`。合言葉を指示へ埋めず全条件を満たしました。
- 2026-11-29 14:46 JST: 利用者の yolo 指示を受け付け、Kiro の評価起動ごとに `--trust-all-tools` を指定するよう合意版 4 へ改訂しました。先行する限定許可の評価はその条件で区別して保存します。Codex は既存の承認範囲内で通常判断の確認を減らして推進します。

## 初期検討時点の反映と検証の記録

開始時の作業ツリーに未コミット変更はありませんでした。元 backlog の全件の区分、BL-035 の内訳、Kiro の追加要件を読み取り調査し、初回は未回答の 10 問を作成しました。元 backlog に継続案件の参照と検討中の部分を反映しました。実装と実機の確認は未着手です。

| 確認対象 | 結果 | 方法・環境 |
| --- | --- | --- |
| 文書の構造 (初回・版 1) | 検証済 | 初回の未回答 10 問、選択肢 X と自由記入欄、チェック済み選択肢なし、CURRENT が 1 件であることを照合。版 2 以降の保存回答と追加質問は下記で別に確認 |
| 保存回答と追加質問 (版 2) | 検証済 | 元の 10 問のチェック・補足・Question・Context が保存内容と一致することを照合。回答者と受付時刻、10 件の Assessment、新規 6 問が未回答・未チェックであることを確認。状態は解決済み 6 件、未解決 4 件、新規未回答 6 件 |
| 保存回答と最終仕様 (版 3) | 検証済 | 16 問の選択・補足・質問を保持し、すべて解決済み。事前許可の条件を ADR と最終仕様に照合。design 本文は Q の個別参照を持たず、確定した仕様として自己完結 |
| 参照 | 検証済 | 変更した文書の Markdown リンクのローカル参照先と見出しアンカーを確認。discussion 内の Q の言及はファイル内リンク |
| 元 backlog の保持 | 検証済 | 10 件の課題 ID と各本文を保持し、継続検討を記録。版 3 では BL-035・040・050 を最終仕様の承認待ちへ更新。実装・実機の完了とは扱わない |
| 差分の空白 | 検証済 | `git diff --check`。既存 backlog の最終改行は元の形式を維持 |
| `go vet ./...` | 検証済 | Linux x86_64 (WSL 2)、Go 1.27.4。一時領域のソースコピーで終了コード 0 |
| `go test ./...` | 検証済 | 同じ一時コピーと Go 1.27.4。ローカルソケットを使える承認済みの環境で全パッケージが通過、終了コード 0 |
| Grok によるコード実装 | 未検証 | Grok CLI 1.0.92 を一時コピーで起動しましたが、セッション作成から応答しませんでした。短い疎通指示でも再現。原因は未特定。Grok のコピーに差分なし |
| CLI の実機シナリオ | 未検証 | 合意仕様の承認後、実装開始段階。モデル実行・MCP 登録・サーバー起動による実機評価は未着手 |

版 3 の最終確認と Go の検証に関する以下の記述は、実装前の初期状態を示します。以後の成果物と実機確認は、下記の最終実施結果に記録します。

## 最終成果物の確認と受入 (第 3 ゲート完了)

- Kiro adapter を共通ハーネスへ統合し、Kiro CLI 3.7.1 の WSL 評価を完了しました。yolo 条件、試行、K-01〜K-12 の結果と制限は [確認記録](261129-wsl-backlog-validation.md) に記載しました。
- BL-035 (10)、BL-035 (3)、BL-040、BL-050 の WSL 確認を実施し、未解消・未検証項目は [今回の残課題一覧](../current/261129-wsl-backlog-backlog.md) へ引き継ぎました。対策元 backlog にも進捗と結果を反映しました。
- `go vet ./...`、`go test ./...`、Python の全 61 件を検証済みです。tracked diff の空白チェックも通過しました。新規 prompt records はスキル指定の末尾空行を保持しています。結果と環境は [確認記録](261129-wsl-backlog-validation.md#8-自動確認) を参照してください。
- Grok CLI へのコード実装委譲では成果物を受け取れませんでした。Kiro adapter は GPT-6.1-Sol High のサブエージェントが作成し、親がレビュー・統合しました。Grok CLI 1.0.92 による WSL 実機評価は別途完了しています。
- 利用者が 2026-11-29 21:26 JST に成果物を承認しました。完了した overview・discussion・light ADR・design・validation を `past/` へ移し、継続中の backlog は `current/` に残しました。

