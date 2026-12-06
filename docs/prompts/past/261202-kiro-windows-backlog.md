<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-06 12:57:11 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ
稼働 OS: Linux (WSL)
上流文書: `261202-kiro-windows-overview.md`、`261202-kiro-windows-design.md`、`261202-kiro-windows-validation.md`、`261202-kiro-backlog-backlog.md` (元の全課題。この文書へ転記済み)
関連記録: `261202-kiro-windows-discussion.md`、`261202-kiro-windows-lightadr.md`
下流文書: 並行案件 `windows-joint-backlog` の `../current/261205-windows-joint-backlog-backlog.md` (残課題一覧。この文書の未対処の項目の転記先)。未作成の場合や、削除されている場合があります。
再開手順: 元課題 ID とこの記録の結果を保ち、次の作業では対象と条件を agree-before-implement で定めてください。利用者の承認なしに、外部送信・実機操作・未合意の機能実装へ進まないでください。
-->

# 261202 Windows で進める残課題 残課題一覧

ファイル名: `261202-kiro-windows-backlog.md`

## 案件の識別

案件名: `kiro-windows` (Windows で進める残課題)  
作成日: `2026-12-03`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に判明したが今回は対策しなかった残課題を記録します。各項目は、チケット管理システムへの起票にそのまま利用できる詳細度で記載します。

残課題は、案件ごとに全量を引き継ぎます (利用者の指示)。この文書は、`261202-kiro-backlog-backlog.md` の 13 件のうち、この案件で解消しなかった 10 件を同じ課題 ID で転記し、この案件で判明した BL-054 を加えて作成しました。

案件 `kiro-windows` で解消し、転記しなかった項目は次のとおりです (確認記録 `261202-kiro-windows-validation.md`)。

- BL-050: (3) の Grok の Windows の日本語名の正規化と PowerShell のブランチの申告を、Grok 1.0.98 で確認しました ((1) と (2) は WSL で確認済み)。
- BL-053: サーバーを登録しない起動 (`Agent(registered=False)`) で、Codex の承認設定の引数を除く仕組み (`Definition.server_args`) を加えました。
- Kiro CLI Windows: Kiro CLI 3.8.1 で、基盤の 6 シナリオと K-01〜K-12 を Windows 11 で評価しました。K-10 の OAuth の動的クライアント登録の HTTP 404 は、WSL と同じ Kiro CLI の動作として、文書の検証済みの範囲に「制限あり」で記載しています。

同じ対策元 `261202-kiro-backlog-backlog.md` から、案件 `windows-joint-backlog` が並行して進められました。2 つの案件の記録の統合で、この文書の 11 件は、すべて案件 `windows-joint-backlog` で解消したか、その残課題一覧 `../current/261205-windows-joint-backlog-backlog.md` へ転記しました (2026-12-06)。解消したのは BL-028、BL-036、BL-052 と、BL-040 のこの製品での影響 (新しい方式で解消) です。BL-013、BL-030、BL-031、BL-035、BL-040 の報告の送信、BL-051、Kiro CLI native Linux は、同じ課題 ID の項目に、この案件での検討を加えました。BL-054 は、同じ課題 ID で転記しました。BL-035 (1) の Windows の Grok の許可の画面は、この案件の結果 (確認記録の 5 章) で解消済みとして、転記先の残りから除いています。

優先度は、Claude Code の提案です。利用者の評価は受けていません。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-013 | 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要) | 過去 backlog からの転記 | 中 | 未着手 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-028 | Windows の側で起動したサーバーへの、WSL からの接続 | 過去 backlog からの転記 | 低 | 未着手 / 解消 (案件 windows-joint-backlog) |
| BL-030 | 未検証の構成 (物理的に別のマシンからの接続) | 過去 backlog からの転記 | 中 | 未着手 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-031 | トークンの運用の機能 (権限の区分、接続元の制限) | 過去 backlog からの転記 | 中 | 未着手 (対象外と決定) / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-035 | 検証の基盤の残り (他の CLI の許可の画面、画面の再現の細部、WSL ではない Linux ほか) | 過去 backlog からの転記 | 低 | 一部対応。(1) は WSL と Windows で完了、時間切れは WSL と Windows で完了。残る範囲は下の項目に記載 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み (Windows の Grok の許可の画面は、この案件で解消済みとして除外) |
| BL-036 | MCP のプロトコルの版 2026-07-28 への対応 | 過去 backlog からの転記 | 中 | 一部対応。SDK の正式対応を待つ / 解消 (案件 windows-joint-backlog) |
| BL-040 | agy が、閉じられた MCP の接続の後に、ツールを呼べなくなる | 過去 backlog からの転記 | 中 | agy 1.5.22 の Windows では再現せず。WSL の 1.5.22 は未確認 / 解消 (案件 windows-joint-backlog。新しい方式でこの製品での影響を解消)。開発元への報告の送信は `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-051 | Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告、インストーラー版での確認) | 過去 backlog からの転記 | 低 | (3) は完了。(1)、(2) は未着手 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-052 | 検証の基盤の、Codex の更新の確認を切る設定の実機確認 | 過去 backlog からの転記 | 低 | 未着手 (新しい正式版が出るまで待機) / 解消 (案件 windows-joint-backlog) |
| Kiro CLI native Linux | WSL 以外の Linux での Kiro CLI の評価 | 過去 backlog からの転記 | 中 | 未検証 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |
| BL-054 | 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある | 今回の案件で追加 | 低 (基盤だけ) | 新規 / `../current/261205-windows-joint-backlog-backlog.md` へ転記済み |

## BL-013 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要)

### 概要と問題点

- **現状の事象**: 利用者向けの文書は `docs/ja/` だけで、英訳を置く `docs/en/` がありません。`README.md` と `docs/README.md` は日本語だけです。GitHub の概要 (About 欄の説明文) も日本語です。文書の構成と `AGENTS.md` の規範は、`docs/ja/` を正本、`docs/en/` を英訳とする前提で作ってあります。
- **本来あるべき姿**: `docs/en/` に `docs/ja/` の英訳があり、`README.md` と `docs/README.md` は英語、日本語の順に併記され、GitHub の概要は英語です。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り (Q-013 の補足、Q-019 の補足、Q-020)。
- **今回の見送り理由**: 英語版は、ある程度検証が進んでから、まとめて作成するという利用者の判断のためです。
- **継続作業での経緯と対処**: `261117-chat-connectivity-backlog.md` の同じ課題 ID から転記しました。この案件 (`chat-autonomy`) では対策しません (検討用 Markdown の Q-001)。`261117-chat-autonomy-backlog.md` の同じ課題 ID から、案件 `repository-space` の残課題一覧 (この文書) へ転記しました (2026-11-17)。 この案件 (`repository-space`) では対策しません (検討用 Markdown の Q-001)。 `261117-repository-space-backlog.md` の同じ課題 ID から、案件 `multi-user-access` の残課題一覧 (この文書) へ転記しました (2026-11-17)。 `261117-multi-user-access-backlog.md` の同じ課題 ID から、案件 `chat-completion` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-chat-completion-backlog.md` の同じ課題 ID から、案件 `memory` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-memory-backlog.md` の同じ課題 ID から、案件 `interactive-verification` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-interactive-verification-backlog.md` の同じ課題 ID から、案件 `connection-guidance` の残課題一覧 (この文書) へ転記しました (2026-11-19)。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 この案件では、扱いません (簡易 ADR の LADR-002)。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で回答を受け付けました (2026-11-29)。[Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) では翻訳を選ばなかったため、今回は対象外として未着手のまま保持します。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、対象に選ばれなかったため、未着手のまま保持します (検討用 Markdown の Q-002、簡易 ADR の LADR-002)。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、対象に選ばれなかったため (簡易 ADR の LADR-001)、未着手のまま保持します。

### 影響範囲とリスク

- **影響対象**: `docs/en/` (新規)、`README.md`、`docs/README.md`、`AGENTS.md` の「Languages」の節、GitHub のリポジトリの設定。
- **放置した場合のリスク**: 日本語を読まない利用者が、使い方を把握できません。英訳の作成が遅れるほど、訳す量が増えます。

### 推奨される対応策

- **恒久対応案**: `docs/ja/reference.md` と `docs/ja/user-guide.md` を訳して `docs/en/` に置き、`README.md` と `docs/README.md` を併記にします。あわせて、`AGENTS.md` の「`docs/en/` はまだ存在しない」という記述を更新します。GitHub の概要は、文面の承認を受けた後、Claude Code が `gh repo edit --description` で設定します (Q-017)。
- **参考情報**: Q-013、Q-017、Q-019、Q-020。

## BL-028 Windows の側で起動したサーバーへの、WSL からの接続

### 概要と問題点

- **現状の事象**: Windows の側で起動したサーバーに、WSL の側のエージェントから接続する構成 (元の (3)) を、確かめていません。Windows のファイアウォールが、新しい実行ファイルの受信を、許可の画面で利用者が許可するまで止めるため、利用者が画面を見られる時に確かめる必要があります。
- **本来あるべき姿**: 利用ガイドの「検証済みの範囲」で、この構成が検証済みになります。

### 経緯と見送り理由

- **摘出契機**: Windows の側の Claude Code のセッションとの確認 (利用者の指示で、最終仕様の到達点 5 を検証に変更) で判明しました。
- **今回の見送り理由**: スコープ外。Ctrl+C のキー操作と対話の画面は、非対話の実行では確認できません。Windows の側には Go がなく、サーバーは WSL の側で起動しました。
- **継続作業での経緯と対処**: `261117-repository-space-backlog.md` の同じ課題 ID から、案件 `multi-user-access` の残課題一覧 (この文書) へ転記しました (2026-11-17)。 `261117-multi-user-access-backlog.md` の同じ課題 ID から、案件 `chat-completion` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 この案件では、(6) を追加しました。今回の変更は OS によって変わる部分を含まないため、Windows の側での確認を省きました (検討用 Markdown `261118-chat-completion-discussion.md` の Q-015)。 `261118-chat-completion-backlog.md` の同じ課題 ID から、案件 `memory` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 この案件でも、Windows の側での確認を省きます (Q-024)。メモリのツールと管理コマンドを、未検証の項目に加えます。 (7) を追加しました。 `261118-memory-backlog.md` の同じ課題 ID から、案件 `interactive-verification` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-interactive-verification-backlog.md` の同じ課題 ID から、案件 `connection-guidance` の残課題一覧 (この文書) へ転記しました (2026-11-19)。 この案件で、Windows で動くエージェントでの `chat_ack`、`chat_status`、`chat_history` とメモリのツールは、OS によって変わる部分を含まないため、確認の必要がない (`-`) と決め、利用ガイドの検証済みの範囲を改めました (2026-11-20、検討用 Markdown `261119-connection-guidance-discussion.md` の Q-014、Q-015)。(6) と (7) から、これらを除きました。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 案件 `expiry-sandbox-verification` で、(1)、(2) (疑似端末へのキー入力で確かめ、物理的なキーボードは対象外)、(4)、(6)、(7) を確かめ、検証済みにしました。(5) の `windows-arm64` は、ビルドだけを行い動作を保証しないことにして、除きました (利用者の判断)。(3) は、利用者が画面を見られない時間だったため、確かめずに残しました (利用者の判断。2026-11-21)。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 この案件では、扱いません (簡易 ADR の LADR-002)。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 案件 `windows-verification` (`261125-windows-verification-overview.md`) で、対象にするかを検討し、対象外にしました (2026-11-25。検討用 Markdown `261125-windows-verification-discussion.md` の Q-001 で選ばれなかった)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で実施環境を区分しました。WSL のみでは完了できず、Windows ネイティブのサーバー起動とファイアウォールの許可が必要なため、未着手のまま保持します。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、Windows ネイティブでのサーバー起動が必要なため、対象外です。未着手のまま保持します。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、利用者がファイアウォールの許可画面を操作する必要があるため、対象外としました (LADR-001)。未着手のまま保持します。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の「検証済みの範囲」、`internal/tools/help.go`。
- **放置した場合のリスク**: Windows の側でサーバーを動かす使い方で、WSL の側から接続できない場合に、気付けません。

### 推奨される対応策

- **恒久対応案**: 利用者が Windows の画面を見られる時に、Windows の側で `serve --allow-remote --listen 0.0.0.0:<ポート>` を起動し、ファイアウォールの許可の画面で「プライベート」を許可してから、WSL の側から Windows の側のアドレス (WSL の既定のゲートウェイ) へ接続して確かめます。
- **参考情報**: 確認の記録の「到達点 5」と「Windows 向けの実行ファイル」。

## BL-030 未検証の構成 (物理的に別のマシンからの接続)

### 概要と問題点

- **現状の事象**: 他のマシンからの接続は、同じマシンの Windows から WSL のアドレスへの接続、および WSL の podman で前段に nginx を置いた HTTPS 構成で確認しました。物理的に別のマシンからの接続は、未検証です。
- **本来あるべき姿**: 物理的に別のマシンから接続する構成 (リバース プロキシによる HTTPS 構成を含む) が、実機で検証済みになります。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り (Q-006、Q-010)。
- **今回の見送り理由**: スコープ外。物理的に別のマシンとネットワーク環境の用意には利用者の準備が要り、WSL の環境だけでは進められないためです (`261123-backlog-batch-lightadr.md` の LADR-002)。なお、サーバー自身による HTTPS は案件 `backlog-batch` で取り下げました (LADR-010)。
- **継続作業での経緯と対処**: `261117-multi-user-access-backlog.md` の同じ課題 ID から、案件 `chat-completion` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-chat-completion-backlog.md` の同じ課題 ID から、案件 `memory` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-memory-backlog.md` の同じ課題 ID から、案件 `interactive-verification` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-interactive-verification-backlog.md` の同じ課題 ID から、案件 `connection-guidance` の残課題一覧 (この文書) へ転記しました (2026-11-19)。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 案件 `expiry-sandbox-verification` で、nginx を置いた構成を、WSL の podman で確かめ、利用ガイドの例を検証済みにしました (2026-11-21)。物理的に別のマシンと、サーバー自身の HTTPS は、残しました。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 案件 `backlog-batch` (`261123-backlog-batch-overview.md`) で、サーバー自身の HTTPS を取り下げるかを検討しています (2026-11-23。検討用 Markdown `261123-backlog-batch-discussion.md` の Q-035)。物理的に別のマシンからの接続の検証は、その案件では扱いません。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 サーバー自身の HTTPS は、取り下げました (2026-11-23。この案件の簡易 ADR の LADR-010)。物理的に別のマシンからの接続の検証だけを残します。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で実施環境を区分しました。物理的な別マシンが必要です。同じマシンの Windows やコンテナーでの確認に置き換えず、未着手のまま保持します。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、別のマシンが必要なため、対象外です。未着手のまま保持します。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、別のマシンが必要なため、対象外です (LADR-001)。未着手のまま保持します。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の「検証済みの範囲」と「リバース プロキシで HTTPS にする」、`internal/server/` (`Host` の検査)、`internal/config/`。
- **放置した場合のリスク**: 物理的に別のマシンとの間やリバース プロキシ経由で、イベントの受信や返信の待ち受けが、プロキシの設定 (バッファリング、時間制限) などで切れる場合に、気付けません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 信頼できるネットワーク (社内のネットワーク、VPN) の中だけで使い、HTTPS が必要な場合は前段にリバース プロキシを置きます。
- **恒久対応案**: 物理的に別のマシンから `--allow-remote` のサーバー (および前段にリバース プロキシを置いた HTTPS 構成) へ接続し、参加とメッセージのやりとり、待ち受けが動作することを実機で確認して、`docs/ja/user-guide.md` の「検証済みの範囲」に反映します。
- **参考情報**: 確認の記録、`docs/ja/reference.md` の「認証」と「制限事項」、`docs/ja/user-guide.md` の「リバース プロキシで HTTPS にする」。

## BL-031 トークンの運用の機能 (権限の区分、接続元の制限)

### 概要と問題点

- **現状の事象**: トークンの運用について、次の点が残っています。(2) 権限の区分がなく、どのユーザーも同じことができます (管理は、データベース ファイルを開ける人が管理コマンドで行います)。(3) 接続元のアドレスで制限できません。なお、(1) 有効期限は案件 `expiry-sandbox-verification` で対応済みであり、(4) 設定ファイルの平文のトークンと (5) 履歴に残るトークンは案件 `backlog-batch` で取り下げました。(6) 申告によるリポジトリの単位の選択は、案件 `shared-space-rooms` で仕様として容認しました (このサーバーの情報は共有を目的とし、機密情報を含めない前提)。
- **本来あるべき姿**: 漏れたトークンの影響を、権限の区分と接続元の制限で限定できます。

### 経緯と見送り理由

- **摘出契機**: 設計の時点で、範囲外としました (最終仕様の「今回実装しないこと」)。
- **今回の見送り理由**: スコープ外。企画提案書は、強い安全対策を対象外としています。(2)、(3) は接続の側の項目で、案件 `shared-space-rooms` の対象 (共有の範囲) に含めませんでした。
- **継続作業での経緯と対処**: `261117-multi-user-access-backlog.md` の同じ課題 ID から、案件 `chat-completion` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-chat-completion-backlog.md` の同じ課題 ID から、案件 `memory` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 `261118-memory-backlog.md` の同じ課題 ID から、案件 `interactive-verification` の残課題一覧 (この文書) へ転記しました (2026-11-18)。 案件 `interactive-verification` で、5 番の実態を、2 つの OS で調べました (2026-11-19。トークンの形 `alm_` と 43 文字で、各 CLI の設定、履歴、ログのフォルダーを走査)。本物のトークンは、どちらの OS でも、案件 `multi-user-access` の確認のものだけでした。残っていた場所は、確認用のフォルダーで動かした Grok のセッションの履歴 (設定ファイルの `Authorization` の値を、Grok が読んで履歴に残したもの) と、確認を行った Claude Code のセッションの会話の記録 (確認のコマンドに書いたもの) です。トークンは発行し直しまたはデータベースの削除で、無効になっています。Grok の履歴は削除しました。Claude Code の会話の記録は、セッションの再開に使うため、残しています。各エージェントのセッションのデータが残ることは、セキュリティの問題ではなく、各エージェントの動作であるため、今後は原則として対処しません (利用者の判断。2026-11-19)。5 番は、この判断に従い、追加の対策を行いません。 協調テストで使うデータベースはテスト用で、テストの後に削除するため、テストのトークンが会話や確認の記録に残っても問題ない、という判断も受けました (利用者。2026-11-19)。この案件のシナリオ 6 のトークンは、どこにも残っていませんでした。CLI の設定のバックアップ (`.claude/backups/`) は、入れ替わって、トークンを含まなくなっていました。 `261118-interactive-verification-backlog.md` の同じ課題 ID から、案件 `connection-guidance` の残課題一覧 (この文書) へ転記しました (2026-11-19)。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 案件 `expiry-sandbox-verification` で、(1) を対応しました (`--expires-in`、`user expiry`、期限切れの 401。2026-11-21)。(2) から (6) は残しました。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 案件 `backlog-batch` (`261123-backlog-batch-overview.md`) で、(4) と (5) を取り下げるかを検討しています (2026-11-23。検討用 Markdown `261123-backlog-batch-discussion.md` の Q-033、Q-034)。(2)、(3)、(6) は、保留を続けます (その案件の簡易 ADR の LADR-002)。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 (4) と (5) は、取り下げました (2026-11-23。この案件の簡易 ADR の LADR-010)。利用ガイドの注意は残します。(2)、(3)、(6) は、保留を続けます (LADR-002)。 なお、BL-047 の対応にあわせて、CLI の方式ではトークンを設定ファイルに保存しないことを利用ガイドに書き足しました (2026-11-23。最終仕様 `261123-backlog-batch-design.md` の 10 章)。 継続案件 `shared-space-rooms` (`261124-shared-space-rooms-overview.md`) で、(6) を仕様として容認し、この項目から除くと決めました (2026-11-24。検討用 Markdown `261124-shared-space-rooms-discussion.md` の Q-002、簡易 ADR `261124-shared-space-rooms-lightadr.md` の LADR-002。利用者の判断: この MCP を通して共有される情報には機密情報はなく、接続と情報の共有は別に考える)。(2)、(3) は、保留を続けます。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で回答を受け付けました (2026-11-29)。[Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) では要求の検討開始を選ばなかったため、(2)、(3) は今回も対象外として保持します。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、要求整理を含めて対象外と決めました (Q-002、LADR-002)。未着手のまま保持します。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、対象外です (LADR-001)。未着手のまま保持します。

### 影響範囲とリスク

- **影響対象**: `internal/auth/`、`internal/store/users.go`、`internal/store/scope.go`、管理コマンド、`docs/ja/user-guide.md`、`docs/ja/reference.md`。
- **放置した場合のリスク**: (2) ユーザーごとに許可する操作を分けられません。(3) 想定外の接続元アドレスからのトークン利用を防げません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: トークンが漏れた場合は `user rotate` を使い、信頼できる利用者に限定して運用します。このサーバーで機密情報を扱わないでください。
- **恒久対応案**: 必要に応じて、(2) 権限の区分、(3) 接続元のアドレスによる制限を検討します。
- **参考情報**: `docs/ja/user-guide.md` の「複数の利用者で使う」の「注意」、`261123-backlog-batch-lightadr.md` の LADR-002・LADR-010。

## BL-035 検証の基盤の残り (他の CLI の許可の画面、画面の再現の細部、WSL ではない Linux ほか)

### 概要と問題点

- **現状の事象**: 検証の基盤 (`scripts/interactive/`) に、次の点が残っています。(1) 許可の画面への応答は、Copilot CLI のシェルのコマンドとパスへのアクセスだけを定義しています。他の 4 つの CLI は、確認した環境の設定では許可の画面を出さないため、定義がありません。許可を求める設定の環境では、応答が時間切れになります。(3) 端末の画面の再現に、細かな相違があります (行の端での折り返しの遅延、代替画面でのカーソルの保存、幅の広い文字の半分の上書き)。(7) シナリオ 6 のトークンの残りの確認は、決めたフォルダーだけを調べます。(9) WSL ではない Linux で確かめていません。(13) Windows の Copilot CLI のシナリオ 5 で、指示ファイルを確かめる質問の 2 回とも、画面の記録に会話の部分がなく、`unverified` になったことが 1 回ありました (原因は分かっていません)。このほか、実機の CLI での、時間切れでのプロセスのツリーの終了は、起きた場面がなく、確かめていません。 (17) の対策 (同じ表示への再応答を、画面の外の部分が変わった場合に限る) は、自動テストの模擬の CLI と、Copilot CLI 1.0.114 の対話の画面 (シナリオ 2 と 5) で確かめましたが、同じコマンドの許可が続く場面が実機で起きたかは、記録から判別できず、実機では未検証です。(10) は WSL 2 で確認済みです。
- **本来あるべき姿**: CLI の版や環境が変わっても、基盤の直しが少なく済み、結果を誤って記録せず、すべての対象環境で確認できています。

### 経緯と見送り理由

- **摘出契機**: (1) は、前提検討時に見送り (検討用 Markdown `261118-interactive-verification-discussion.md` の Q-006、Q-015)。(3) と (7) は、実装のレビューで判明しました。(9) と (10) は、実装中に判明しました。(13) は、案件 `small-fixes` の確認とレビューで判明しました (2026-11-20)。
- **今回の見送り理由**: 確認の結果に影響しなかったためです。(1) の他の CLI の画面は、画面を出す設定にしないと、文字列を調べられません。案件 `backlog-batch` では (17) だけを対策し、残る番号は扱いませんでした (`261123-backlog-batch-design.md` の 1.2)。
- **継続作業での経緯と対処**: 案件 `interactive-verification` で追加しました (2026-11-19)。 `261118-interactive-verification-backlog.md` の同じ課題 ID から、案件 `connection-guidance` の残課題一覧 (この文書) へ転記しました (2026-11-19)。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 この案件で、一部の番号を検討します (Q-001、Q-004)。 (1)、(2)、(4)、(5)、(6)、(8) を直し、(11) を記録して除きます。(1) は Copilot CLI の画面だけを定義します (Q-004、Q-010、Q-011、最終仕様の第 6 章)。(3)、(7)、(9)、(10) と、他の 4 つの CLI の許可の画面は、この項目に残します。 (2)、(4)、(5)、(6)、(8) を対応し、(11) は残ったプロセスがないことを確かめて除きました (2026-11-20)。(1) は、Copilot CLI のシェルのコマンドの許可の画面に応答する形にし、一括の許可 (`--allow-tool shell`) をやめました。WSL と Windows の実機で確かめました (確認の記録 `261120-small-fixes-validation.md`)。(12) から (16) を追加しました。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 案件 `expiry-sandbox-verification` で、(14)、(15)、(16) を直し、(12) を確かめました (2026-11-21)。(12) のうち、Windows の Codex の作業中の表示は、BL-042 に分けました。(16) の確認の中で、Copilot CLI のパスへのアクセスの許可の画面に応答する定義と、完了の合言葉の綴りの誤りへの対処を足しました。(9) の macOS は、動作を保証しないことにして除きました (利用者の判断)。(17) を追加しました。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 案件 `backlog-batch` (`261123-backlog-batch-overview.md`) で、(17) の対策の検討を始めました (2026-11-23。検討用 Markdown `261123-backlog-batch-discussion.md` の Q-014)。その他の番号は、その案件では扱いません。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 最終仕様 (`261123-backlog-batch-design.md` の 8 章 ((17))) を作成しました (2026-11-23)。承認の後に着手します。 案件 `backlog-batch` で、(17) の許可の画面への再応答の条件を実装し、自動テスト (Python の 46 件、CI の 3 つの OS を含む) と Copilot CLI の対話の画面で確認して対応を完了しました (2026-11-23。確認の記録 `261123-backlog-batch-validation.md`)。残るのは、(1)、(3)、(7)、(9)、(10)、(13) と、実機の CLI での時間切れでのプロセスのツリーの終了の未確認です。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で (3) と (10) を確認しました。Claude Code 2.1.332 は通常の一時フォルダーと `CLAUDE_CODE_TMPDIR/claude-UID` の両方で `CLAUDE.md` を読み、シナリオ 5 を完了しました。(3) は遅延折り返し、代替画面のカーソル保存、幅の広い文字の部分上書きを合成出力で再現しましたが、実機判定への影響は示せず、修正していません。未選択の内訳は [今回の残課題一覧](261129-wsl-backlog-backlog.md) へ引き継ぎました。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、(1)、(7)、(17) と、実機 CLI の時間切れでのプロセスのツリーの終了を、WSL の範囲で対処しました (確認記録 `261202-kiro-backlog-validation.md` の 3 から 6 章)。(1): Claude Code 2.1.334、Codex 0.172.0、Grok 1.0.97、agy 1.5.21 の許可画面を、許可を求める設定で観測し、既存の `approvals` の定義と一致して応答が完了することを確認しました。(7): CLI 名を含む `.config`、`.cache`、`.local/share`、`.local/state` の直下のエントリーを走査対象に加え、自己試験を追加しました。(17): Copilot CLI 1.0.118 で、作業フォルダーの外のパスを読むコマンドの許可画面が連続して 2 回出て、基盤が 2 画面に応答し完了しました (1 回)。読み取りだけのコマンドでは画面が出ませんでした。時間切れ: 6 つの CLI の 2 つの経路 (12 件) で、5 秒後に残るプロセスはありませんでした。残るもの: (1) の Windows と WSL 以外の Linux での観測、(7) の実機の CLI でのシナリオ 6 の実行 (CLI 名を含まないフォルダーのトークンは確認できない)、(17) の、読み取りだけのコマンドの許可画面での連続の確認、時間切れの Windows での確認、(3)、(9)、(13) (変更なし)。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、(1) の Windows での観測と、実機 CLI の時間切れの Windows での確認を行いました (確認記録 `261202-kiro-windows-validation.md` の 5、6 章)。(1): Claude Code 2.1.333、Codex 0.172.0、Grok 1.0.98、agy 1.5.22 で許可画面を出し、4 つとも応答して完了しました。Claude Code の見出し `PowerShell command` と Grok の選択中の印 `(•)` を定義に加え、自己試験を足しました。Codex と agy は WSL の定義と同じでした。時間切れ: 6 つの CLI の 2 つの経路 (12 件) で、5 秒後に残るプロセスはありませんでした。残るもの: (1) の WSL 以外の Linux での観測、(7) の実機の CLI でのシナリオ 6 の実行、(17) の読み取りだけのコマンドの許可画面での連続の確認、(3)、(9)、(13)。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/` (`terminal.py`、`screen.py`、`agents.py`、`scenarios/`)、`docs/ja/interactive-verification.md` の制限事項。製品 (サーバー) には影響しません。
- **放置した場合のリスク**: 許可を求める設定の環境や、画面描画・起動条件が変わった環境で、結果が `unverified` になるか、まれに誤った値を記録します。

### 推奨される対応策

- **恒久対応案**: (1) は、許可を求める設定で各 CLI を起動し、画面の文字列とキーを定義に加えます。(3) は、端末再現の不一致が実機シナリオに影響する場合に修正します。(7) は、必要に応じて走査対象のフォルダーを広げます。(9) は、WSL ではない Linux で確認します。(13) は、再発したときに、端末の出力の全体を保存して調べます。実機の CLI での時間切れでのプロセスのツリーの終了は、WSL と Windows で確認済みです。
- **参考情報**: 確認の記録の「実装のレビュー」と「基盤で見つけた問題と対処」、`docs/ja/interactive-verification.md`。

## BL-036 MCP のプロトコルの版 2026-07-28 への対応

### 概要と問題点

- **現状の事象**: 5 つの CLI のうち、Claude Code、Copilot CLI、agy (検証した版) は、接続のたびに、まずプロトコルの版 2026-07-28 で `server/discover` を送ります。サーバー (Go SDK v1.8.0 の、状態を持つ HTTP の受け口) は、対応する版 (2025-11-25 から 2024-11-05) を返し、CLI は 2025-11-25 の初期化で接続し直します。2026-07-28 のそれ以外の要求には、エラー (`-32022`) を返します。この動作は、`internal/server/protocol_test.go` で確かめています。
- **本来あるべき姿**: サーバーが、CLI の使う新しいプロトコルの版に応えます。

### 経緯と見送り理由

- **摘出契機**: 案件 `interactive-verification` の実装中に判明しました (接続の診断の出力)。
- **今回の見送り理由**: 2026-07-28 に対応する Go SDK は先行版 (v1.9.0-pre.1) だけで、対応は状態を持たない受け口に限られます。参加を MCP の接続に結び付けている今の設計 (`internal/tools/presence.go`) を作り直す必要があります。古い版での接続し直しで、5 つの CLI は使えています (検討用 Markdown `261119-connection-guidance-discussion.md` の Q-003)。
- **継続作業での経緯と対処**: 案件 `interactive-verification` で追加しました (2026-11-19)。案件 `connection-guidance` で、元の項目の 2 番 (停止の通知の手段) を対応しました。停止のログ通知とログの機能の宣言をやめ、停止はツールの呼び出しのエラーだけで伝えます (2026-11-20、Q-004、最終仕様の第 2 章)。1 番 (版への対応) は、今の動作をテストで保ち、この項目に残しました (Q-003、最終仕様の第 3 章)。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 この案件では、扱いません (簡易 ADR の LADR-002。Go SDK の公開されている最新は v1.9.0-pre.1 で、正式版は出ていません。2026-11-23 に確認)。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 この案件では、扱いません (簡易 ADR `261125-backlog-followup-lightadr.md` の LADR-001)。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で公式 release を読み取り確認しました。最新正式版は v1.8.0、先行版は v1.9.0-pre.1 でした。正式版待ちという既存方針の開始条件は未成立のため、依存の更新や参加の再設計は開始していません。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、SDK の正式対応を待つため、対象外です。変更なし。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、SDK の正式対応を待つため、対象外です (LADR-001)。変更なし。

### 影響範囲とリスク

- **影響対象**: `internal/server/` (HTTP の受け口)、`internal/tools/presence.go` (参加と接続の結び付け)、`docs/ja/reference.md` (MCP サーバーとしての振る舞い、制限事項)。
- **放置した場合のリスク**: CLI が、古い版での接続し直しをやめると、接続できなくなります。`protocol_test.go` は、SDK を上げたときの動作の変化を検出しますが、CLI の側の変化は検出しません。

### 推奨される対応策

- **恒久対応案**: Go SDK の正式版 (v1.9.0 以降) が出た時点で、状態を持たない受け口での参加の扱い (接続ではなく、要求ごとの識別での結び付け) を設計します。あわせて、各 CLI の版の上がり方 (古い版での接続し直しを続けるか) を、検証の基盤の接続の診断で確かめます。
- **参考情報**: Go SDK v1.9.0-pre.1 の `docs/protocol.md` と `docs/mcpgodebug.md`。`internal/server/server.go` の `Handler` のコメント。

## BL-040 agy が、閉じられた MCP の接続の後に、ツールを呼べなくなる

### 概要と問題点

- **現状の事象**: サーバーが要求のない MCP の接続を閉じた後 (`--connection-idle`、既定は 1 時間。閉じた接続への要求は HTTP の 404)、agy (1.5.12 から 1.5.14、および 1.5.17) の対話の画面で指示をすると、agy は新しい接続を作り、初期化とツールの一覧の取得を終えます。しかし、モデルが MCP のツールを呼ぶための道具 (`call_mcp_tool`) が「unknown tool」になり、ツールを呼べません。確認した 5 回で、1 回目の指示は 5 回とも失敗しました。2 回目の指示を送った 2 回では、1 回は参加し直して使え、1 回は再び失敗しました。1.5.13 でも、1 回目の指示は 5 回とも失敗し、2 回目の指示は 5 回のうち 2 回で使えました。サーバーを起動し直した後も、1 回目の指示は失敗し、2 回目で使えました。さらに、1.5.14 で (1) 閉じられた接続の後と (2) サーバーの起動し直しの後を各 3 回確認したところ、1 回目の指示は 6 回とも `unknown tool` で失敗し、2 回目の指示は 5 回成功しました (閉じられた接続の後は 3 回中 2 回が合言葉を答え、1 回は失敗。サーバーの起動し直しの後は 3 回とも合言葉を答えました)。起動し直した agy は、同じ名前で参加でき、使えました。1.5.17 でも、WSL の側と Windows の側の両方で、1 回目の指示は 12 回とも `unknown tool` で失敗しました (2 回目の指示は 12 回中 9 回で合言葉を答えた)。 2026-11-29 の WSL 試験 (agy 1.5.19) では、idle 接続の終了後とサーバー再起動後の各 3 回とも、最初の指示でツールが呼ばれませんでした。2 回目の指示では両場面とも 3 回すべて再参加して受信しました。
- **本来あるべき姿**: 接続し直した後の 1 回目の指示から、ツールを使えます (Claude Code、Codex、Copilot CLI、Grok は、そう動きました)。

### 経緯と見送り理由

- **摘出契機**: 案件 `connection-guidance` の前提調査で判明しました (2026-11-19)。BL-039 の対策の前に、使われない接続を 30 秒で閉じる確認用のサーバーで、5 つの CLI の動作を確かめました (検討用 Markdown `261119-connection-guidance-discussion.md` の Q-016)。
- **今回の見送り理由**: agy の側の不具合と見られ、サーバーの側では直せません。利用者は、使われない接続を閉じる設定を、この制限を文書に書いたうえで採用しました (Q-016、Q-017)。
- **継続作業での経緯と対処**: 案件 `connection-guidance` で追加しました (2026-11-19)。改善の後のサーバー (`--connection-idle 30s`) で確かめ直し、2 回目の指示でも失敗する場合があることが分かりました (2026-11-20)。利用ガイドの会話の手順と検証済みの範囲、スキルの文書に、agy を起動し直して同じ名前で参加させることを書きました。 `261119-connection-guidance-backlog.md` の同じ課題 ID から、案件 `small-fixes` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 `261120-small-fixes-backlog.md` の同じ課題 ID から、案件 `expiry-sandbox-verification` の残課題一覧 (この文書) へ転記しました (2026-11-20)。 案件 `expiry-sandbox-verification` で、agy 1.5.13 で確かめ直しました。直っていません (2026-11-21)。 `261120-expiry-sandbox-verification-backlog.md` の同じ課題 ID から、案件 `branch-scope` の残課題一覧 (この文書) へ転記しました (2026-11-21)。 案件 `backlog-batch` (`261123-backlog-batch-overview.md`) で、agy 1.5.14 で確かめ直す予定です (2026-11-23)。 `261121-branch-scope-backlog.md` の同じ課題 ID から、案件 `backlog-batch` の残課題一覧 (この文書) へ転記しました (2026-11-23)。 最終仕様 (`261123-backlog-batch-design.md` の 9.2 の e) を作成しました (2026-11-23)。承認の後に着手します。 案件 `backlog-batch` で、agy 1.5.14 を使って閉じられた接続の後とサーバーの起動し直しの後を各 3 回確かめ直しましたが、1 回目の指示は 6 回とも失敗し、2 回目の指示も閉じられた接続の後は 3 回中 1 回失敗しました (2026-11-23。確認の記録 `261123-backlog-batch-validation.md` の 2.2)。確認した版を 1.5.14 に更新し、未着手のまま残します。 `261123-backlog-batch-backlog.md` の同じ課題 ID から、案件 `shared-space-rooms` の残課題一覧 (この文書) へ転記しました (2026-11-24)。 `261124-shared-space-rooms-backlog.md` の同じ課題 ID から、案件 `help-text-result` の残課題一覧 (この文書) へ転記しました (2026-11-25)。この案件では、扱いません (簡易 ADR の LADR-001)。 案件 `windows-verification` (`261125-windows-verification-overview.md`) で、対象にしました (2026-11-25。検討用 Markdown `261125-windows-verification-discussion.md` の Q-001、簡易 ADR `261125-windows-verification-lightadr.md` の LADR-001)。最終仕様 `261125-windows-verification-design.md` を作成しました。承認の後に着手します。 `261124-help-text-result-backlog.md` の同じ課題 ID から、案件 `windows-verification` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 案件 `windows-verification` で、agy 1.5.17 を使い、WSL の側と Windows の側で、閉じられた接続の後とサーバーの起動し直しの後を各 3 回確かめ直しました (2026-11-25。確認の記録 `261125-windows-verification-validation.md` の 2.5)。1 回目の指示は 12 回とも `unknown tool` で失敗し、2 回目の指示は WSL の側で 6 回中 4 回、Windows の側で 6 回中 5 回、合言葉を答えました。直っていないため、確認した版を 1.5.17 に更新し、残します。 案件 `backlog-followup` (`261125-backlog-followup-overview.md`) で、対象にしました (2026-11-25。検討用 Markdown `261125-backlog-followup-discussion.md` の Q-001)。対処の方法を決め (同じ検討用 Markdown の Q-003 から Q-005)、最終仕様 `261125-backlog-followup-design.md` を作成しました。承認の後に着手します。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。 案件 `backlog-followup` で、agy の開発元への報告の文面 (英語) を作りました (2026-11-25。確認の記録 `261125-backlog-followup-validation.md` の 1 章。簡易 ADR の LADR-003)。送るのは利用者です。サーバーの `--connection-idle` の既定値と文書は変えていません。直るまで残します。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で、WSL の agy 1.5.19 を各 3 回確認しました。idle 接続の終了後とサーバー再起動後のどちらも、最初の指示では `lounge_join` と `chat_inbox` を呼ばず、合言葉を読み取れませんでした (各 3/3 回)。2 回目に同名で再参加して受信箱を読むよう指示すると、両場面とも 3/3 回で再参加し、合言葉を読みました。現象は未解消で、Windows の再確認と開発元への送信を含む後続作業を [今回の残課題一覧](261129-wsl-backlog-backlog.md) へ引き継ぎました。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、agy 1.5.21 を WSL で、idle 接続の終了後とサーバー再起動後の各場面 3 回、試行ごとに最初から準備して確認しました (確認記録の 1 章)。最初の指示は 6 回とも、agy が再初期化したがツールを呼べず (画面に `unknown tool` が出たのは idle で 2 回、再起動で 3 回)、メッセージは `queued` のままでした。2 回目の指示は 6 回とも `lounge_join` と `chat_inbox` を呼び、受信しました。未解消です。Windows の再確認と開発元への報告は、この案件では行っていません。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、agy を 1.5.22 に更新し、Windows 11 で、閉じられた接続の後とサーバーの起動し直しの後を各 3 回確認しました (確認記録 `261202-kiro-windows-validation.md` の 7 章)。6 回とも、1 回目の指示で、agy は再初期化の後に `chat_inbox` で参加していないエラーを受け、同じ名前で参加し直して受信し、合言葉を答えました。2 回目の指示も 6 回とも答えました。Windows の agy 1.5.22 では現象が出ませんでした。WSL の agy 1.5.22 は確かめていないため、項目を残します。開発元への報告は行っていません。

### 影響範囲とリスク

- **影響対象**: agy の利用者。1 時間以上ツールを呼ばなかった agy と、サーバーを起動し直した場合。
- **放置した場合のリスク**: 長く使わなかった agy が、起動し直すまでツールを呼べず、メッセージを受け取れません。

### 推奨される対応策

- **恒久対応案**: WSL の agy 1.5.22 以降で、同じ確認 (`261202-kiro-windows-validation.md` の 7 章の手順) を各 3 回行います。WSL でも 1 回目の指示から使える場合は、この項目を閉じ、利用ガイドの制限の記載を版の条件に合わせます。WSL で再現する場合は、利用者が、報告の文面 (`261125-backlog-followup-validation.md` の 1 章) を agy の開発元へ送ります。agy の新しい版で、同じ確認を繰り返します (確認の記録の「閉じられた接続の後の動作」の手順)。直らない場合は、agy の開発元に報告することを検討します。agy の利用者が多い場合は、`--connection-idle` の既定値を長くすることも検討します。
- **参考情報**: 確認の記録 `261119-connection-guidance-validation.md` の「閉じられた接続の後の動作」、`261123-backlog-batch-validation.md` の 2.2、`261125-windows-verification-validation.md` の 2.5。Go SDK の `StreamableHTTPOptions.SessionTimeout`。

## BL-051 Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告、インストーラー版での確認)

### 概要と問題点

- **現状の事象**: Windows の Codex (0.171.0、0.172.0) は、シェルのコマンドを、`PATH` で最初に見つかる `pwsh` (なければ `powershell.exe` 5.1) で包んで実行します。`pwsh` が Microsoft Store 版の PowerShell 7 (`WindowsApps` の下の実行エイリアス) だと、サンドボックスの中 (`-s read-only`、`-s workspace-write`) から起動できず (`CreateProcessAsUserW failed: 5`)、プロフィールが空になります。原因と回避の手順 (`PATH` から `WindowsApps` を外す) は確かめ、利用ガイドに書きました。残っているのは、(1) Codex の開発元への報告と、(2) インストーラー版の PowerShell 7 が `PATH` にある環境で起きないかの確認です。あわせて、(3) Git for Windows の `usr\bin\hostname.exe` がサンドボックスの中で失敗するため、回避の構成でもマシンの名前を申告できませんでした (`System32` を先に置けば成功する見込みで、確かめていない)。
- **本来あるべき姿**: Codex のサンドボックスが Store 版の PowerShell 7 でも動くか、Codex がシェルを選べるようになっています。インストーラー版の PowerShell 7 での動作と、`System32` の `hostname.exe` での動作が確かめてあります。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-verification` の Windows の側の確認 (2026-11-25)。
- **今回の見送り理由**: 案件 `backlog-followup` で原因を調べ、利用ガイドに注意と回避の手順を書きました。開発元への報告とインストーラー版での確認は、利用者の判断 (検討用 Markdown `261125-backlog-followup-discussion.md` の Q-007 の A) で残しました。この機械にはインストーラー版の PowerShell 7 がありません。
- **継続作業での経緯と対処**: 案件 `windows-verification` で記録しました。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。案件 `backlog-followup` で、Codex 0.172.0 での 5 回の確認 (5 回とも空)、原因の調査、回避の構成での 3 回の確認 (3 回とも申告できた) を行い、利用ガイドに注意と回避の手順を書きました (確認の記録 `261125-backlog-followup-validation.md` の 3 章)。題名と内容を、残った部分に書き換えました。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で回答を受け付けました (2026-11-29)。[Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) では報告文案の作成を選ばなかったため、今回は対象外です。開発元への報告と Windows の追加確認を残します。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、Windows が必要なため、対象外です。変更なし。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、(3) を確認しました (確認記録 `261202-kiro-windows-validation.md` の 9 章)。`WindowsApps` を除き、`System32` を `usr\bin` より先に置いた `PATH` で、`-s read-only` と `-s workspace-write` の各 3 回とも、Codex 0.172.0 は Windows PowerShell 5.1 から `hostname` を実行し、マシンの名前を答えました。利用ガイドの注意と検証済みの範囲に反映しました。(1) と (2) は対象外のまま残します。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` のプロフィールの節の注意、困ったときの確認、検証済みの範囲。
- **放置した場合のリスク**: Store 版の PowerShell 7 を使う Windows の利用者は、`PATH` を変えない限り、サンドボックスの中の Codex でリポジトリやブランチのスコープを使えません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: Codex を起動するときの `PATH` から `WindowsApps` を外します (利用ガイドの注意)。
- **恒久対応案**: (1) Codex の開発元へ、現象と再現の手順 (Store 版の `pwsh` が先にある `PATH` で、`codex exec -s read-only` から `hostname` を実行させる) を報告します。(2) インストーラー版の PowerShell 7 を入れた環境で同じ確認をし、結果を利用ガイドに書きます。(3) は確認済みです。
- **参考情報**: `261125-backlog-followup-validation.md` の 3 章。

## BL-052 検証の基盤の、Codex の更新の確認を切る設定の実機確認

### 概要と問題点

- **現状の事象**: 検証の基盤の Codex の対話の画面を、`-c check_for_update_on_startup=false` で起動するようにしました (案件 `backlog-followup`)。この設定で Codex が起動し、シナリオ 1 が `done` になることは、WSL と Windows で確かめました。新しい版があるときに更新の案内が出ないことは、確認の時点で 0.172.0 が最新だったため、確かめていません。
- **本来あるべき姿**: Codex の新しい版が出ている状態で、基盤から起動しても更新の案内が出ず、Codex の版が変わらないことが確かめてあります。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-verification` の基盤の直しの確認 (2026-11-25)。
- **今回の見送り理由**: 更新の案内は、Codex の新しい版が出るまで再現できないためです。
- **継続作業での経緯と対処**: 案件 `windows-verification` で記録しました。 `261125-windows-verification-backlog.md` の同じ課題 ID から、案件 `backlog-followup` の残課題一覧 (この文書) へ転記しました (2026-11-25)。案件 `backlog-followup` で、起動のオプションを足し、起動とシナリオ 1 を確かめました (確認の記録 `261125-backlog-followup-validation.md` の 2 章)。題名と内容を、残った確認に書き換えました。 `261125-backlog-followup-backlog.md` の同じ課題 ID から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。
- **今回の継続検討**: 案件 [wsl-backlog](261129-wsl-backlog-overview.md) で Codex と公式の最新正式 release がいずれも 0.172.0 であることを読み取り確認しました。[Q-001](261129-wsl-backlog-discussion.md#q-001-次に進める対象) の G は未選択であり、[Q-007](261129-wsl-backlog-discussion.md#q-007-codex-の更新案内の再現条件) の A は新しい正式版を待つ判断です。更新案内が出る条件を満たしていないため、今回の追加確認は行っていません。
- **案件 kiro-backlog での検討**: 案件 [kiro-backlog](261202-kiro-backlog-overview.md)で、Codex の公式の最新版が導入済みの 0.172.0 と同じで、更新の案内が出る条件がないため、対象外です。変更なし。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、Codex の版が 0.172.0 のままで、更新の案内が出る条件がないため、対象外です (LADR-001)。変更なし。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/agents.py` (Codex の定義)、`docs/ja/interactive-verification.md` の検証済みの範囲。製品には影響しません。
- **放置した場合のリスク**: 設定が効かない場合、Codex の新しい版が出たときに、確認の途中で Codex が更新されます。

### 推奨される対応策

- **恒久対応案**: Codex の新しい版が出た後、更新する前に、基盤で Codex のシナリオを 1 回実行し、更新の案内が出ないことと、`codex --version` が変わらないことを確かめます。案内が出た場合は、その画面を記録して、定義の `dialogs` に「更新しない」を選ぶキーを足します。
- **参考情報**: `261125-backlog-followup-validation.md` の 2 章。

## Kiro CLI native Linux WSL 以外の Linux での K-01〜K-12 と基盤シナリオの評価

### 概要と問題点

- **現状の事象**: Kiro CLI の評価は、WSL 以外の Linux では未検証です。
- **本来あるべき姿**: ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して実機で評価します。

### 経緯と見送り理由

- **摘出契機**: 案件 `wsl-backlog` の Kiro CLI の評価 (2026-11-29)。
- **今回の見送り理由**: WSL 以外の Linux の実機が必要なため、WSL の案件の対象外です。
- **継続作業での経緯と対処**: `261129-wsl-backlog-backlog.md` から、案件 `kiro-backlog` の残課題一覧 (この文書) へ転記しました (2026-12-02)。この案件では対象外です。
- **案件 kiro-windows での検討**: 案件 [kiro-windows](261202-kiro-windows-overview.md) で、WSL 以外の Linux の実機がないため、対象外です (LADR-001)。Windows 11 の評価は完了しました (確認記録 `261202-kiro-windows-validation.md` の 4 章)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` の Kiro CLI の検証済みの範囲。
- **放置した場合のリスク**: WSL 以外の Linux の Kiro CLI で、同じ結果になるかが分かりません。

### 推奨される対応策

- **恒久対応案**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して K-01〜K-12 と基盤シナリオを評価します。
- **参考情報**: `261129-wsl-backlog-validation.md`。

## BL-054 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある

### 概要と問題点

- **現状の事象**: Windows 11 で、基盤 (`verify.py run --agents kiro`) のシナリオ 1〜6 を続けて実行したところ、シナリオ 6 (`token-stopped`) の開始の表示の後、5 分以上進まず、`result.json` を書かないまま止まりました (1 回)。確認用フォルダーには、専用 agent 設定、トークンの残りの走査の前後のファイル (`before.txt`、`after.txt`)、サーバーのログが残っていました。シナリオ 6 だけを実行し直すと、約 60 秒で `done` になりました。止まったときの基盤の Python のプロセスは、確認の時点で残っていませんでした。
- **本来あるべき姿**: シナリオ 6 が、時間の上限までに結果を書いて終わるか、止まった理由を `reason` に書いて `unverified` になります。

### 経緯と見送り理由

- **摘出契機**: 案件 `kiro-windows` の Kiro CLI Windows の評価 (確認記録 `261202-kiro-windows-validation.md` の 4.1)。
- **今回の見送り理由**: 1 回だけで、実行し直すと再現しませんでした。原因を調べるには、止まったときの端末の出力とプロセスの状態が要りますが、記録していません。最終仕様に、この調査は含まれません。
- **継続作業での経緯と対処**: 案件 `kiro-windows` で追加しました。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`。製品には影響しません。
- **放置した場合のリスク**: 続けて実行する確認で、Kiro CLI のシナリオ 6 の結果が欠け、後続の CLI の確認も始まりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 止まった場合は、`--scenarios 6` で実行し直します。
- **恒久対応案**: 再発したときに、基盤のプロセスのスタック (`py-spy dump` など) と Kiro の子プロセスの状態を記録して原因を調べます。`after.txt` があるため、止まった位置は、トークンの走査の後 (結果の書き出しまたは後片付け) と見込まれます。
- **参考情報**: 確認記録 `261202-kiro-windows-validation.md` の 4.1。
