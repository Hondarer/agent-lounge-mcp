<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-09 05:38:05 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-proxy-harness-followup-overview.md` (全体管理文書)、`261208-proxy-harness-followup-design.md` (最終仕様)、`261208-proxy-harness-followup-discussion.md` (検討用 Markdown)、`261208-proxy-harness-followup-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: この残課題一覧を対策する継続作業が開始された場合は、その全体管理文書・検討用 Markdown・最終仕様・残課題一覧のパスを追記します。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時 (全体管理文書と検討用 Markdown の作成時) から検討・設計・実装・整理の各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新することを原則とします。また、フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記し、最新作業の backlog を見れば残件が把握できるようにしてください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261208 プロキシと基盤の続き 残課題一覧

ファイル名: `261208-proxy-harness-followup-backlog.md`

## 案件の識別

案件名: `proxy-harness-followup` (プロキシと基盤の続き)  
作成日: `2026-12-09`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に潜在的な問題や別問題として判明したものの、今回は対策しなかった最終的な残渣 (残課題) を記録したものです。作業期間中は気付いた時点で随時追記し、設計および実装・検証作業がすべて完了した後に、再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は整理時に除外しています。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。また、フェーズ分けした対策で未対処の項目がある場合は、最新作業の backlog にも転記します。各項目はチケット管理システム (GitHub Issues、Jira など) への起票にそのまま利用できる詳細度・具体性で記載されています。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-030 | 未検証の構成 (物理的に別のマシンからの接続) | 過去 backlog からの転記 | 中 | 未着手 |
| BL-035 | 検証の基盤の残り (WSL ではない Linux) | 過去 backlog からの転記 | 低 | 未着手 |
| Kiro CLI native Linux | WSL 以外の Linux での Kiro CLI の評価 | 過去 backlog からの転記 | 中 | 未着手 |
| BL-054 | 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある | 過去 backlog からの転記 (一部対応) | 低 (基盤だけ) | 未着手 |

## BL-030 未検証の構成 (物理的に別のマシンからの接続)

### 概要と問題点

- **現状の事象**: 他のマシンからの接続は、同じマシンの Windows から WSL のアドレスへの接続、WSL から同じマシンの Windows の側のサーバーへの接続、および WSL の podman で前段に nginx を置いた HTTPS 構成で確認しました。物理的に別のマシンからの接続は、未検証です。サーバーは、案件 `windows-joint-backlog` で状態を持たない受け口 (要求ごとの HTTP) に変わったため、リバース プロキシを挟んだ場合の、長い待ち受け (`chat_inbox` の `wait_seconds`) と要求の終了による打ち切りの動作も、新しい方式では未確認です。
- **本来あるべき姿**: 物理的に別のマシンから接続する構成 (リバース プロキシによる HTTPS 構成を含む) が、実機で検証済みになります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は前提検討時の見送り。Q-006、Q-010)。
- **今回の見送り理由**: 物理的に別のマシンとネットワーク環境の用意には利用者の準備が要ります。案件 `windows-joint-backlog` では、利用者の回答 (「一旦先送りする。backlogには残す。」) で、別のマシンを用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯 (サーバー自身の HTTPS の取り下げを含む) は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `../past/261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): nginx 経由の待ち受けと中断の確認はこの継続案件で行い、物理的に別のマシンからの接続は未検証のまま継続案件の残課題一覧に残します (ほかの課題が片付いた後に利用者が企画)。 最終仕様 `261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 nginx (podman) 経由の待ち受けの受信と、待ち受け中にクライアントを止めたときの待ち受けの解放 (`/healthz` の `waiting` が戻ること)、Claude Code の参加を、WSL で確かめました (継続案件の確認記録の 2.3)。物理的に別のマシンからの接続は未検証のままで、継続案件の残課題一覧に転記します。 この案件では、nginx (podman) 経由の待ち受けの受信と、待ち受け中にクライアントを止めたときの待ち受けの解放、Claude Code の参加を WSL で確かめました (確認記録 `261208-proxy-harness-followup-validation.md` の 2.3)。物理的に別のマシンからの接続は、利用者がほかの課題の後に企画するため、未検証のまま対策元 `../past/261208-remaining-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-09、簡易 ADR `261208-proxy-harness-followup-lightadr.md` の LADR-002)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の「検証済みの範囲」と「リバース プロキシで HTTPS にする」、`internal/server/` (`Host` の検査、要求の終了の検出)、`internal/config/`。
- **放置した場合のリスク**: 物理的に別のマシンとの間やリバース プロキシ経由で、待ち受けの応答や、利用者の中断による打ち切りが、プロキシの設定 (バッファリング、時間制限、上流の接続の保持) で期待どおりに動かない場合に、気付けません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 信頼できるネットワーク (社内のネットワーク、VPN) の中だけで使い、HTTPS が必要な場合は前段にリバース プロキシを置きます。
- **恒久対応案**: 物理的に別のマシンから `--allow-remote` のサーバー (および前段にリバース プロキシを置いた HTTPS 構成) へ接続し、参加、メッセージのやりとり、待ち受け、待ち受けの中断 (`/healthz` の `waiting` が戻ること) を実機で確認して、`docs/ja/user-guide.md` の「検証済みの範囲」に反映します。
- **参考情報**: `docs/ja/reference.md` の「認証」と「制限事項」、`docs/ja/user-guide.md` の「リバース プロキシで HTTPS にする」と「WSL から Windows の側のサーバーに接続する」。

## BL-035 検証の基盤の残り (WSL ではない Linux)

### 概要と問題点

- **現状の事象**: 検証の基盤 (`scripts/interactive/`) に、次の点が残っています。
    - (1) 許可の画面: WSL 以外の Linux では、許可の画面を観測していません。Windows の許可の画面は、Claude Code、Codex、agy (案件 `windows-joint-backlog` と並行案件 `kiro-windows`)、Grok (並行案件 `kiro-windows`)、Copilot CLI で、観測と応答を確認済みです。Windows の Grok は、Grok 1.0.98 で、作業フォルダーの外のファイルを読むコマンドを含む指示で許可の画面 (`(•) Yes, proceed`) を出し、定義 (`approvals`) に加えてあります。
    - (9) WSL ではない Linux で確かめていません。
- **本来あるべき姿**: CLI の版や環境が変わっても、基盤の直しが少なく済み、結果を誤って記録せず、すべての対象環境で確認できています。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ。
- **今回の見送り理由**: (9) と (1) の WSL 以外の Linux は、利用者の判断で環境を用意せず先送りしました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、残った部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` では、(7) の実機のシナリオ 6 (WSL と Windows の Codex、Copilot CLI、agy、Kiro CLI。トークンの残りなし)、時間切れでのプロセスのツリーの終了の Windows 分 (基盤を `taskkill /T /F` で子孫まで終了させる形に直して確認。LADR-016)、Windows の Claude Code、Codex、agy の許可の画面 (Claude Code の `PowerShell command` の見出しを定義に追加) を対応しました (確認記録の 6 章、12 章、23 章)。それ以前の経緯は、対策元の同じ課題 ID にあります。 案件 `windows-joint-backlog` の W-24 では、Windows の Grok 1.0.104 が、`--permission-mode default` での `hostname` と作業フォルダーの中への書き込みのどちらでも許可の画面を出さず、Windows の Grok の画面を観測できませんでした (確認記録の 23 章)。並行案件 `kiro-windows` は、Grok 1.0.98 を `--permission-mode default` で起動し、`hostname; Get-Content C:\Windows\win.ini -TotalCount 1` を指示して許可の画面 (`(•) Yes, proceed`。選択中の印が `•`) を観測し、定義に加えて、応答した画面 1 で完了しました (確認記録 `../past/261202-kiro-windows-validation.md` の 5 章)。このため、Windows の Grok の許可の画面は解消済みとし、この項目の残りから除きました (2 つの案件の記録の統合、2026-12-06)。並行案件 `kiro-windows` の時間切れでのプロセスのツリーの終了の確認 (Windows、6 つの CLI の 12 件、同 6 章) と、Claude Code の `PowerShell command` の定義の追加も、この案件の結果と一致しています。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `../past/261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): (1) と (9) は未検証のまま継続案件の残課題一覧に残します。(3)、(13)、(17) は残課題から外して再発を待ちます。(3) の文書の記載は、再現する既知の制約として残します (継続案件の LADR-004)。 この案件では、(1) と (9) を未検証のまま残し、(3)、(13)、(17) を残課題から外しました ((3) の文書の記載は既知の制約として残します。簡易 ADR `261208-proxy-harness-followup-lightadr.md` の LADR-002、LADR-004)。(1) と (9) を、対策元 `../past/261208-remaining-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-09)。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/` (`terminal.py`、`screen.py`、`agents.py`、`scenarios/`)、`scripts/interactive/tests/`、`docs/ja/interactive-verification.md` の検証済みの範囲と制限事項。製品 (サーバー) には影響しません。
- **放置した場合のリスク**: WSL 以外の Linux の CLI の許可の画面の文字列が定義と異なる場合に、許可の画面に応答できずに時間切れになるか、`unverified` を記録します。画面描画や起動条件が変わった環境で、まれに誤った値を記録します。

### 推奨される対応策

- **恒久対応案**: (1) WSL 以外の Linux で、各 CLI を許可を求める設定で起動し、画面の文字列とキーを観測して、定義と異なれば定義と自己試験に加えます。実機で観測した値だけを定義に書きます。Grok で画面が出ない場合は、並行案件 `kiro-windows` と同じく、作業フォルダーの外のファイルを読むコマンドを指示に含めます。(3) 端末の再現の不一致が実機のシナリオの判定に影響した場合に修正します。(9) WSL ではない Linux (ディストリビューション、CPU、Python の版を記録) で基盤の自己試験とシナリオ 1 から 6 を実行します。(13) 再発したときに、端末の出力の全体を保存して調べます。(17) 読み取りだけのコマンドで許可の画面が連続する場面が実機で起きたときに、再応答の記録を確かめます。
- **参考情報**: 確認記録 `../past/261205-windows-joint-backlog-validation.md` の 23 章、並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 5 章と 6 章、`docs/ja/interactive-verification.md` の検証済みの範囲 (「Windows での、Claude Code、Codex、Grok、agy の、シェルのコマンドの許可の画面への応答」の行) と制限事項。

## Kiro CLI native Linux WSL 以外の Linux での K-01〜K-12 と基盤シナリオの評価

### 概要と問題点

- **現状の事象**: Kiro CLI の評価 (K-01〜K-12 と基盤シナリオ) は、Linux x86_64 (WSL 2) と Windows 11 (PowerShell) で行いました。WSL 以外の Linux では未検証です。案件 `windows-joint-backlog` で、K-11 (接続の回復) と K-12 (CLI の方式) は新しい方式 (BL-036) の仕様に変わりました。
- **本来あるべき姿**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して実機で評価し、`docs/ja/user-guide.md` の検証済みの範囲に反映してあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `wsl-backlog` の Kiro CLI の評価)。
- **今回の見送り理由**: WSL 以外の Linux の実機が必要です。利用者の回答 (「一旦先送りする。backlogには残す。」) で、環境を用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `../past/261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): 未検証のまま継続案件の残課題一覧に残します。 この案件でも、WSL 以外の Linux の環境を用意せず、未検証のまま対策元 `../past/261208-remaining-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-09、簡易 ADR `261208-proxy-harness-followup-lightadr.md` の LADR-002)。Kiro CLI は、Windows で 3.9.0 に自動で更新されていました (確認記録 `261208-proxy-harness-followup-validation.md` の 5.3)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` と `docs/ja/cli-without-mcp.md` の Kiro CLI の検証済みの範囲。
- **放置した場合のリスク**: WSL 以外の Linux の Kiro CLI で、同じ結果になるかが分かりません (Windows で K-02、K-03 が WSL と異なる結果になったため、環境による差はありえます)。

### 推奨される対応策

- **恒久対応案**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して、K-01〜K-12 (K-11、K-12 は新しい方式) と基盤シナリオ 1 から 6 を評価します。BL-035 (9)、BL-056 の切り分けと同じ環境で行うと効率的です。
- **参考情報**: `../past/261129-wsl-backlog-validation.md`、確認記録 `../past/261205-windows-joint-backlog-validation.md` の 24 章。

## BL-054 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある

### 概要と問題点

- **現状の事象**: Windows 11 で、基盤 (`verify.py run --agents kiro`) のシナリオ 1〜6 を続けて実行したところ、シナリオ 6 (`token-stopped`) の開始の表示の後、5 分以上進まず、`result.json` を書かないまま止まりました (1 回)。確認用フォルダーには、専用 agent 設定、トークンの残りの走査の前後のファイル (`before.txt`、`after.txt`)、サーバーのログが残っていました。シナリオ 6 だけを実行し直すと、約 60 秒で `done` になりました。止まったときの基盤の Python のプロセスは、確認の時点で残っていませんでした。
- **本来あるべき姿**: シナリオ 6 が、時間の上限までに結果を書いて終わるか、止まった理由を `reason` に書いて `unverified` になります。止まった原因が分かり、直してあります。

### 経緯と見送り理由

- **摘出契機**: 並行案件 `kiro-windows` の Kiro CLI Windows の評価 (確認記録 `../past/261202-kiro-windows-validation.md` の 4.1)。
- **今回の見送り理由**: 1 回だけで、実行し直すと再現しませんでした。原因を調べるには、止まったときの端末の出力とプロセスの状態が要りますが、記録していません。並行案件 `kiro-windows` の最終仕様に、この調査は含まれません。
- **継続作業での経緯と対処**: 並行案件 `kiro-windows` で追加し、その残課題一覧 `../past/261202-kiro-windows-backlog.md` の同じ課題 ID に記録されていました。2 つの案件の記録の統合で、同じ課題 ID のまま、この文書へ転記しました (2026-12-06)。案件 `windows-joint-backlog` の Windows の基盤シナリオ (新しい方式、Kiro CLI 3.8.2) では、シナリオ 6 は結果を書いて終わっています (確認記録 `../past/261205-windows-joint-backlog-validation.md` の 12 章)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `../past/261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): 止まったときの証拠 (スタック) を残す仕組みと時間の上限をこの継続案件で入れます。 最終仕様 `261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 シナリオが `--stack-after` の秒数 (既定 1800) を過ぎると基盤のすべてのスレッドのスタックを `stack.txt` に書く仕組みと、シナリオ 6 のトークンの走査の 120 秒の上限 (打ち切った場合は `unverified` と途中までの結果) を加えました (コミット 76eaded、自己試験で確認)。Windows の 6 つの CLI のシナリオ 1 では止まったシナリオはなく、再発はまだ観測していません (2026-12-09)。 この案件では、シナリオが `--stack-after` の秒数 (既定 1800) を過ぎたときに基盤のすべてのスレッドのスタックを `stack.txt` に書く仕組みと、シナリオ 6 のトークンの走査の 120 秒の上限 (打ち切った場合は `unverified` と途中までの結果 `token_left_in_partial`) を加えました (コミット 76eaded、自己試験で確認)。Windows の 6 つの CLI のシナリオ 1 では止まったシナリオはなく、再発は観測していません。原因の調査は再発を待つため、対策元 `../past/261208-remaining-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-09)。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`。製品には影響しません。
- **放置した場合のリスク**: 続けて実行する確認で、Kiro CLI のシナリオ 6 の結果が欠け、後続の CLI の確認も始まりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 止まった場合は、`--scenarios 6` で実行し直します。
- **恒久対応案**: 再発したときに、そのシナリオのフォルダーの `stack.txt` (`--stack-after` の秒数を過ぎた時点の基盤のスタック) と Kiro の子プロセスの状態を記録して原因を調べます。`after.txt` があるため、止まった位置は、トークンの走査の後 (結果の書き出しまたは後片付け) と見込まれます。
- **参考情報**: 並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 4.1。
