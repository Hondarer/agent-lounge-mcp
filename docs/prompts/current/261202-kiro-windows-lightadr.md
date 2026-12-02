<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-02 08:35:00 JST
最終更新エージェント: kiro / セッション ID: sess_811ddca2-8405-4d38-9049-f7f11217aa22
稼働 OS: Windows
上流文書: `261202-kiro-windows-overview.md` (全体管理文書)、`261202-kiro-windows-discussion.md` (検討用 Markdown)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。
-->

# 261202 Windows で進める残課題 簡易 ADR

ファイル名: `261202-kiro-windows-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-対象課題) | 対象課題 | 2026-12-02 | [Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択) |
| [LADR-002](#ladr-002-windows-実機操作の承認) | Windows 実機操作の承認 | 2026-12-02 | [Q-002](261202-kiro-windows-discussion.md#q-002-windows-実機操作の承認) |
| [LADR-003](#ladr-003-kiro-cli-の評価範囲) | Kiro CLI の評価範囲 | 2026-12-02 | [Q-003](261202-kiro-windows-discussion.md#q-003-kiro-cli-の評価範囲) |
| [LADR-004](#ladr-004-許可画面と時間切れの対象-cli) | 許可画面と時間切れの対象 CLI | 2026-12-02 | [Q-004](261202-kiro-windows-discussion.md#q-004-許可画面と時間切れの対象-cli) |
| [LADR-005](#ladr-005-agy-の再確認) | agy の再確認 | 2026-12-02 | [Q-005](261202-kiro-windows-discussion.md#q-005-agy-の確認に使う版)、[Q-006](261202-kiro-windows-discussion.md#q-006-agy-の試行回数) |
| [LADR-006](#ladr-006-bl-053-の対応) | BL-053 の対応 | 2026-12-02 | [Q-007](261202-kiro-windows-discussion.md#q-007-bl-053-の対応方針) |

## LADR-001 対象課題

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

残課題一覧のうち、Windows 11 のネイティブ環境のこの機械で、外部への送信なしに進められる課題から、消化する課題を選ぶ必要があった。

### 得られた事実

- この機械には Go 1.27.4、Python 3.14.3、pywinpty 3.1.2 があり、Kiro CLI 3.7.1 はログイン済み。Claude Code 2.1.333、Codex 0.172.0、Copilot CLI 1.0.115、Grok 1.0.92、agy 1.5.18 が導入済み (読み取り確認)。
- 基盤 (`scripts/interactive/`) は Windows 用の端末の実装 (`terminal_windows.py`) を持つ。

### 決定

この案件で扱う課題は次のとおり。

- Kiro CLI Windows の評価
- BL-035 (1) の Windows での許可画面の観測と、実機 CLI の時間切れの確認
- BL-040 の Windows での再確認
- BL-050 (3) の Grok の Windows 確認 (利用上限に当たった場合は、`../past/261125-windows-verification-lightadr.md` の LADR-004 に従い未検証のまま記録する)
- BL-051 (3) の `System32` の `hostname.exe` の確認
- BL-053 の対処

BL-028 は対象外 (利用者が許可画面を操作する必要がある)。BL-013、BL-030、BL-031、BL-036、BL-051 (1)・(2)、BL-052、Kiro CLI native Linux も対象外とし、元の状態のまま残す。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-001](261202-kiro-windows-discussion.md#q-001-対象課題の選択) | A、B、C、D、E、F | なし | 新規に決定 |

## LADR-002 Windows 実機操作の承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

対策元の残課題一覧の再開手順は、利用者の承認なしに Windows 実機操作へ進まないことを求めている。

### 得られた事実

- 基盤は、確かめる前に各 CLI へ `agent-lounge` を登録し、終わると解除する。同名の登録がある CLI は、登録を変えずに飛ばす (`docs/ja/interactive-verification.md`)。

### 決定

次の操作を承認する。

- 検証用のサーバーを Go でビルドし、`127.0.0.1` で起動して終了する。
- 各 CLI を疑似端末の中で、確認用の一時フォルダーから起動する。
- 各 CLI への `agent-lounge` の一時的な登録と解除を行う。
- 各 CLI のモデルの利用量を使う。
- 確認用のトークンを、一時フォルダーとテスト用のデータベースにだけ作り、確認の後に削除する。

次の操作は承認に含めない。

- ファイアウォールの設定。
- `PATH` の恒久的な変更 (BL-051 (3) の確認は、プロセスごとの `PATH` だけを変える)。
- 外部への送信。

CLI の更新は [LADR-005](#ladr-005-agy-の再確認) だけで承認する。リポジトリのファイルの変更は、最終仕様の承認の後に、最終仕様に書いた範囲だけで行う。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-002](261202-kiro-windows-discussion.md#q-002-windows-実機操作の承認) | A: 上記の操作を承認する | なし | 新規に決定 |

## LADR-003 Kiro CLI の評価範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

Windows の Kiro CLI の評価に含める範囲を決める必要があった。WSL の評価は、基盤の 6 シナリオと K-01〜K-12 を実施した。

### 得られた事実

- K-01〜K-12 の定義は `../past/261129-wsl-backlog-design.md` にある。WSL の評価では K-10 の OAuth 動的クライアント登録が HTTP 404 だった。

### 決定

基盤の 6 シナリオと K-01〜K-12 の全項目を、Windows 11 / PowerShell で評価し、WSL の記録と分けて記録する。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-003](261202-kiro-windows-discussion.md#q-003-kiro-cli-の評価範囲) | A: 基盤の 6 シナリオと K-01〜K-12 の全項目 | なし | 新規に決定 |

## LADR-004 許可画面と時間切れの対象 CLI

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

Windows で、許可画面の観測と実機 CLI の時間切れの確認を行う CLI を決める必要があった。

### 得られた事実

- WSL の確認は、Claude Code、Codex、Grok、agy の許可画面を観測し、6 つの CLI の時間切れを確認した (`../past/261202-kiro-backlog-validation.md` の 3 章と 6 章)。

### 決定

許可画面は Claude Code、Codex、Grok、agy で観測する。時間切れは Claude Code、Codex、Copilot CLI、Grok、agy、Kiro CLI の 6 つで確認する。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-004](261202-kiro-windows-discussion.md#q-004-許可画面と時間切れの対象-cli) | A: 許可画面は 4 つの CLI、時間切れは 6 つの CLI | なし | 新規に決定 |

## LADR-005 agy の再確認

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

BL-040 の Windows での確認に使う agy の版と、試行回数を決める必要があった。

### 得られた事実

- この機械の agy は 1.5.18。前回の WSL の確認は 1.5.21。
- 過去の確認は、閉じられた接続の後とサーバーの再起動後の 2 場面を、各 3 回行った。

### 決定

agy を最新版に更新してから、Windows で確認する。閉じられた接続の後とサーバーの再起動後の各場面を 3 回ずつ行う。更新の方法が確認できない場合や、更新が失敗した場合は、作業を止めて利用者に確認する。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-005](261202-kiro-windows-discussion.md#q-005-agy-の確認に使う版) | B: agy を最新版に更新してから確認する (推奨は A) | なし | 新規に決定 |
| 2026-12-02 08:30 | [Q-006](261202-kiro-windows-discussion.md#q-006-agy-の試行回数) | A: 各場面 3 回 | なし | 試行回数を決定 |

## LADR-006 BL-053 の対応

決定者: Tetsuo Honda  
最終更新日: 2026-12-02

### 背景と課題

基盤の Codex の定義は、サーバーを登録していない状態では起動しない起動引数を含む。BL-053 をコードで直すか、残すかを決める必要があった。

### 得られた事実

- Codex 0.172.0 は、サーバー未登録で `-c mcp_servers.agent-lounge.default_tools_approval_mode=approve` だけを渡すと `invalid transport in mcp_servers.agent-lounge` で起動しない (`../past/261202-kiro-backlog-validation.md` の 6.1)。

### 決定

基盤の Agent に、サーバー未登録の起動では承認設定の引数を除く仕組みを足し、自己試験を追加して BL-053 を解消する。変更範囲は `scripts/interactive/harness/agents.py` と `scripts/interactive/tests/`。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-02 08:30 | [Q-007](261202-kiro-windows-discussion.md#q-007-bl-053-の対応方針) | A: 基盤を直し、BL-053 を解消する (推奨は B) | なし | 新規に決定 |
