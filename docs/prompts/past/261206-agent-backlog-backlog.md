<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-08 18:26:12 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261206-agent-backlog-overview.md` (全体管理文書)、`261206-agent-backlog-design.md` (最終仕様)、`261206-agent-backlog-discussion.md` (検討用 Markdown)、`261206-agent-backlog-lightadr.md` (簡易 ADR)、`261206-agent-backlog-validation.md` (確認記録)、`../past/261205-windows-joint-backlog-backlog.md` (対策元の残課題一覧。未対処の項目をこの文書へ転記済み)。いずれも削除されている場合があります。
下流文書: この残課題一覧を対策する継続作業が開始された場合は、その全体管理文書・検討用 Markdown・最終仕様・残課題一覧のパスを追記します。未作成の場合や、削除されている場合があります。
継続作業 (BL-064、BL-051、BL-031、BL-013): `../current/261208-remaining-backlog-overview.md` (全体管理文書)、`../current/261208-remaining-backlog-discussion.md` (検討用 Markdown)、`../current/261208-remaining-backlog-lightadr.md` (簡易 ADR)、`../current/261208-remaining-backlog-design.md` (最終仕様)。
継続作業 (BL-061): `261206-codex-trust-overview.md` (全体管理文書)、`261206-codex-trust-discussion.md` (検討用 Markdown)、`261206-codex-trust-lightadr.md` (簡易 ADR)、`261206-codex-trust-design.md` (最終仕様)、`261206-codex-trust-backlog.md` (残課題一覧)。
継続作業 (BL-060): `../past/261206-rename-watercooler-overview.md` (全体管理文書)、`../past/261206-rename-watercooler-discussion.md` (検討用 Markdown)、`../past/261206-rename-watercooler-lightadr.md` (簡易 ADR)、`../past/261206-rename-watercooler-design.md` (最終仕様)。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱い、agree-before-implement で新しい全体管理文書と検討用 Markdown から開始してください。
-->

# 261206 エージェントで進める残課題 残課題一覧

ファイル名: `261206-agent-backlog-backlog.md`

## 案件の識別

案件名: `agent-backlog` (エージェントで進める残課題)  
作成日: `2026-12-06`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に判明したが今回は対策しなかった最終的な残渣 (残課題) を記録したものです。設計および実装・検証作業の完了の後に、再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は除外しています。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。また、フェーズ分けした対策で未対処の項目がある場合は、最新作業の backlog にも転記します。各項目はチケット管理システム (GitHub Issues、Jira など) への起票にそのまま利用できる詳細度・具体性で記載されています。

対策元 `../past/261205-windows-joint-backlog-backlog.md` のうち、この案件の対象 (簡易 ADR の LADR-001) は BL-055、BL-056、BL-058、BL-059 です。BL-056、BL-058、BL-059 は対策元で対応済みとしました。BL-055 は、原因の切り分けと開発元への報告の文面の作成までを行い、報告の送信と、まれに残る症状を、同じ課題 ID で転記しました。対象外の 8 件 (BL-013、BL-030、BL-031、BL-035、BL-040、BL-051、Kiro CLI native Linux、BL-054) は、対策元の記載のまま、同じ課題 ID で転記しました。BL-057 は対策元で解消済みです。

この案件で判明した新しい課題は BL-060 から BL-062 です。優先度は Claude Code の提案です。利用者の評価は受けていません。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-055 | Copilot CLI が、`key_unknown` の後に参加し直さないことがまれにある (開発元への報告の送信) | 過去 backlog からの転記 (一部対応) | 低 | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-013 | 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要) | 過去 backlog からの転記 | 中 | 対応済み (継続案件 `261208-remaining-backlog`) |
| BL-030 | 未検証の構成 (物理的に別のマシンからの接続) | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-031 | トークンの運用の機能 (権限の区分、接続元の制限) | 過去 backlog からの転記 | 中 | 対応済み (継続案件 `261208-remaining-backlog`。実在のプロキシと Windows での手での確認は、同案件の残課題 BL-066、BL-067 へ転記) |
| BL-035 | 検証の基盤の残り (画面の再現の細部、WSL ではない Linux ほか) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-040 | agy の開発元への報告の送信 (閉じられた MCP の接続の後にツールを呼べない) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-051 | Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告の送信、インストーラー版での確認) | 過去 backlog からの転記 | 低 | 対応済み (継続案件 `261208-remaining-backlog`。開発元への報告の送信は、同案件の残課題 BL-051 へ転記) |
| Kiro CLI native Linux | WSL 以外の Linux での Kiro CLI の評価 | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-054 | 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある | 並行案件 `kiro-windows` の backlog からの転記 | 低 (基盤だけ) | 次フェーズへ転記 (`../current/261208-remaining-backlog-backlog.md` の同じ課題 ID) |
| BL-060 | 名前を agents-watercooler-mcp に変える | 作業中摘出 (利用者の提案) | 中 | 対応済み (継続案件 `261206-rename-watercooler`。Windows の実機の確認は `261206-codex-trust-backlog.md` の BL-064 へ引き継ぎ) |
| BL-061 | 検証の基盤の Codex の定義に Git のリポジトリで出る信頼の画面がなく、CLI の信頼の記録が確認の後に残る | 作業中摘出 | 低 (基盤だけ) | 対応済み (継続案件 `261206-codex-trust`。Windows の実機の確認と CI は BL-064、BL-065 へ転記) |
| BL-062 | この案件の変更の、GitHub Actions の CI の結果の未確認 | 作業中摘出 | 中 | 解消 (2026-12-06。案件のコミットの CI が 3 つの OS で成功) |

## BL-055 Copilot CLI が、`key_unknown` の後に参加し直さないことがまれにある (開発元への報告の送信)

### 概要と問題点

- **現状の事象**: Copilot CLI 1.0.121 は、参加が時間で終わった後とサーバーの起動し直しの後の `key_unknown` のエラーの後に、WSL 2 で 30 回中 29 回、Windows 11 で 6 回中 6 回、自分で `watercooler_join` を呼び直して受信しました。失敗した 1 回 (WSL 2、サーバーの起動し直しの後) は、`tools/list` を送った後に `agents-watercooler` のツールを 1 つも呼ばず、同じ名前で参加し直す指示や `watercooler_info` を呼ぶ指示でも呼ばず、ツールを使えないと答えました。画面のコマンド (`/env`) には、サーバーとツールが一覧にありました。ツールは見えていてモデルが使えないと判断したとみられますが、モデルにツールが渡っていなかった可能性は記録からは除けません。開発元への報告の文面 (英語) は作成済みで、送っていません。
- **本来あるべき姿**: 開発元が症状を把握し、Copilot CLI がツールの一覧にあるツールを、エラーの後も呼べることが保証されます。

### 経緯と見送り理由

- **摘出契機**: 対策元 `../past/261205-windows-joint-backlog-backlog.md` の BL-055 (案件 `windows-joint-backlog` の W-12 (b) で判明)。
- **今回の見送り理由**: 案件 `agent-backlog` で、WSL と Windows での再現 (確認記録 `261206-agent-backlog-validation.md` の 5 章、8 章、14 章) と、開発元への報告の文面の作成 (同 15 章) を行いました。報告の送信は、外部への送信のため、この案件では行わない決定です (簡易 ADR の LADR-001)。失敗は 1 回だけで、サーバーの文の変更 (エラー文の候補 A、B) の対象の場面は見つかっていません (LADR-005)。

- **継続作業での経緯と対処**: 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: Copilot CLI の利用者。`docs/ja/user-guide.md` の検証済みの範囲 (制限あり) と会話の手順、`.agents/skills/agents-watercooler-connect/SKILL.md`。
- **放置した場合のリスク**: まれに、Copilot CLI が参加し直さず、メッセージを受け取れません。利用者は同じ名前での参加し直しを指示するか、Copilot CLI を起動し直す必要があります (起動し直しの回避は未検証)。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 同じ名前で参加し直すよう指示します。それでもツールを呼ばない場合は、Copilot CLI を起動し直して同じ名前で参加させます (利用ガイドに記載済み)。
- **恒久対応案**: 利用者が、確認記録の 15 章の文面を Copilot CLI の開発元 (GitHub の `github/copilot-cli` の Issues など) へ送ります。Copilot CLI の新しい版で、同じ手順 (確認記録の 5 章、14 章) の (ii) を 10 回以上試し、症状が残るかを確かめます。起動し直しの回避の手順を確かめます。
- **参考情報**: 確認記録 `261206-agent-backlog-validation.md` の 5 章、8 章、14 章、15 章。

## BL-013 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要)

### 概要と問題点

- **現状の事象**: 利用者向けの文書は `docs/ja/` だけで、英訳を置く `docs/en/` がありません。`README.md` と `docs/README.md` は日本語だけです。GitHub の概要 (About 欄の説明文) も日本語です。文書の構成と `AGENTS.md` の規範は、`docs/ja/` を正本、`docs/en/` を英訳とする前提で作ってあります。
- **本来あるべき姿**: `docs/en/` に `docs/ja/` の英訳があり、`README.md` と `docs/README.md` は英語、日本語の順に併記され、GitHub の概要は英語です。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は前提検討時の見送り。Q-013 の補足、Q-019 の補足、Q-020)。
- **今回の見送り理由**: 英語版は、ある程度検証が進んでから、まとめて作成するという利用者の判断のためです。案件 `windows-joint-backlog` でも、対象に選ばれませんでした (検討用 Markdown `../past/261205-windows-joint-backlog-discussion.md` の Q-001、簡易 ADR `../past/261205-windows-joint-backlog-lightadr.md` の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯は、対策元の同じ課題 ID にあります。案件 `windows-joint-backlog` で、`docs/ja/` の大部分 (`reference.md`、`cli-without-mcp.md` の全体、`user-guide.md`、`interactive-verification.md`) を書き換えたため、訳す量は増えています。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` (全体管理文書 `../current/261208-remaining-backlog-overview.md`、検討 ID `remaining-backlog`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の簡易 ADR の LADR-009): `docs/ja/` の 4 文書すべてを `docs/en/` に英訳し、`README.md` と `docs/README.md` は 1 つのファイルに英語、日本語の順に併記します。英訳は agy が行い、ほかの 3 件の文書の変更の後に行います。GitHub の概要は、英語の文面を最終仕様で承認した後に設定します。 最終仕様 `../current/261208-remaining-backlog-design.md` を作成し、承認を受けました (2026-12-08)。状態は「対応中」です。 agy が `docs/ja/` の 4 文書を `docs/en/` に英訳し、`README.md` と `docs/README.md` を英語、日本語の順の併記にしました。Fable の読み比べの指摘を agy が直し、構成とリンクを確かめました (継続案件の確認記録の 4 章)。`AGENTS.md` の「Languages」とスキルを更新し、GitHub の概要を英語の文面に設定しました (2026-12-08)。状態は「対応済み」です。

### 影響範囲とリスク

- **影響対象**: `docs/en/` (新規)、`README.md`、`docs/README.md`、`AGENTS.md` の「Languages」の節、GitHub のリポジトリの設定。
- **放置した場合のリスク**: 日本語を読まない利用者が、使い方を把握できません。英訳の作成が遅れるほど、訳す量が増えます。

### 推奨される対応策

- **恒久対応案**: `docs/ja/reference.md`、`docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md` を訳して `docs/en/` に置き、`README.md` と `docs/README.md` を併記にします。あわせて、`AGENTS.md` の「`docs/en/` はまだ存在しない」という記述を更新します。GitHub の概要は、文面の承認を受けた後、`gh repo edit --description` で設定します (Q-017)。
- **参考情報**: Q-013、Q-017、Q-019、Q-020 (過去の案件)。`AGENTS.md` の「Languages」。

## BL-030 未検証の構成 (物理的に別のマシンからの接続)

### 概要と問題点

- **現状の事象**: 他のマシンからの接続は、同じマシンの Windows から WSL のアドレスへの接続、WSL から同じマシンの Windows の側のサーバーへの接続、および WSL の podman で前段に nginx を置いた HTTPS 構成で確認しました。物理的に別のマシンからの接続は、未検証です。サーバーは、案件 `windows-joint-backlog` で状態を持たない受け口 (要求ごとの HTTP) に変わったため、リバース プロキシを挟んだ場合の、長い待ち受け (`chat_inbox` の `wait_seconds`) と要求の終了による打ち切りの動作も、新しい方式では未確認です。
- **本来あるべき姿**: 物理的に別のマシンから接続する構成 (リバース プロキシによる HTTPS 構成を含む) が、実機で検証済みになります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は前提検討時の見送り。Q-006、Q-010)。
- **今回の見送り理由**: 物理的に別のマシンとネットワーク環境の用意には利用者の準備が要ります。案件 `windows-joint-backlog` では、利用者の回答 (「一旦先送りする。backlogには残す。」) で、別のマシンを用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯 (サーバー自身の HTTPS の取り下げを含む) は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の「検証済みの範囲」と「リバース プロキシで HTTPS にする」、`internal/server/` (`Host` の検査、要求の終了の検出)、`internal/config/`。
- **放置した場合のリスク**: 物理的に別のマシンとの間やリバース プロキシ経由で、待ち受けの応答や、利用者の中断による打ち切りが、プロキシの設定 (バッファリング、時間制限、上流の接続の保持) で期待どおりに動かない場合に、気付けません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 信頼できるネットワーク (社内のネットワーク、VPN) の中だけで使い、HTTPS が必要な場合は前段にリバース プロキシを置きます。
- **恒久対応案**: 物理的に別のマシンから `--allow-remote` のサーバー (および前段にリバース プロキシを置いた HTTPS 構成) へ接続し、参加、メッセージのやりとり、待ち受け、待ち受けの中断 (`/healthz` の `waiting` が戻ること) を実機で確認して、`docs/ja/user-guide.md` の「検証済みの範囲」に反映します。
- **参考情報**: `docs/ja/reference.md` の「認証」と「制限事項」、`docs/ja/user-guide.md` の「リバース プロキシで HTTPS にする」と「WSL から Windows の側のサーバーに接続する」。

## BL-031 トークンの運用の機能 (権限の区分、接続元の制限)

### 概要と問題点

- **現状の事象**: トークンの運用について、(2) 権限の区分がなく、どのユーザーも同じことができます (管理は、データベース ファイルを開ける人が管理コマンドで行います)。(3) 接続元のアドレスで制限できません。なお、(1) 有効期限は対応済み、(4) 設定ファイルの平文のトークンと (5) 履歴に残るトークンは取り下げ、(6) 申告によるリポジトリの単位の選択は仕様として容認済みです。案件 `windows-joint-backlog` の CLI の方式の作り直しで、CLI の方式は、トークンを本人だけが読める登録のファイルに保存する仕様になりました (簡易 ADR の LADR-012)。
- **本来あるべき姿**: 漏れたトークンの影響を、権限の区分と接続元の制限で限定できます。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は設計の時点で範囲外とした項目)。
- **今回の見送り理由**: 企画提案書は、強い安全対策を対象外としています。案件 `windows-joint-backlog` でも、要求の整理を含めて対象に選ばれませんでした (検討用 Markdown の Q-001、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` (全体管理文書 `../current/261208-remaining-backlog-overview.md`、検討 ID `remaining-backlog`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の簡易 ADR の LADR-006 から LADR-008): 権限の区分は管理者と一般の 2 つとし、管理者に管理の操作を MCP のツールで提供します (書き込みを制限する区分は作りません)。管理者の区分は管理コマンドだけで指定し、ツールはユーザーの一覧、有効期限の変更、ユーザーの削除、接続元の制限の変更の 4 つです。接続元の制限はユーザーごとに管理コマンドで指定し、信頼するプロキシを指定した場合だけ `X-Forwarded-For` を読みます。あわせて、トークンの接頭辞を `alm_` から `awm_` に変えます (旧い接頭辞は受け付けません)。信頼するプロキシの細部は継続案件で確認中です。 最終仕様 `../current/261208-remaining-backlog-design.md` を作成し、承認を受けました (2026-12-08)。状態は「対応中」です。 実装し、コミットしました (2026-12-08)。権限の区分 (member と admin)、管理のツール 4 つ、ユーザーごとの接続元の制限、`--trusted-proxy`、トークンの接頭辞 `awm_` です。実装のレビュー (Fable) で見つかった `X-Forwarded-For` のすり抜けは、継続案件の Q-034 で規則を見直して直しました。確認は、自動テストと WSL での手での確認 (継続案件の確認記録の 2 章) です。実在のリバース プロキシと Windows での手での確認は、未検証です。 未検証の 2 件は、`../current/261208-remaining-backlog-backlog.md` の BL-066 (実在のリバース プロキシ) と BL-067 (Windows での手での確認) へ転記しました (2026-12-08)。状態は「対応済み」です。

### 影響範囲とリスク

- **影響対象**: `internal/auth/`、`internal/store/users.go`、`internal/store/scope.go`、管理コマンド、`docs/ja/user-guide.md`、`docs/ja/reference.md`。
- **放置した場合のリスク**: (2) ユーザーごとに許可する操作を分けられません。(3) 想定外の接続元アドレスからのトークン利用を防げません。CLI の方式の登録のファイルを読める同じ OS ユーザーのプロセスは、そのトークンを使えます。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: トークンが漏れた場合は `user rotate` を使い、信頼できる利用者に限定して運用します。このサーバーで機密情報を扱わないでください。
- **恒久対応案**: 必要に応じて、(2) 権限の区分、(3) 接続元のアドレスによる制限の要求を整理し、設計します。
- **参考情報**: `docs/ja/user-guide.md` の「複数の利用者で使う」の「注意」、`docs/ja/cli-without-mcp.md` の「トークン」と「保存場所」。

## BL-035 検証の基盤の残り (画面の再現の細部、WSL ではない Linux ほか)

### 概要と問題点

- **現状の事象**: 検証の基盤 (`scripts/interactive/`) に、次の点が残っています。
    - (1) 許可の画面: WSL 以外の Linux では、許可の画面を観測していません。Windows の許可の画面は、Claude Code、Codex、agy (案件 `windows-joint-backlog` と並行案件 `kiro-windows`)、Grok (並行案件 `kiro-windows`)、Copilot CLI で、観測と応答を確認済みです。Windows の Grok は、Grok 1.0.98 で、作業フォルダーの外のファイルを読むコマンドを含む指示で許可の画面 (`(•) Yes, proceed`) を出し、定義 (`approvals`) に加えてあります。
    - (3) 端末の画面の再現に、細かな相違があります (行の端での折り返しの遅延、代替画面でのカーソルの保存、幅の広い文字の半分の上書き)。合成出力で再現しましたが、実機の判定への影響は確認されていません。
    - (9) WSL ではない Linux で確かめていません。
    - (13) Windows の Copilot CLI のシナリオ 5 で、画面の記録に会話の部分がなく `unverified` になったことが 1 回ありました (原因は分かっていません。案件 `windows-joint-backlog` の Windows の基盤シナリオでは再発していません)。
    - (17) 同じコマンドの許可の画面が続く場面への再応答は、作業フォルダーの外のパスを読むコマンドで実機で確認しましたが、読み取りだけのコマンドで許可の画面が連続する場面は、実機で起きていません。
- **本来あるべき姿**: CLI の版や環境が変わっても、基盤の直しが少なく済み、結果を誤って記録せず、すべての対象環境で確認できています。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ。
- **今回の見送り理由**: (9) と (1) の WSL 以外の Linux は、利用者の判断で環境を用意せず先送りしました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。(3)、(13)、(17) は、対処の条件が起きていないため、今回の候補にしていません。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、残った部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` では、(7) の実機のシナリオ 6 (WSL と Windows の Codex、Copilot CLI、agy、Kiro CLI。トークンの残りなし)、時間切れでのプロセスのツリーの終了の Windows 分 (基盤を `taskkill /T /F` で子孫まで終了させる形に直して確認。LADR-016)、Windows の Claude Code、Codex、agy の許可の画面 (Claude Code の `PowerShell command` の見出しを定義に追加) を対応しました (確認記録の 6 章、12 章、23 章)。それ以前の経緯は、対策元の同じ課題 ID にあります。 案件 `windows-joint-backlog` の W-24 では、Windows の Grok 1.0.104 が、`--permission-mode default` での `hostname` と作業フォルダーの中への書き込みのどちらでも許可の画面を出さず、Windows の Grok の画面を観測できませんでした (確認記録の 23 章)。並行案件 `kiro-windows` は、Grok 1.0.98 を `--permission-mode default` で起動し、`hostname; Get-Content C:\Windows\win.ini -TotalCount 1` を指示して許可の画面 (`(•) Yes, proceed`。選択中の印が `•`) を観測し、定義に加えて、応答した画面 1 で完了しました (確認記録 `../past/261202-kiro-windows-validation.md` の 5 章)。このため、Windows の Grok の許可の画面は解消済みとし、この項目の残りから除きました (2 つの案件の記録の統合、2026-12-06)。並行案件 `kiro-windows` の時間切れでのプロセスのツリーの終了の確認 (Windows、6 つの CLI の 12 件、同 6 章) と、Claude Code の `PowerShell command` の定義の追加も、この案件の結果と一致しています。 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/` (`terminal.py`、`screen.py`、`agents.py`、`scenarios/`)、`scripts/interactive/tests/`、`docs/ja/interactive-verification.md` の検証済みの範囲と制限事項。製品 (サーバー) には影響しません。
- **放置した場合のリスク**: WSL 以外の Linux の CLI の許可の画面の文字列が定義と異なる場合に、許可の画面に応答できずに時間切れになるか、`unverified` を記録します。画面描画や起動条件が変わった環境で、まれに誤った値を記録します。

### 推奨される対応策

- **恒久対応案**: (1) WSL 以外の Linux で、各 CLI を許可を求める設定で起動し、画面の文字列とキーを観測して、定義と異なれば定義と自己試験に加えます。実機で観測した値だけを定義に書きます。Grok で画面が出ない場合は、並行案件 `kiro-windows` と同じく、作業フォルダーの外のファイルを読むコマンドを指示に含めます。(3) 端末の再現の不一致が実機のシナリオの判定に影響した場合に修正します。(9) WSL ではない Linux (ディストリビューション、CPU、Python の版を記録) で基盤の自己試験とシナリオ 1 から 6 を実行します。(13) 再発したときに、端末の出力の全体を保存して調べます。(17) 読み取りだけのコマンドで許可の画面が連続する場面が実機で起きたときに、再応答の記録を確かめます。
- **参考情報**: 確認記録 `../past/261205-windows-joint-backlog-validation.md` の 23 章、並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 5 章と 6 章、`docs/ja/interactive-verification.md` の検証済みの範囲 (「Windows での、Claude Code、Codex、Grok、agy の、シェルのコマンドの許可の画面への応答」の行) と制限事項。

## BL-040 agy の開発元への報告の送信 (閉じられた MCP の接続の後にツールを呼べない)

### 概要と問題点

- **現状の事象**: 状態を持つ MCP の受け口 (Streamable HTTP のセッション) のサーバーが、要求のないセッションを閉じた後、またはサーバーを起動し直した後に、実行中の agy の 1 回目の指示で、モデルがツールを呼ばずに「ツールが使えない」と答えることがあります。agy 1.5.25 でも再現しました (1 回目の指示で受信したのは、WSL で 6 回中 2 回、Windows で 6 回中 5 回)。開発元への報告の文面 (英語) は、1.5.25 の結果で更新済みですが、送っていません。
    - この製品では、案件 `windows-joint-backlog` で状態を持たない受け口と参加の鍵の方式に変わり、agy 1.5.25 は、参加が時間で終わった後とサーバーの起動し直しの後の両方で、WSL と Windows の各 6 回中 6 回、1 回目の指示の中で参加し直して受信しました。この製品の使い方での影響は解消しています。
- **本来あるべき姿**: agy が、MCP のセッションが閉じられた後に新しいセッションを作り、1 回目の指示からツールを呼べます。開発元に現象が伝わっています。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `connection-guidance` の前提調査で判明)。
- **今回の見送り理由**: 外部への送信は利用者の操作です。利用者の判断で、文面を最新の結果に更新し、今回は送らないことにしました (検討用 Markdown の Q-012、簡易 ADR の LADR-006)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、送信の部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` での再確認の結果は、確認記録 `../past/261205-windows-joint-backlog-validation.md` の 11 章 (WSL) と 22 章 (Windows)、更新した文面は 21.2 にあります。利用ガイドと `SKILL.md` の agy の注意は、新しい方式での結果に合わせて書き換え済みです。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` は、状態を持つ受け口のサーバーで、Windows の agy 1.5.22 を、閉じられた接続の後とサーバーの起動し直しの後の各 3 回確かめ、6 回とも 1 回目の指示で参加し直して受信しました (確認記録 `../past/261202-kiro-windows-validation.md` の 7 章)。WSL の 1.5.22 の確認と開発元への報告を残して、`../past/261202-kiro-windows-backlog.md` へ転記していました。案件 `windows-joint-backlog` の agy 1.5.25 の確認 (状態を持つ受け口で、1 回目の指示で受信したのは WSL で 6 回中 2 回、Windows で 6 回中 5 回) で、現象は続いていることが分かっています。この製品での影響は新しい方式で解消したため、残りは報告の送信だけとして、この項目にまとめました (2 つの案件の記録の統合、2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: この製品の利用者への影響は、新しい方式で解消しています。agy を、状態を持つ受け口のほかの MCP サーバーで使う利用者に影響します。
- **放置した場合のリスク**: agy の不具合が開発元に伝わらず、直らないままになる可能性があります。この製品の側のリスクは小さいと見込みます。

### 推奨される対応策

- **恒久対応案**: 利用者が、確認記録の 21.2 の文面を確認し、agy の開発元の窓口 (Issue など) へ送ります。送る前に、最新の agy の版で現象が続いているかを確かめる場合は、確認記録の 11 章の手順 (現行の方式の実行ファイルは、変更前のコミットからビルド) を使います。直ったことが分かった場合は、送らずに解消とします。
- **参考情報**: 確認記録 `../past/261205-windows-joint-backlog-validation.md` の 11 章、21.2、22 章。並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 7 章。`../past/261125-backlog-followup-validation.md` の 1 章 (元の文面)。

## BL-051 Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告の送信、インストーラー版での確認)

### 概要と問題点

- **現状の事象**: Windows の Codex は、シェルのコマンドを、`PATH` で最初に見つかる `pwsh` (なければ `powershell.exe` 5.1) で包んで実行します。`pwsh` が Microsoft Store 版の PowerShell 7 (`WindowsApps` の下の実行エイリアス) だと、サンドボックスの中 (`-s read-only`、`-s workspace-write`) から起動できず (`CreateProcessAsUserW failed: 5`)、プロフィールが空になります。回避の手順 (`PATH` から `WindowsApps` を外し、`System32` を Git for Windows の `usr\bin` より先に置く) は確かめ、利用ガイドに書いてあります (Codex 0.174.0 で `hostname` が 3 回中 3 回成功)。残っているのは、(1) 開発元への報告の送信 (文面は作成済み、未送信) と、(2) インストーラー版の PowerShell 7 が `PATH` にある環境で同じ現象が起きないかの確認です。
- **本来あるべき姿**: Codex のサンドボックスが Store 版の PowerShell 7 でも動くか、Codex がシェルを選べるようになっています。インストーラー版の PowerShell 7 での動作が確かめてあり、利用ガイドに書いてあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `windows-verification` の Windows の確認)。
- **今回の見送り理由**: (1) 外部への送信は利用者の操作です。利用者の判断で、文面を作成し、今回は送らないことにしました (検討用 Markdown の Q-013、簡易 ADR の LADR-008)。(2) Windows 側の PowerShell 7 は Microsoft Store 版だけで、インストーラー版の用意は利用者の判断で先送りしました (Q-011、Q-017、LADR-011)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、(1) の送信と (2) を転記しました (2026-12-06)。案件 `windows-joint-backlog` で、(3) `System32` を先に置いた `PATH` での `hostname` を確かめ (確認記録 `../past/261205-windows-joint-backlog-validation.md` の 20 章)、報告の文面を作成しました (同 21.1)。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも、(3) を Codex 0.172.0 で確かめ (`-s read-only` と `-s workspace-write` の各 3 回。確認記録 `../past/261202-kiro-windows-validation.md` の 9 章)、(1) と (2) を `../past/261202-kiro-windows-backlog.md` へ転記していました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` (全体管理文書 `../current/261208-remaining-backlog-overview.md`、検討 ID `remaining-backlog`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 インストーラー版の PowerShell 7 の確認は、利用者の指示で、Hyper-V の仮想マシンで行います。 合意した方針 (2026-12-08、継続案件の簡易 ADR の LADR-005): 仮想マシン `test-bed` (SSH) にインストーラー版の PowerShell 7、Node.js、Codex を入れて確かめ、結果を報告の文面に反映します。報告の送信は残課題に残します。 最終仕様 `../current/261208-remaining-backlog-design.md` を作成し、承認を受けました (2026-12-08)。状態は「対応中」です。 (2) を確かめました (2026-12-08、継続案件の確認記録 `../current/261208-remaining-backlog-validation.md` の 1 章)。同じ仮想マシンでの Store 版との比較と、ホストでの切り分けにより、失敗の条件は、サンドボックスの中のシェルが Store 版の PowerShell 7 で、Codex の起動元がパッケージ ID を持つ (Store 版の `pwsh` の中で起動した) 場合か、サンドボックスの方式が `elevated` の場合と分かりました。インストーラー版の PowerShell 7 と Windows PowerShell 5.1 は、デスクトップのセッションならどの条件でも起動できました。利用ガイドの注意と検証済みの範囲を直し、報告の文面を作り直しました (同 1.10)。残るのは (1) の送信だけで、継続案件の残課題一覧へ転記します。 `../current/261208-remaining-backlog-backlog.md` の BL-051 へ転記しました (2026-12-08)。状態は「対応済み」です。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` のプロフィールの節の注意、困ったときの確認、検証済みの範囲 (「Windows で動く Codex のサンドボックスの中でのプロフィールの申告」の行)。
- **放置した場合のリスク**: Store 版の PowerShell 7 を使う Windows の利用者は、`PATH` を変えない限り、サンドボックスの中の Codex でリポジトリやブランチのスコープを使えません。インストーラー版の利用者に同じ注意が必要かが分かりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: Codex を起動するときの `PATH` から `WindowsApps` を外し、`System32` を Git for Windows の `usr\bin` より先に置きます (利用ガイドの注意)。
- **恒久対応案**: (1) 利用者が、確認記録の 21.1 の文面を確認し、Codex の開発元へ送ります。(2) インストーラー版 (MSI) の PowerShell 7 を入れた Windows の環境で、`codex exec --skip-git-repo-check -s read-only` に `hostname` を実行させ (3 回)、結果を利用ガイドの検証済みの範囲と注意に反映します。
- **参考情報**: 確認記録 `../past/261205-windows-joint-backlog-validation.md` の 20 章、21.1。`../past/261125-backlog-followup-validation.md` の 3 章。

## Kiro CLI native Linux WSL 以外の Linux での K-01〜K-12 と基盤シナリオの評価

### 概要と問題点

- **現状の事象**: Kiro CLI の評価 (K-01〜K-12 と基盤シナリオ) は、Linux x86_64 (WSL 2) と Windows 11 (PowerShell) で行いました。WSL 以外の Linux では未検証です。案件 `windows-joint-backlog` で、K-11 (接続の回復) と K-12 (CLI の方式) は新しい方式 (BL-036) の仕様に変わりました。
- **本来あるべき姿**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して実機で評価し、`docs/ja/user-guide.md` の検証済みの範囲に反映してあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `wsl-backlog` の Kiro CLI の評価)。
- **今回の見送り理由**: WSL 以外の Linux の実機が必要です。利用者の回答 (「一旦先送りする。backlogには残す。」) で、環境を用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` と `docs/ja/cli-without-mcp.md` の Kiro CLI の検証済みの範囲。
- **放置した場合のリスク**: WSL 以外の Linux の Kiro CLI で、同じ結果になるかが分かりません (Windows で K-02、K-03 が WSL と異なる結果になったため、環境による差はありえます)。

### 推奨される対応策

- **恒久対応案**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して、K-01〜K-12 (K-11、K-12 は新しい方式) と基盤シナリオ 1 から 6 を評価します。BL-035 (9)、BL-056 の切り分けと同じ環境で行うと効率的です。
- **参考情報**: `../past/261129-wsl-backlog-validation.md`、確認記録 `../past/261205-windows-joint-backlog-validation.md` の 24 章。

## BL-054 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある

### 概要と問題点

- **現状の事象**: Windows 11 で、基盤 (`verify.py run --agents kiro`) のシナリオ 1〜6 を続けて実行したところ、シナリオ 6 (`token-stopped`) の開始の表示の後、5 分以上進まず、`result.json` を書かないまま止まりました (1 回)。確認用フォルダーには、専用 agent 設定、トークンの残りの走査の前後のファイル (`before.txt`、`after.txt`)、サーバーのログが残っていました。シナリオ 6 だけを実行し直すと、約 60 秒で `done` になりました。止まったときの基盤の Python のプロセスは、確認の時点で残っていませんでした。
- **本来あるべき姿**: シナリオ 6 が、時間の上限までに結果を書いて終わるか、止まった理由を `reason` に書いて `unverified` になります。

### 経緯と見送り理由

- **摘出契機**: 並行案件 `kiro-windows` の Kiro CLI Windows の評価 (確認記録 `../past/261202-kiro-windows-validation.md` の 4.1)。
- **今回の見送り理由**: 1 回だけで、実行し直すと再現しませんでした。原因を調べるには、止まったときの端末の出力とプロセスの状態が要りますが、記録していません。並行案件 `kiro-windows` の最終仕様に、この調査は含まれません。
- **継続作業での経緯と対処**: 並行案件 `kiro-windows` で追加し、その残課題一覧 `../past/261202-kiro-windows-backlog.md` の同じ課題 ID に記録されていました。2 つの案件の記録の統合で、同じ課題 ID のまま、この文書へ転記しました (2026-12-06)。案件 `windows-joint-backlog` の Windows の基盤シナリオ (新しい方式、Kiro CLI 3.8.2) では、シナリオ 6 は結果を書いて終わっています (確認記録 `../past/261205-windows-joint-backlog-validation.md` の 12 章)。 継続案件 `261208-remaining-backlog` では対象外とし (同案件の簡易 ADR の LADR-001)、`../current/261208-remaining-backlog-backlog.md` へ同じ課題 ID で転記しました (2026-12-08)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`。製品には影響しません。
- **放置した場合のリスク**: 続けて実行する確認で、Kiro CLI のシナリオ 6 の結果が欠け、後続の CLI の確認も始まりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 止まった場合は、`--scenarios 6` で実行し直します。
- **恒久対応案**: 再発したときに、基盤のプロセスのスタック (`py-spy dump` など) と Kiro の子プロセスの状態を記録して原因を調べます。`after.txt` があるため、止まった位置は、トークンの走査の後 (結果の書き出しまたは後片付け) と見込まれます。
- **参考情報**: 並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 4.1。

## BL-060 名前を agents-watercooler-mcp に変える

### 概要と問題点

- **現状の事象**: 製品の名前を、場所だけを表す旧名から `agents-watercooler-mcp` に変える課題です。名前は、Go のモジュールのパス (`github.com/hondarer/agents-watercooler-mcp`)、GitHub のリポジトリ、実行ファイル、各 CLI への登録の名前 (`agents-watercooler`。ツールは `mcp__agents-watercooler__...` の形で許可の設定に現れる)、ツールの名前の接頭辞 (`watercooler_join`、`watercooler_help`、`watercooler_info`、`watercooler_who`)、環境変数 (`AGENTS_WATERCOOLER_*`)、理由のコードのキー (`agents-watercooler-mcp/reason`)、CLI の方式の保存場所、スキル (`agents-watercooler-connect`、`agents-watercooler-cli`)、検証の基盤の定義、`docs/ja/` に現れます (`docs/prompts/` を除くリポジトリの 95 個のファイル)。
- **本来あるべき姿**: 利用者の提案は `agents-watercooler-mcp` です。watercooler (給水器の周りの雑談) は井戸端会議の意味で、持ち場の違うエージェント同士が声を掛け合う場という製品の性格を、場所だけを表す旧名より具体的に伝えます。`agents` を残すことで、エージェントのための場であることも示します。

### 経緯と見送り理由

- **摘出契機**: 案件 `agent-backlog` の作業中に、利用者が提案しました (「watercooler-mcp に名前を変えたい。井戸端会議という意味である。」、その後「agents-watercooler-mcp がよいかと思う　backlogに」、2026-12-06 15:18)。
- **今回の見送り理由**: 影響がリポジトリの全体と利用者の手元の設定 (CLI への登録、許可の設定、環境変数、保存場所) に及ぶため、案件 `agent-backlog` (Windows の確認の途中) には含めず、別の案件で扱うことにしました (利用者の指示「backlogに」)。
- **継続作業での経緯と対処**: 継続案件 `261206-rename-watercooler` (全体管理文書 `../past/261206-rename-watercooler-overview.md`、検討用 Markdown `../past/261206-rename-watercooler-discussion.md`、最終仕様 `../past/261206-rename-watercooler-design.md`) で対策しています (2026-12-06)。状態は「対応済み」です。リポジトリ名の変更 (実施済み) と CI の確認の後に、案件の記録を `docs/prompts/past` へ移しました。合意した方針: 名前は `agents-watercooler-mcp`、登録名・環境変数・スキル・保存場所・ツール名 (`watercooler_*`)・識別子をすべて新名に揃え、旧名は読まない完全な移行 (まだ実用化しておらず、旧名に依存する利用者はいない)、Go のモジュールのパスと GitHub のリポジトリ名も変更 (リポジトリ名の変更は、事前承認の下で、作業の最後に実行)、確認は自己試験・CI・WSL の実機 (Windows は未検証として、`261206-codex-trust-backlog.md` の BL-064 へ引き継ぎ)。公開の名前の調査で、機能の近い別の製品 (`agent-watercooler`) が見つかりましたが、このまま進め、README に区別を 1 文書きます。公開済みのスキーマのスクリプトは、この案件に限って編集し、既存のデータベースは作り直します。

### 影響範囲とリスク

- **影響対象**: 上の「現状の事象」のすべて。GitHub のリポジトリの名前の変更 (旧 URL からの転送の扱い)、利用者の CLI の登録のし直し、許可の設定の書き換え。
- **放置した場合のリスク**: 機能への影響はありません。利用者が増えるほど、名前の変更の負担が大きくなります。
- **注意点**: 英語の watercooler talk は、仕事と関係のない雑談の意味で使われることが多く、作業の調整の機能 (ルーム、リポジトリとブランチの範囲、メモリ、トークンの管理) が軽く見られるおそれがあります。

### 推奨される対応策

- **恒久対応案**: agree-before-implement で別の案件として始め、次を 1 問ずつ決めます。(1) 新しい名前 (`agents-watercooler-mcp` で確定か。重なりの調査を行うか)。(2) 各 CLI への登録の名前とツールの名前の接頭辞 (旧来の接頭辞を変えるか)。(3) 旧名との互換 (旧環境変数と保存場所をしばらく読むか、一度に切り替えるか)。(4) Go のモジュールのパスと GitHub のリポジトリの名前を変えるか。(5) 文書と `docs/prompts/` の過去の記録の扱い (過去の記録は変えない)。変更の後は、6 つの CLI の登録と基盤のシナリオで確かめます。
- **参考情報**: `internal/tools/help.go` (使い方の正本)、`go.mod`、`.agents/skills/`、`scripts/interactive/harness/agents.py`、`docs/ja/`。

## BL-061 検証の基盤の Codex の定義に Git のリポジトリで出る信頼の画面がなく、CLI の信頼の記録が確認の後に残る

### 概要と問題点

- **現状の事象**: Codex 0.174.0 は、新しい Git のリポジトリで「Trust this folder? ... 1. Trust and continue」の画面を出します。検証の基盤の Codex の定義 (`scripts/interactive/harness/agents.py` の `dialogs`) にはこの画面がなく、基盤は画面が開いたまま Codex を準備済みとみなし、指示の文が画面に取り込まれて、ツールを呼ばずに終わります。画面に応答すると、Codex の利用者の設定ファイルに、そのフォルダーを信頼する記録が書かれます。基盤のシナリオの作業フォルダーは Git のリポジトリでないため、今のシナリオでは画面は出ません。
- **本来あるべき姿**: 基盤が、Git のリポジトリの作業フォルダーでも Codex を動かせ、確認の後に、確認用のフォルダーを指す信頼の記録 (Codex、Claude Code、agy) が利用者の設定に残りません。

### 経緯と見送り理由

- **摘出契機**: 案件 `agent-backlog` の W-16 (候補 C の後のプロフィールの申告の確認) で判明しました (確認記録 `261206-agent-backlog-validation.md` の 14.3)。確認で加わった 2 件の記録は、利用者の判断で W-21 で取り除きました (簡易 ADR の LADR-007)。Claude Code と agy にも、基盤が対話の画面で信頼の画面に応答したことで、確認用の一時フォルダーの記録が以前の案件の分を含めて残っていたため、W-21 で取り除きました (同)。
- **今回の見送り理由**: 基盤 (`scripts/interactive/`) は、この案件で変えない範囲です (最終仕様の 10.1)。

- **継続作業での経緯と対処**: 継続案件 `261206-codex-trust` (全体管理文書 `261206-codex-trust-overview.md`、検討用 Markdown `261206-codex-trust-discussion.md`、最終仕様 `261206-codex-trust-design.md`) で対策しています (2026-12-06)。状態は「対応済み」です。Codex の部分: 対話の画面の起動に、作業フォルダーを信頼する起動の指定 (`folder_args`) を付け、`dialogs` に「Trust this folder?」を加え、自己試験を 5 件加えました (全 81 件、WSL で合格)。実機 (WSL 2、Codex 0.174.0) で、Git のリポジトリで画面が出ず、`config.toml` に差分がないことと、指定を外した場合に画面へ応答して準備済みになることを確かめました。続けて、Claude Code と agy を対象に加えました (簡易 ADR の LADR-002、LADR-007)。実機の観測で、agy は `--settings` の `trustedWorkspaces` で画面が出ず記録も書かれず、Claude Code は記録を書かずに画面を出さない指定がないことが分かりました。対処は、agy の対話の起動に `trustedWorkspaces` を含む設定のファイルを渡し (`folder_settings`)、Claude Code は今のまま画面に応答することです。実機 (WSL 2、agy 1.5.25、Claude Code 2.1.337) で、agy は画面が出ず `settings.json` に差分がないこと、指定を外すと画面へ応答して準備済みになること、Claude Code は画面に応答して準備済みになることを確かめました (自己試験は全 84 件、WSL で合格)。方針は (Claude Code の記録が残ることは、試験機だけの内容で製品の問題ではないため、残課題にしません。LADR-008)。Windows の実機の確認は、継続案件の `261206-codex-trust-backlog.md` の BL-064 へ、CI の結果は BL-065 へ転記しました。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/agents.py` の Codex の定義、Git のリポジトリを作業フォルダーにする今後のシナリオ。
- **放置した場合のリスク**: Git のリポジトリを使うシナリオを足した場合に、Codex だけ指示が届かず失敗し、Codex の利用者の設定に確認用のフォルダーの記録が残ります。

### 推奨される対応策

- **恒久対応案**: Codex の定義の `dialogs` に「Trust this folder?」の画面と応答を加えます。応答で書かれる信頼の記録を、確認の後に取り除く (または記録を書かない起動の指定を使う) 仕組みを、利用者の設定ファイルのほかの行を変えない形で加えます。基盤の自己試験を加えます。
- **参考情報**: `scripts/interactive/harness/agents.py`、確認記録の 14.3。

## BL-062 この案件の変更の、GitHub Actions の CI の結果の未確認

### 概要と問題点

- **現状の事象**: この案件の変更 (`internal/watercoolercli/profile.go` の値の整え方、`internal/tools/watercooler.go` の `watercooler_join` の説明文、試験、文書) は、WSL (`go vet ./...` の `GOOS=windows`・`GOOS=darwin` を含む、`go test -race ./...`、基盤の自己試験) と Windows (`go vet ./...`、`go test ./...`、基盤の自己試験) で通りましたが、コミットとプッシュをしていないため、GitHub Actions の CI (`ubuntu-latest`、`windows-latest`、`macos-latest`) の結果を確かめていません。`docs/ja/cli-without-mcp.md` の「プロフィールの値の前後の空白と改行の除去」の行は、CI の分を未検証と書いています。
- **本来あるべき姿**: プッシュの後の CI が 3 つの OS で通り、文書の CI の分が検証済に書き換えてあります。

### 経緯と見送り理由

- **摘出契機**: 最終仕様の 10.2 (CI の結果を方法に含む行は、プッシュの後の CI を確かめてから検証済と書く)。
- **今回の見送り理由**: コミットとプッシュは、利用者の指示があった場合だけ行います。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の全ジョブ、`docs/ja/cli-without-mcp.md` の検証済みの範囲。
- **放置した場合のリスク**: macOS だけで起きる失敗 (偽のコマンドを使う `TestCollectProfileTrimsValues` など) に気付けません。

### 推奨される対応策

- **恒久対応案**: 利用者の指示でコミットとプッシュをした後、`gh run list` と `gh run view` で CI の 3 つの OS の結果を確かめ、通った場合は文書の CI の分を検証済に書き換えます。
- **参考情報**: 最終仕様 `261206-agent-backlog-design.md` の 10.2、11 章。
- **対処の結果**: `main` へのプッシュの後の CI で、`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build` がすべて成功しました。`docs/ja/cli-without-mcp.md` の「プロフィールの値の前後の空白と改行の除去」の行を検証済に書き換えました。
