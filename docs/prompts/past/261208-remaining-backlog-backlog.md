<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-09 05:38:16 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-remaining-backlog-overview.md` (全体管理文書)、`261208-remaining-backlog-design.md` (最終仕様)、`261208-remaining-backlog-discussion.md` (検討用 Markdown)、`261208-remaining-backlog-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: 継続案件 `261208-proxy-harness-followup` の `../current/261208-proxy-harness-followup-overview.md` (全体管理文書)、`../current/261208-proxy-harness-followup-discussion.md` (検討用 Markdown)、`../current/261208-proxy-harness-followup-design.md` (最終仕様)、`../current/261208-proxy-harness-followup-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時 (全体管理文書と検討用 Markdown の作成時) から検討・設計・実装・整理の各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新することを原則とします。また、フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記し、最新作業の backlog を見れば残件が把握できるようにしてください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261208 残課題の続き 残課題一覧

ファイル名: `261208-remaining-backlog-backlog.md`

## 案件の識別

案件名: `remaining-backlog` (残課題の続き)  
作成日: `2026-12-08`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に潜在的な問題や別問題として判明したものの、今回は対策しなかった最終的な残渣 (残課題) を記録したものです。作業期間中は気付いた時点で随時追記し、設計および実装・検証作業がすべて完了した後に、再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は整理時に除外しています。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。また、フェーズ分けした対策で未対処の項目がある場合は、最新作業の backlog にも転記します。各項目はチケット管理システム (GitHub Issues、Jira など) への起票にそのまま利用できる詳細度・具体性で記載されています。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-055 | Copilot CLI が、`key_unknown` の後に参加し直さないことがまれにある (開発元への報告の送信) | 過去 backlog からの転記 | 低 | 解消 (報告を送らないと決定。継続案件 `261208-proxy-harness-followup` の LADR-003) |
| BL-030 | 未検証の構成 (物理的に別のマシンからの接続) | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (継続案件 `261208-proxy-harness-followup` の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID) |
| BL-035 | 検証の基盤の残り (画面の再現の細部、WSL ではない Linux ほか) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (継続案件 `261208-proxy-harness-followup` の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID) |
| BL-040 | agy の開発元への報告の送信 (閉じられた MCP の接続の後にツールを呼べない) | 過去 backlog からの転記 | 低 | 解消 (報告を送らないと決定。継続案件 `261208-proxy-harness-followup` の LADR-003) |
| Kiro CLI native Linux | WSL 以外の Linux での Kiro CLI の評価 | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (継続案件 `261208-proxy-harness-followup` の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID) |
| BL-054 | 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある | 過去 backlog からの転記 | 低 (基盤だけ) | 次フェーズへ転記 (継続案件 `261208-proxy-harness-followup` の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID) |
| BL-051 | Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 の、開発元への報告の送信 | 過去 backlog からの転記 (一部対応) | 低 | 解消 (報告を送らないと決定。継続案件 `261208-proxy-harness-followup` の LADR-003) |
| BL-066 | BL-031 の接続元の制限の、実在のリバース プロキシでの確認 | 作業中摘出 | 低 | 解消 (継続案件 `261208-proxy-harness-followup`) |
| BL-067 | BL-031 の区分、接続元の制限、管理のツールの、Windows での手での確認 | 作業中摘出 | 低 | 解消 (継続案件 `261208-proxy-harness-followup`) |
| BL-068 | 検証の基盤が、Windows の Codex 0.174.0 の「Trust this folder?」に応答しないことがある | 作業中摘出 | 低 (基盤だけ) | 解消 (継続案件 `261208-proxy-harness-followup`) |

## BL-055 Copilot CLI が、`key_unknown` の後に参加し直さないことがまれにある (開発元への報告の送信)

### 概要と問題点

- **現状の事象**: Copilot CLI 1.0.121 は、参加が時間で終わった後とサーバーの起動し直しの後の `key_unknown` のエラーの後に、WSL 2 で 30 回中 29 回、Windows 11 で 6 回中 6 回、自分で `watercooler_join` を呼び直して受信しました。失敗した 1 回 (WSL 2、サーバーの起動し直しの後) は、`tools/list` を送った後に `agents-watercooler` のツールを 1 つも呼ばず、同じ名前で参加し直す指示や `watercooler_info` を呼ぶ指示でも呼ばず、ツールを使えないと答えました。画面のコマンド (`/env`) には、サーバーとツールが一覧にありました。ツールは見えていてモデルが使えないと判断したとみられますが、モデルにツールが渡っていなかった可能性は記録からは除けません。開発元への報告の文面 (英語) は作成済みで、送っていません。
- **本来あるべき姿**: 開発元が症状を把握し、Copilot CLI がツールの一覧にあるツールを、エラーの後も呼べることが保証されます。

### 経緯と見送り理由

- **摘出契機**: 対策元 `../past/261205-windows-joint-backlog-backlog.md` の BL-055 (案件 `windows-joint-backlog` の W-12 (b) で判明)。
- **今回の見送り理由**: 案件 `agent-backlog` で、WSL と Windows での再現 (確認記録 `../past/261206-agent-backlog-validation.md` の 5 章、8 章、14 章) と、開発元への報告の文面の作成 (同 15 章) を行いました。報告の送信は、外部への送信のため、この案件では行わない決定です (簡易 ADR の LADR-001)。失敗は 1 回だけで、サーバーの文の変更 (エラー文の候補 A、B) の対象の場面は見つかっていません (LADR-005)。

- **継続作業での経緯と対処**: 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 利用者の回答 (2026-12-08、継続案件の Q-004 の C) で、報告は送らないと決め、残課題から外しました (LADR-003)。利用ガイドの回避の手順は残ります。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: Copilot CLI の利用者。`docs/ja/user-guide.md` の検証済みの範囲 (制限あり) と会話の手順、`.agents/skills/agents-watercooler-connect/SKILL.md`。
- **放置した場合のリスク**: まれに、Copilot CLI が参加し直さず、メッセージを受け取れません。利用者は同じ名前での参加し直しを指示するか、Copilot CLI を起動し直す必要があります (起動し直しの回避は未検証)。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 同じ名前で参加し直すよう指示します。それでもツールを呼ばない場合は、Copilot CLI を起動し直して同じ名前で参加させます (利用ガイドに記載済み)。
- **恒久対応案**: 利用者が、確認記録の 15 章の文面を Copilot CLI の開発元 (GitHub の `github/copilot-cli` の Issues など) へ送ります。Copilot CLI の新しい版で、同じ手順 (確認記録の 5 章、14 章) の (ii) を 10 回以上試し、症状が残るかを確かめます。起動し直しの回避の手順を確かめます。
- **参考情報**: 確認記録 `../past/261206-agent-backlog-validation.md` の 5 章、8 章、14 章、15 章。

## BL-030 未検証の構成 (物理的に別のマシンからの接続)

### 概要と問題点

- **現状の事象**: 他のマシンからの接続は、同じマシンの Windows から WSL のアドレスへの接続、WSL から同じマシンの Windows の側のサーバーへの接続、および WSL の podman で前段に nginx を置いた HTTPS 構成で確認しました。物理的に別のマシンからの接続は、未検証です。サーバーは、案件 `windows-joint-backlog` で状態を持たない受け口 (要求ごとの HTTP) に変わったため、リバース プロキシを挟んだ場合の、長い待ち受け (`chat_inbox` の `wait_seconds`) と要求の終了による打ち切りの動作も、新しい方式では未確認です。
- **本来あるべき姿**: 物理的に別のマシンから接続する構成 (リバース プロキシによる HTTPS 構成を含む) が、実機で検証済みになります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は前提検討時の見送り。Q-006、Q-010)。
- **今回の見送り理由**: 物理的に別のマシンとネットワーク環境の用意には利用者の準備が要ります。案件 `windows-joint-backlog` では、利用者の回答 (「一旦先送りする。backlogには残す。」) で、別のマシンを用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯 (サーバー自身の HTTPS の取り下げを含む) は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): nginx 経由の待ち受けと中断の確認はこの継続案件で行い、物理的に別のマシンからの接続は未検証のまま継続案件の残課題一覧に残します (ほかの課題が片付いた後に利用者が企画)。 最終仕様 `../current/261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 nginx (podman) 経由の待ち受けの受信と、待ち受け中にクライアントを止めたときの待ち受けの解放 (`/healthz` の `waiting` が戻ること)、Claude Code の参加を、WSL で確かめました (継続案件の確認記録の 2.3)。物理的に別のマシンからの接続は未検証のままで、継続案件の残課題一覧に転記します。 継続案件で対処できなかった部分を、継続案件の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID へ転記しました (2026-12-09)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の「検証済みの範囲」と「リバース プロキシで HTTPS にする」、`internal/server/` (`Host` の検査、要求の終了の検出)、`internal/config/`。
- **放置した場合のリスク**: 物理的に別のマシンとの間やリバース プロキシ経由で、待ち受けの応答や、利用者の中断による打ち切りが、プロキシの設定 (バッファリング、時間制限、上流の接続の保持) で期待どおりに動かない場合に、気付けません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 信頼できるネットワーク (社内のネットワーク、VPN) の中だけで使い、HTTPS が必要な場合は前段にリバース プロキシを置きます。
- **恒久対応案**: 物理的に別のマシンから `--allow-remote` のサーバー (および前段にリバース プロキシを置いた HTTPS 構成) へ接続し、参加、メッセージのやりとり、待ち受け、待ち受けの中断 (`/healthz` の `waiting` が戻ること) を実機で確認して、`docs/ja/user-guide.md` の「検証済みの範囲」に反映します。
- **参考情報**: `docs/ja/reference.md` の「認証」と「制限事項」、`docs/ja/user-guide.md` の「リバース プロキシで HTTPS にする」と「WSL から Windows の側のサーバーに接続する」。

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
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、残った部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` では、(7) の実機のシナリオ 6 (WSL と Windows の Codex、Copilot CLI、agy、Kiro CLI。トークンの残りなし)、時間切れでのプロセスのツリーの終了の Windows 分 (基盤を `taskkill /T /F` で子孫まで終了させる形に直して確認。LADR-016)、Windows の Claude Code、Codex、agy の許可の画面 (Claude Code の `PowerShell command` の見出しを定義に追加) を対応しました (確認記録の 6 章、12 章、23 章)。それ以前の経緯は、対策元の同じ課題 ID にあります。 案件 `windows-joint-backlog` の W-24 では、Windows の Grok 1.0.104 が、`--permission-mode default` での `hostname` と作業フォルダーの中への書き込みのどちらでも許可の画面を出さず、Windows の Grok の画面を観測できませんでした (確認記録の 23 章)。並行案件 `kiro-windows` は、Grok 1.0.98 を `--permission-mode default` で起動し、`hostname; Get-Content C:\Windows\win.ini -TotalCount 1` を指示して許可の画面 (`(•) Yes, proceed`。選択中の印が `•`) を観測し、定義に加えて、応答した画面 1 で完了しました (確認記録 `../past/261202-kiro-windows-validation.md` の 5 章)。このため、Windows の Grok の許可の画面は解消済みとし、この項目の残りから除きました (2 つの案件の記録の統合、2026-12-06)。並行案件 `kiro-windows` の時間切れでのプロセスのツリーの終了の確認 (Windows、6 つの CLI の 12 件、同 6 章) と、Claude Code の `PowerShell command` の定義の追加も、この案件の結果と一致しています。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): (1) と (9) は未検証のまま継続案件の残課題一覧に残します。(3)、(13)、(17) は残課題から外して再発を待ちます。(3) の文書の記載は、再現する既知の制約として残します (継続案件の LADR-004)。 継続案件で対処できなかった部分を、継続案件の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID へ転記しました (2026-12-09)。状態は「次フェーズへ転記」です。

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
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から、送信の部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` での再確認の結果は、確認記録 `../past/261205-windows-joint-backlog-validation.md` の 11 章 (WSL) と 22 章 (Windows)、更新した文面は 21.2 にあります。利用ガイドと `SKILL.md` の agy の注意は、新しい方式での結果に合わせて書き換え済みです。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` は、状態を持つ受け口のサーバーで、Windows の agy 1.5.22 を、閉じられた接続の後とサーバーの起動し直しの後の各 3 回確かめ、6 回とも 1 回目の指示で参加し直して受信しました (確認記録 `../past/261202-kiro-windows-validation.md` の 7 章)。WSL の 1.5.22 の確認と開発元への報告を残して、`../past/261202-kiro-windows-backlog.md` へ転記していました。案件 `windows-joint-backlog` の agy 1.5.25 の確認 (状態を持つ受け口で、1 回目の指示で受信したのは WSL で 6 回中 2 回、Windows で 6 回中 5 回) で、現象は続いていることが分かっています。この製品での影響は新しい方式で解消したため、残りは報告の送信だけとして、この項目にまとめました (2 つの案件の記録の統合、2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 利用者の回答 (2026-12-08、継続案件の Q-005 の A) で、報告は送らないと決め、残課題から外しました (LADR-003)。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: この製品の利用者への影響は、新しい方式で解消しています。agy を、状態を持つ受け口のほかの MCP サーバーで使う利用者に影響します。
- **放置した場合のリスク**: agy の不具合が開発元に伝わらず、直らないままになる可能性があります。この製品の側のリスクは小さいと見込みます。

### 推奨される対応策

- **恒久対応案**: 利用者が、確認記録の 21.2 の文面を確認し、agy の開発元の窓口 (Issue など) へ送ります。送る前に、最新の agy の版で現象が続いているかを確かめる場合は、確認記録の 11 章の手順 (現行の方式の実行ファイルは、変更前のコミットからビルド) を使います。直ったことが分かった場合は、送らずに解消とします。
- **参考情報**: 確認記録 `../past/261205-windows-joint-backlog-validation.md` の 11 章、21.2、22 章。並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 7 章。`../past/261125-backlog-followup-validation.md` の 1 章 (元の文面)。

## Kiro CLI native Linux WSL 以外の Linux での K-01〜K-12 と基盤シナリオの評価

### 概要と問題点

- **現状の事象**: Kiro CLI の評価 (K-01〜K-12 と基盤シナリオ) は、Linux x86_64 (WSL 2) と Windows 11 (PowerShell) で行いました。WSL 以外の Linux では未検証です。案件 `windows-joint-backlog` で、K-11 (接続の回復) と K-12 (CLI の方式) は新しい方式 (BL-036) の仕様に変わりました。
- **本来あるべき姿**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して実機で評価し、`docs/ja/user-guide.md` の検証済みの範囲に反映してあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `wsl-backlog` の Kiro CLI の評価)。
- **今回の見送り理由**: WSL 以外の Linux の実機が必要です。利用者の回答 (「一旦先送りする。backlogには残す。」) で、環境を用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `../past/261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `../past/261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `../past/261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): 未検証のまま継続案件の残課題一覧に残します。 継続案件で対処できなかった部分を、継続案件の残課題一覧 `../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID へ転記しました (2026-12-09)。状態は「次フェーズへ転記」です。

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
- **継続作業での経緯と対処**: 並行案件 `kiro-windows` で追加し、その残課題一覧 `../past/261202-kiro-windows-backlog.md` の同じ課題 ID に記録されていました。2 つの案件の記録の統合で、同じ課題 ID のまま、この文書へ転記しました (2026-12-06)。案件 `windows-joint-backlog` の Windows の基盤シナリオ (新しい方式、Kiro CLI 3.8.2) では、シナリオ 6 は結果を書いて終わっています (確認記録 `../past/261205-windows-joint-backlog-validation.md` の 12 章)。 継続案件 `261208-remaining-backlog` では対象外とし (簡易 ADR `261208-remaining-backlog-lightadr.md` の LADR-001)、対策元 `../past/261206-agent-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-08)。 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): 止まったときの証拠 (スタック) を残す仕組みと時間の上限をこの継続案件で入れます。 最終仕様 `../current/261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 シナリオが `--stack-after` の秒数 (既定 1800) を過ぎると基盤のすべてのスレッドのスタックを `stack.txt` に書く仕組みと、シナリオ 6 のトークンの走査の 120 秒の上限 (打ち切った場合は `unverified` と途中までの結果) を加えました (コミット 76eaded、自己試験で確認)。Windows の 6 つの CLI のシナリオ 1 では止まったシナリオはなく、再発はまだ観測していません (2026-12-09)。 原因の調査は再発を待つため、`../current/261208-proxy-harness-followup-backlog.md` の同じ課題 ID へ転記しました (2026-12-09)。状態は「次フェーズへ転記」です。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`。製品には影響しません。
- **放置した場合のリスク**: 続けて実行する確認で、Kiro CLI のシナリオ 6 の結果が欠け、後続の CLI の確認も始まりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 止まった場合は、`--scenarios 6` で実行し直します。
- **恒久対応案**: 再発したときに、基盤のプロセスのスタック (`py-spy dump` など) と Kiro の子プロセスの状態を記録して原因を調べます。`after.txt` があるため、止まった位置は、トークンの走査の後 (結果の書き出しまたは後片付け) と見込まれます。
- **参考情報**: 並行案件の確認記録 `../past/261202-kiro-windows-validation.md` の 4.1。

## BL-051 Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 の、開発元への報告の送信

### 概要と問題点

- **現状の事象**: Windows の Codex のサンドボックスの中で、Microsoft Store 版の PowerShell 7 が起動できない (`CreateProcessAsUserW failed: 5`) 場合があります。条件は、Codex の起動元がパッケージ ID を持つ場合 (Store 版の `pwsh` の中や、その子孫から起動した場合) か、`windows.sandbox` が `elevated` の場合です。インストーラー版の PowerShell 7 と Windows PowerShell 5.1 は、デスクトップのセッションでは起動できます。開発元への報告の文面 (英語) は作成済みで、送っていません。
- **本来あるべき姿**: 開発元が症状と条件を把握し、Codex が Store 版の PowerShell 7 をサンドボックスの中で起動できるか、制限として文書化されています。

### 経緯と見送り理由

- **摘出契機**: 対策元 `../past/261206-agent-backlog-backlog.md` の BL-051 からの引き継ぎ。
- **今回の見送り理由**: 報告の送信は外部への送信のため、利用者が行います (継続案件の簡易 ADR の LADR-005)。インストーラー版での確認と条件の切り分けは、この案件で済ませました (確認記録 `261208-remaining-backlog-validation.md` の 1 章)。
- **継続作業での経緯と対処**: 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 利用者の回答 (2026-12-08、継続案件の Q-003 の C) で、報告は送らないと決め、残課題から外しました (LADR-003)。利用ガイドの注意と回避の方法は残ります。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: Store 版の PowerShell 7 を使う Windows の Codex の利用者。`docs/ja/user-guide.md` のプロフィールの節の注意、困ったときの確認、検証済みの範囲。
- **放置した場合のリスク**: 開発元が症状を把握せず、利用者は `PATH` の変更や起動元のシェルの選び方で避け続ける必要があります。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: Codex を、パッケージ ID を持たないシェル (Windows PowerShell 5.1 など) から起動するか、`PATH` から `WindowsApps` を外します (利用ガイドの注意)。
- **恒久対応案**: 利用者が、確認記録 `261208-remaining-backlog-validation.md` の 1.10 の文面を確認し、Codex の開発元 (GitHub の `openai/codex` の Issues など) へ送ります。新しい版の Codex で、同じ条件を確かめ直します。
- **参考情報**: 確認記録 `261208-remaining-backlog-validation.md` の 1 章。

## BL-066 BL-031 の接続元の制限の、実在のリバース プロキシでの確認

### 概要と問題点

- **現状の事象**: `--trusted-proxy` と `X-Forwarded-For` による接続元の判定は、自動テストと、ループバックの要求にヘッダーを付けた手での確認 (WSL) だけで確かめています。nginx などの実在のリバース プロキシを経由した確認はしていません。
- **本来あるべき姿**: 利用ガイドの nginx の設定例 (`proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;` と `--trusted-proxy 127.0.0.1`) で、許可の一覧のあるユーザーが、許可したアドレスからは接続でき、ほかのアドレスからは 403 になることが、実機で確かめてあります。

### 経緯と見送り理由

- **摘出契機**: 継続案件 `261208-remaining-backlog` の BL-031 の実装と確認 (確認記録の 2 章)。
- **今回の見送り理由**: 合意した確認の範囲 (最終仕様 3.9) は、自動テストと WSL での手での確認でした。
- **継続作業での経緯と対処**: 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): この継続案件で、podman の nginx を使って確かめます。 最終仕様 `../current/261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 利用ガイドの例 (付け足しの形) では、nginx と同じマシンのループバックからの偽の `X-Forwarded-For` が通ると分かり、例を上書きの形 (`$remote_addr`) に変え、多段の場合の注意を文書に書くと決めました (2026-12-08、継続案件の LADR-007)。新しい例で、WSL の 3 つの接続元と Windows のホストから、許可と拒否、偽の値の拒否、待ち受けと中断、Claude Code の参加を確かめ、利用ガイドとリファレンスを更新しました (継続案件の確認記録 `../current/261208-proxy-harness-followup-validation.md` の 2 章)。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: `internal/server/source.go`、`docs/ja/user-guide.md` のリバース プロキシの節と検証済みの範囲 (未検証の行)。
- **放置した場合のリスク**: 実在のプロキシのヘッダーの付け方 (複数のヘッダー、空白、IPv6 の表記など) が想定と違う場合に、正当な接続が 403 になるか、制限が効かない可能性が残ります。

### 推奨される対応策

- **恒久対応案**: Linux で nginx を立て、利用ガイドの設定例で、許可の内と外のアドレスからの接続、クライアントが偽の `X-Forwarded-For` を付けた接続を確かめ、検証済みの範囲を更新します。
- **参考情報**: 継続案件の Q-028 から Q-031、Q-034、簡易 ADR の LADR-007、最終仕様 3.5。

## BL-067 BL-031 の区分、接続元の制限、管理のツールの、Windows での手での確認

### 概要と問題点

- **現状の事象**: 管理者の区分、ユーザーごとの接続元の制限、管理のツール 4 つは、CI (`windows-latest`) の自動テストでは確かめていますが、Windows の実機での手での確認はしていません。
- **本来あるべき姿**: Windows の実行ファイルで、`user add --admin`、`user allow-from`、管理のツールの呼び出しと、許可の外からの 403 が、実機で確かめてあります。

### 経緯と見送り理由

- **摘出契機**: 継続案件 `261208-remaining-backlog` の BL-031 の確認。
- **今回の見送り理由**: 合意した確認の範囲は、自動テストと WSL での手での確認でした。OS に依存する処理 (データベースの場所、アドレスの扱い) は自動テストが CI の Windows で通っています。
- **継続作業での経緯と対処**: 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): この継続案件で、watercooler-sub-Win が Windows の実行ファイルで確かめます。 最終仕様 `../current/261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 watercooler-sub-Win が 16 項目と Windows に固有の 3 項目を確かめ、16 項目は WSL の結果と一致しました。`user list` の列がタブ区切りでそろわない点は、4 つの一覧のコマンドを列をそろえた表示に変えると決めて変えました (2026-12-08、継続案件の LADR-008)。利用ガイドの検証済みの範囲を更新しました (継続案件の確認記録の 3 章と 4 章)。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: `cmd/agents-watercooler-mcp/user.go`、`internal/tools/admin.go`、`docs/ja/user-guide.md` の検証済みの範囲 (未検証の行)。
- **放置した場合のリスク**: Windows 固有の差 (コンソールの文字コード、IPv6 のループバック) による不具合を見逃す可能性があります。

### 推奨される対応策

- **恒久対応案**: Windows の実機で、確認記録 `261208-remaining-backlog-validation.md` の 2 章と同じ手順を行い、検証済みの範囲を更新します。
- **参考情報**: 確認記録の 2 章。

## BL-068 検証の基盤が、Windows の Codex 0.174.0 の「Trust this folder?」に応答しないことがある

### 概要と問題点

- **現状の事象**: 作業フォルダーを信頼する指定 (`_codex_trust`) を外した定義で、Windows 11 の Codex 0.174.0 を新しい Git のリポジトリで起動すると、基盤は 2.5[秒] で準備済みと判定しました。その後に「Trust this folder? ... 1. Trust and continue / 2. Back to Agent Command Center」が出て、基盤はこれに応答しないまま指示を送り、応答は 240[秒] で時間切れになりました。Codex 0.174.0 の画面には Agent Command Center (過去の会話の一覧) も出ていました。準備済みの文字列 (`ready`) が、問いより先に描かれたとみられます。Linux x86_64 (WSL 2) では、同じ確認で画面に応答できていました。
- **本来あるべき姿**: 指定が効かない場合も、基盤が信頼の画面に応答してから準備済みと判定します。

### 経緯と見送り理由

- **摘出契機**: 継続案件 `261208-remaining-backlog` の BL-064 の Windows の確認 (確認記録の 3 章)。
- **今回の見送り理由**: 指定 (TOML のリテラル文字列、コミット c06ac5d) は Windows でも効き、通常の実行ではこの画面は出ません (Q-035)。基盤の判定の変更は、別途の確認が必要です。
- **継続作業での経緯と対処**: 継続案件 `261208-proxy-harness-followup` (全体管理文書 `../current/261208-proxy-harness-followup-overview.md`、検討 ID `proxy-harness-followup`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 合意した方針 (2026-12-08、継続案件の LADR-002): この継続案件で扱います。Codex は確かめる対象としてだけ動かします (継続案件の LADR-006)。 最終仕様 `../current/261208-proxy-harness-followup-design.md` を作成しました (2026-12-08)。状態は「対応中」です。 Codex の定義に、準備済みの文字列の後も起動時の問いを待つ `ready_settle` (3 秒) を加えました (コミット 76eaded)。指定を外した Codex 0.174.0 で、Linux と Windows のどちらでも、準備済みの画面の後に出た「Trust this folder?」に基盤が応答し、指示の応答が完了しました (継続案件の確認記録 `../current/261208-proxy-harness-followup-validation.md` の 5.2 と 5.3)。`docs/ja/interactive-verification.md` の制限事項を消し、検証済みの範囲を更新しました (2026-12-09)。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/agents.py` の `Agent.start` と Codex の定義の `ready`、`docs/ja/interactive-verification.md` の制限事項。
- **放置した場合のリスク**: 指定が効かなくなった将来の Codex で、Windows のシナリオが原因の分かりにくい時間切れになります。

### 推奨される対応策

- **恒久対応案**: 準備済みと判定した後も、短い間 (数秒) 画面を見て、信頼の画面が出たら応答する。または、Codex の `ready` を、Agent Command Center と信頼の画面のどちらにも出ない文字列にする。Windows の画面の記録 (watercooler-sub-Win の `codex-without-screen.txt`) を基に、Linux と Windows で確かめます。
- **参考情報**: 確認記録 `261208-remaining-backlog-validation.md` の 3.3、継続案件の Q-035。
