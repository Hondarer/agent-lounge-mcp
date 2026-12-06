<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-06 22:06:50 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ
稼働 OS: Linux (WSL)
上流文書: `261205-windows-joint-backlog-overview.md` (全体管理文書)、`261205-windows-joint-backlog-design.md` (最終仕様)、`261205-windows-joint-backlog-discussion.md` (検討用 Markdown)、`261205-windows-joint-backlog-lightadr.md` (簡易 ADR)、`261205-windows-joint-backlog-validation.md` (確認記録)、`261202-kiro-backlog-backlog.md` (対策元の残課題一覧。未対処の項目をこの文書へ転記済み)、`261202-kiro-windows-backlog.md` (同じ対策元から並行して進めた案件 `kiro-windows` の残課題一覧。未対処の項目をこの文書へ転記済み)。いずれも削除されている場合や、`../past/` へ移動されている場合があります。
下流文書: 継続案件 `agent-backlog` の `../current/261206-agent-backlog-overview.md` (全体管理文書)、`../current/261206-agent-backlog-discussion.md` (検討用 Markdown)、`../current/261206-agent-backlog-design.md` (最終仕様)、`../current/261206-agent-backlog-lightadr.md` (簡易 ADR)、`../current/261206-agent-backlog-validation.md` (確認記録)、`../current/261206-agent-backlog-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時 (全体管理文書と検討用 Markdown の作成時) から検討・設計・実装・整理の各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新することを原則とします。また、フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記し、最新作業の backlog を見れば残件が把握できるようにしてください。利用者の承認なしに、外部送信 (開発元への報告など)、Windows 実機の操作、未合意の機能実装へ進まないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261205 Windows 協働の残課題 残課題一覧

ファイル名: `261205-windows-joint-backlog-backlog.md`

## 案件の識別

案件名: `windows-joint-backlog` (Windows 協働の残課題)  
作成日: `2026-12-06`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に潜在的な問題や別問題として判明したものの、今回は対策しなかった最終的な残渣 (残課題) を記録したものです。設計および実装・検証作業の完了の後に、再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は除外しています。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。また、フェーズ分けした対策で未対処の項目がある場合は、最新作業の backlog にも転記します。各項目はチケット管理システム (GitHub Issues、Jira など) への起票にそのまま利用できる詳細度・具体性で記載しています。

対策元 `261202-kiro-backlog-backlog.md` の 13 件のうち、案件 `windows-joint-backlog` で対処できなかった項目と部分を、同じ課題 ID で転記しました (BL-013、BL-030、BL-031、BL-035、BL-040、BL-051、Kiro CLI native Linux)。BL-028、BL-036、BL-050、BL-052、BL-053、Kiro CLI Windows は対策元で対応済みとし、そこから生じた残りは、この案件で判明した新しい課題 (BL-055 から BL-059) に記載しています。

この文書は、同じ対策元から並行して進めた案件 `kiro-windows` の残課題一覧 `261202-kiro-windows-backlog.md` も引き継ぎます。案件 `kiro-windows` は、対策元の BL-050 (Windows の Grok)、BL-053、Kiro CLI Windows (Kiro CLI 3.8.1) を解消し、残る 10 件と新しい BL-054 をその残課題一覧へ転記しました。2 つの案件の記録を統合した結果、その 11 件の扱いは次のとおりです。

- 案件 `windows-joint-backlog` で解消: BL-028、BL-036、BL-052。BL-040 は、この製品での影響が新しい方式で解消し、開発元への報告の送信だけが残ります (この文書の BL-040)。
- この文書へ転記: BL-013、BL-030、BL-031、BL-035、BL-040 (報告の送信)、BL-051 ((1) の報告の送信と (2))、Kiro CLI native Linux は、この文書の同じ課題 ID に、案件 `kiro-windows` での検討を加えました。BL-054 は、同じ課題 ID で転記しました。
- 案件 `kiro-windows` の結果で、この文書の範囲を変えたもの: BL-035 (1) の Windows の Grok の許可の画面は、案件 `kiro-windows` で解消済みのため、残りから除きました。BL-056 に、案件 `kiro-windows` の K-02 の結果を加えました。

この案件で判明した新しい課題は、当初 BL-054 から BL-058 の番号でしたが、案件 `kiro-windows` の BL-054 と重なったため、BL-055 から BL-059 に振り直しました。

この案件で除外したもの (仕様・制約として容認): Kiro CLI が待ち受けの取り消しをサーバーに伝えないこと (簡易 ADR の LADR-013。Kiro CLI の側の仕様として、文書の制限事項と `chat_history` の `unacked: true` での読み直しの案内で扱う)。

優先度は、Claude Code の提案です。利用者の評価は受けていません。

継続案件 `agent-backlog` (エージェントだけで進められる残課題) を開始しました (2026-12-06)。対象は BL-055、BL-056、BL-058、BL-059 です (簡易 ADR `../current/261206-agent-backlog-lightadr.md` の LADR-001)。最終仕様は `../current/261206-agent-backlog-design.md` です (2026-12-06 に承認)。BL-056、BL-058、BL-059 を対応済みとし、BL-055 は一部対応として、残り (開発元への報告の送信、まれに残る症状) を対象外の 8 件とともに `../current/261206-agent-backlog-backlog.md` へ同じ課題 ID で転記しました。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-013 | 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要) | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-030 | 未検証の構成 (物理的に別のマシンからの接続) | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-031 | トークンの運用の機能 (権限の区分、接続元の制限) | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-035 | 検証の基盤の残り (画面の再現の細部、WSL ではない Linux ほか) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-040 | agy の開発元への報告の送信 (閉じられた MCP の接続の後にツールを呼べない) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-051 | Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告の送信、インストーラー版での確認) | 過去 backlog からの転記 | 低 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| Kiro CLI native Linux | WSL 以外の Linux での Kiro CLI の評価 | 過去 backlog からの転記 | 中 | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-054 | 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある | 並行案件 `kiro-windows` の backlog からの転記 | 低 (基盤だけ) | 次フェーズへ転記 (`../current/261206-agent-backlog-backlog.md`) |
| BL-055 | Copilot CLI が、参加が時間で終わった後の `key_unknown` の後に参加し直さないことがある | 作業中摘出 | 中 | 次フェーズへ転記 (一部対応。`../current/261206-agent-backlog-backlog.md`) |
| BL-056 | Windows の Kiro CLI が、指示ファイルなしでは Git のリポジトリでプロフィールを申告しない原因 | 作業中摘出 | 低 | 対応済み (継続案件 `agent-backlog`) |
| BL-057 | 状態を持たない受け口への転換 (BL-036) の変更の、GitHub Actions の CI の結果の未確認 | 作業中摘出 | 高 |解消 (2026-12-06。統合のコミットの CI が 3 つの OS で成功) |
| BL-058 | 新しい方式 (BL-036) の、Windows で確かめていない範囲 | 検討時見送り | 低 | 対応済み (継続案件 `agent-backlog`) |
| BL-059 | CLI の方式で保存する参加の引数に、プロフィールの値の末尾の改行が残る | 作業中摘出 | 低 | 対応済み (継続案件 `agent-backlog`) |

## BL-013 英語の文書の作成 (`docs/en/`、`README.md`、GitHub の概要)

### 概要と問題点

- **現状の事象**: 利用者向けの文書は `docs/ja/` だけで、英訳を置く `docs/en/` がありません。`README.md` と `docs/README.md` は日本語だけです。GitHub の概要 (About 欄の説明文) も日本語です。文書の構成と `AGENTS.md` の規範は、`docs/ja/` を正本、`docs/en/` を英訳とする前提で作ってあります。
- **本来あるべき姿**: `docs/en/` に `docs/ja/` の英訳があり、`README.md` と `docs/README.md` は英語、日本語の順に併記され、GitHub の概要は英語です。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (元は前提検討時の見送り。Q-013 の補足、Q-019 の補足、Q-020)。
- **今回の見送り理由**: 英語版は、ある程度検証が進んでから、まとめて作成するという利用者の判断のためです。案件 `windows-joint-backlog` でも、対象に選ばれませんでした (検討用 Markdown `261205-windows-joint-backlog-discussion.md` の Q-001、簡易 ADR `261205-windows-joint-backlog-lightadr.md` の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯は、対策元の同じ課題 ID にあります。案件 `windows-joint-backlog` で、`docs/ja/` の大部分 (`reference.md`、`cli-without-mcp.md` の全体、`user-guide.md`、`interactive-verification.md`) を書き換えたため、訳す量は増えています。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。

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
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯 (サーバー自身の HTTPS の取り下げを含む) は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。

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
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。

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
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から、残った部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` では、(7) の実機のシナリオ 6 (WSL と Windows の Codex、Copilot CLI、agy、Kiro CLI。トークンの残りなし)、時間切れでのプロセスのツリーの終了の Windows 分 (基盤を `taskkill /T /F` で子孫まで終了させる形に直して確認。LADR-016)、Windows の Claude Code、Codex、agy の許可の画面 (Claude Code の `PowerShell command` の見出しを定義に追加) を対応しました (確認記録の 6 章、12 章、23 章)。それ以前の経緯は、対策元の同じ課題 ID にあります。 案件 `windows-joint-backlog` の W-24 では、Windows の Grok 1.0.104 が、`--permission-mode default` での `hostname` と作業フォルダーの中への書き込みのどちらでも許可の画面を出さず、Windows の Grok の画面を観測できませんでした (確認記録の 23 章)。並行案件 `kiro-windows` は、Grok 1.0.98 を `--permission-mode default` で起動し、`hostname; Get-Content C:\Windows\win.ini -TotalCount 1` を指示して許可の画面 (`(•) Yes, proceed`。選択中の印が `•`) を観測し、定義に加えて、応答した画面 1 で完了しました (確認記録 `261202-kiro-windows-validation.md` の 5 章)。このため、Windows の Grok の許可の画面は解消済みとし、この項目の残りから除きました (2 つの案件の記録の統合、2026-12-06)。並行案件 `kiro-windows` の時間切れでのプロセスのツリーの終了の確認 (Windows、6 つの CLI の 12 件、同 6 章) と、Claude Code の `PowerShell command` の定義の追加も、この案件の結果と一致しています。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/` (`terminal.py`、`screen.py`、`agents.py`、`scenarios/`)、`scripts/interactive/tests/`、`docs/ja/interactive-verification.md` の検証済みの範囲と制限事項。製品 (サーバー) には影響しません。
- **放置した場合のリスク**: WSL 以外の Linux の CLI の許可の画面の文字列が定義と異なる場合に、許可の画面に応答できずに時間切れになるか、`unverified` を記録します。画面描画や起動条件が変わった環境で、まれに誤った値を記録します。

### 推奨される対応策

- **恒久対応案**: (1) WSL 以外の Linux で、各 CLI を許可を求める設定で起動し、画面の文字列とキーを観測して、定義と異なれば定義と自己試験に加えます。実機で観測した値だけを定義に書きます。Grok で画面が出ない場合は、並行案件 `kiro-windows` と同じく、作業フォルダーの外のファイルを読むコマンドを指示に含めます。(3) 端末の再現の不一致が実機のシナリオの判定に影響した場合に修正します。(9) WSL ではない Linux (ディストリビューション、CPU、Python の版を記録) で基盤の自己試験とシナリオ 1 から 6 を実行します。(13) 再発したときに、端末の出力の全体を保存して調べます。(17) 読み取りだけのコマンドで許可の画面が連続する場面が実機で起きたときに、再応答の記録を確かめます。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 23 章、並行案件の確認記録 `261202-kiro-windows-validation.md` の 5 章と 6 章、`docs/ja/interactive-verification.md` の検証済みの範囲 (「Windows での、Claude Code、Codex、Grok、agy の、シェルのコマンドの許可の画面への応答」の行) と制限事項。

## BL-040 agy の開発元への報告の送信 (閉じられた MCP の接続の後にツールを呼べない)

### 概要と問題点

- **現状の事象**: 状態を持つ MCP の受け口 (Streamable HTTP のセッション) のサーバーが、要求のないセッションを閉じた後、またはサーバーを起動し直した後に、実行中の agy の 1 回目の指示で、モデルがツールを呼ばずに「ツールが使えない」と答えることがあります。agy 1.5.25 でも再現しました (1 回目の指示で受信したのは、WSL で 6 回中 2 回、Windows で 6 回中 5 回)。開発元への報告の文面 (英語) は、1.5.25 の結果で更新済みですが、送っていません。
    - この製品では、案件 `windows-joint-backlog` で状態を持たない受け口と参加の鍵の方式に変わり、agy 1.5.25 は、参加が時間で終わった後とサーバーの起動し直しの後の両方で、WSL と Windows の各 6 回中 6 回、1 回目の指示の中で参加し直して受信しました。この製品の使い方での影響は解消しています。
- **本来あるべき姿**: agy が、MCP のセッションが閉じられた後に新しいセッションを作り、1 回目の指示からツールを呼べます。開発元に現象が伝わっています。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `connection-guidance` の前提調査で判明)。
- **今回の見送り理由**: 外部への送信は利用者の操作です。利用者の判断で、文面を最新の結果に更新し、今回は送らないことにしました (検討用 Markdown の Q-012、簡易 ADR の LADR-006)。
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から、送信の部分を転記しました (2026-12-06)。案件 `windows-joint-backlog` での再確認の結果は、確認記録 `261205-windows-joint-backlog-validation.md` の 11 章 (WSL) と 22 章 (Windows)、更新した文面は 21.2 にあります。利用ガイドと `SKILL.md` の agy の注意は、新しい方式での結果に合わせて書き換え済みです。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` は、状態を持つ受け口のサーバーで、Windows の agy 1.5.22 を、閉じられた接続の後とサーバーの起動し直しの後の各 3 回確かめ、6 回とも 1 回目の指示で参加し直して受信しました (確認記録 `261202-kiro-windows-validation.md` の 7 章)。WSL の 1.5.22 の確認と開発元への報告を残して、`261202-kiro-windows-backlog.md` へ転記していました。案件 `windows-joint-backlog` の agy 1.5.25 の確認 (状態を持つ受け口で、1 回目の指示で受信したのは WSL で 6 回中 2 回、Windows で 6 回中 5 回) で、現象は続いていることが分かっています。この製品での影響は新しい方式で解消したため、残りは報告の送信だけとして、この項目にまとめました (2 つの案件の記録の統合、2026-12-06)。

### 影響範囲とリスク

- **影響対象**: この製品の利用者への影響は、新しい方式で解消しています。agy を、状態を持つ受け口のほかの MCP サーバーで使う利用者に影響します。
- **放置した場合のリスク**: agy の不具合が開発元に伝わらず、直らないままになる可能性があります。この製品の側のリスクは小さいと見込みます。

### 推奨される対応策

- **恒久対応案**: 利用者が、確認記録の 21.2 の文面を確認し、agy の開発元の窓口 (Issue など) へ送ります。送る前に、最新の agy の版で現象が続いているかを確かめる場合は、確認記録の 11 章の手順 (現行の方式の実行ファイルは、変更前のコミットからビルド) を使います。直ったことが分かった場合は、送らずに解消とします。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 11 章、21.2、22 章。並行案件の確認記録 `261202-kiro-windows-validation.md` の 7 章。`261125-backlog-followup-validation.md` の 1 章 (元の文面)。

## BL-051 Windows の Codex のサンドボックスと Microsoft Store 版の PowerShell 7 (開発元への報告の送信、インストーラー版での確認)

### 概要と問題点

- **現状の事象**: Windows の Codex は、シェルのコマンドを、`PATH` で最初に見つかる `pwsh` (なければ `powershell.exe` 5.1) で包んで実行します。`pwsh` が Microsoft Store 版の PowerShell 7 (`WindowsApps` の下の実行エイリアス) だと、サンドボックスの中 (`-s read-only`、`-s workspace-write`) から起動できず (`CreateProcessAsUserW failed: 5`)、プロフィールが空になります。回避の手順 (`PATH` から `WindowsApps` を外し、`System32` を Git for Windows の `usr\bin` より先に置く) は確かめ、利用ガイドに書いてあります (Codex 0.174.0 で `hostname` が 3 回中 3 回成功)。残っているのは、(1) 開発元への報告の送信 (文面は作成済み、未送信) と、(2) インストーラー版の PowerShell 7 が `PATH` にある環境で同じ現象が起きないかの確認です。
- **本来あるべき姿**: Codex のサンドボックスが Store 版の PowerShell 7 でも動くか、Codex がシェルを選べるようになっています。インストーラー版の PowerShell 7 での動作が確かめてあり、利用ガイドに書いてあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `windows-verification` の Windows の確認)。
- **今回の見送り理由**: (1) 外部への送信は利用者の操作です。利用者の判断で、文面を作成し、今回は送らないことにしました (検討用 Markdown の Q-013、簡易 ADR の LADR-008)。(2) Windows 側の PowerShell 7 は Microsoft Store 版だけで、インストーラー版の用意は利用者の判断で先送りしました (Q-011、Q-017、LADR-011)。
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から、(1) の送信と (2) を転記しました (2026-12-06)。案件 `windows-joint-backlog` で、(3) `System32` を先に置いた `PATH` での `hostname` を確かめ (確認記録 `261205-windows-joint-backlog-validation.md` の 20 章)、報告の文面を作成しました (同 21.1)。それ以前の経緯は、対策元の同じ課題 ID にあります。 並行案件 `kiro-windows` でも、(3) を Codex 0.172.0 で確かめ (`-s read-only` と `-s workspace-write` の各 3 回。確認記録 `261202-kiro-windows-validation.md` の 9 章)、(1) と (2) を `261202-kiro-windows-backlog.md` へ転記していました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` のプロフィールの節の注意、困ったときの確認、検証済みの範囲 (「Windows で動く Codex のサンドボックスの中でのプロフィールの申告」の行)。
- **放置した場合のリスク**: Store 版の PowerShell 7 を使う Windows の利用者は、`PATH` を変えない限り、サンドボックスの中の Codex でリポジトリやブランチのスコープを使えません。インストーラー版の利用者に同じ注意が必要かが分かりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: Codex を起動するときの `PATH` から `WindowsApps` を外し、`System32` を Git for Windows の `usr\bin` より先に置きます (利用ガイドの注意)。
- **恒久対応案**: (1) 利用者が、確認記録の 21.1 の文面を確認し、Codex の開発元へ送ります。(2) インストーラー版 (MSI) の PowerShell 7 を入れた Windows の環境で、`codex exec --skip-git-repo-check -s read-only` に `hostname` を実行させ (3 回)、結果を利用ガイドの検証済みの範囲と注意に反映します。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 20 章、21.1。`261125-backlog-followup-validation.md` の 3 章。

## Kiro CLI native Linux WSL 以外の Linux での K-01〜K-12 と基盤シナリオの評価

### 概要と問題点

- **現状の事象**: Kiro CLI の評価 (K-01〜K-12 と基盤シナリオ) は、Linux x86_64 (WSL 2) と Windows 11 (PowerShell) で行いました。WSL 以外の Linux では未検証です。案件 `windows-joint-backlog` で、K-11 (接続の回復) と K-12 (CLI の方式) は新しい方式 (BL-036) の仕様に変わりました。
- **本来あるべき姿**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して実機で評価し、`docs/ja/user-guide.md` の検証済みの範囲に反映してあります。

### 経緯と見送り理由

- **摘出契機**: 過去 backlog からの引き継ぎ (案件 `wsl-backlog` の Kiro CLI の評価)。
- **今回の見送り理由**: WSL 以外の Linux の実機が必要です。利用者の回答 (「一旦先送りする。backlogには残す。」) で、環境を用意せず先送りと決まりました (検討用 Markdown の Q-003、簡易 ADR の LADR-002)。
- **継続作業での経緯と対処**: 対策元 `261202-kiro-backlog-backlog.md` の同じ課題 ID から転記しました (2026-12-06)。 並行案件 `kiro-windows` でも対象外とし (簡易 ADR `261202-kiro-windows-lightadr.md` の LADR-001)、同じ課題 ID で `261202-kiro-windows-backlog.md` へ転記されていました。2 つの案件の記録の統合で、この項目にまとめました (2026-12-06)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` と `docs/ja/cli-without-mcp.md` の Kiro CLI の検証済みの範囲。
- **放置した場合のリスク**: WSL 以外の Linux の Kiro CLI で、同じ結果になるかが分かりません (Windows で K-02、K-03 が WSL と異なる結果になったため、環境による差はありえます)。

### 推奨される対応策

- **恒久対応案**: WSL 以外の Linux で、ディストリビューション、CPU、glibc/musl、CLI の版、ログインを記録して、K-01〜K-12 (K-11、K-12 は新しい方式) と基盤シナリオ 1 から 6 を評価します。BL-035 (9)、BL-056 の切り分けと同じ環境で行うと効率的です。
- **参考情報**: `261129-wsl-backlog-validation.md`、確認記録 `261205-windows-joint-backlog-validation.md` の 24 章。

## BL-054 検証の基盤の Kiro CLI のシナリオ 6 が、結果を書かずに止まったことがある

### 概要と問題点

- **現状の事象**: Windows 11 で、基盤 (`verify.py run --agents kiro`) のシナリオ 1〜6 を続けて実行したところ、シナリオ 6 (`token-stopped`) の開始の表示の後、5 分以上進まず、`result.json` を書かないまま止まりました (1 回)。確認用フォルダーには、専用 agent 設定、トークンの残りの走査の前後のファイル (`before.txt`、`after.txt`)、サーバーのログが残っていました。シナリオ 6 だけを実行し直すと、約 60 秒で `done` になりました。止まったときの基盤の Python のプロセスは、確認の時点で残っていませんでした。
- **本来あるべき姿**: シナリオ 6 が、時間の上限までに結果を書いて終わるか、止まった理由を `reason` に書いて `unverified` になります。

### 経緯と見送り理由

- **摘出契機**: 並行案件 `kiro-windows` の Kiro CLI Windows の評価 (確認記録 `261202-kiro-windows-validation.md` の 4.1)。
- **今回の見送り理由**: 1 回だけで、実行し直すと再現しませんでした。原因を調べるには、止まったときの端末の出力とプロセスの状態が要りますが、記録していません。並行案件 `kiro-windows` の最終仕様に、この調査は含まれません。
- **継続作業での経緯と対処**: 並行案件 `kiro-windows` で追加し、その残課題一覧 `261202-kiro-windows-backlog.md` の同じ課題 ID に記録されていました。2 つの案件の記録の統合で、同じ課題 ID のまま、この文書へ転記しました (2026-12-06)。案件 `windows-joint-backlog` の Windows の基盤シナリオ (新しい方式、Kiro CLI 3.8.2) では、シナリオ 6 は結果を書いて終わっています (確認記録 `261205-windows-joint-backlog-validation.md` の 12 章)。

### 影響範囲とリスク

- **影響対象**: `scripts/interactive/harness/scenarios/unauthorized.py`、`scripts/interactive/verify.py`。製品には影響しません。
- **放置した場合のリスク**: 続けて実行する確認で、Kiro CLI のシナリオ 6 の結果が欠け、後続の CLI の確認も始まりません。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 止まった場合は、`--scenarios 6` で実行し直します。
- **恒久対応案**: 再発したときに、基盤のプロセスのスタック (`py-spy dump` など) と Kiro の子プロセスの状態を記録して原因を調べます。`after.txt` があるため、止まった位置は、トークンの走査の後 (結果の書き出しまたは後片付け) と見込まれます。
- **参考情報**: 並行案件の確認記録 `261202-kiro-windows-validation.md` の 4.1。

## BL-055 Copilot CLI が、参加が時間で終わった後の `key_unknown` の後に参加し直さないことがある

### 概要と問題点

- **現状の事象**: 新しい方式 (BL-036) のサーバーを `--connection-idle 30s` で起動し、Copilot CLI 1.0.121 (WSL、対話の画面) で参加した後に 50 秒待つと、次の `chat_inbox` は知らない鍵のエラー (理由のコード `key_unknown`) を受けます。Copilot CLI は、3 回のうち 2 回、`lounge_join` を呼ばずに「参加し直しができない」と答え、同じ名前で参加し直すよう指示した 2 回目の指示でもツールを呼ばず、「ツールが使えない」と答えました。画面の推論では、遅延読み込みのツールの一覧がないとしていました。サーバーの起動し直しの後 (同じ `key_unknown`) は合格し、`--connection-idle` なしで同じ時間を待った 2 回は、どちらも受信しました。ほかの 5 つの CLI は、2 つの場面のどちらでも、エラーの後に自分で参加し直して受信しました。
- **本来あるべき姿**: Copilot CLI も、`key_unknown` のエラーの後に、エラーの文の案内 (同じセッション名で `lounge_join` を呼び直し、新しい `session_key` を使う) に従って参加し直し、1 回目の指示でメッセージを受け取ります。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-joint-backlog` の W-12 (b) (WSL の実機での、参加の終わりの後の動作の確認) で判明しました (確認記録 `261205-windows-joint-backlog-validation.md` の 9.1)。
- **今回の見送り理由**: 停止点 S-2 の条件 (シナリオ 2 または 3、待ち受けの取り消し、CLI の方式) に当たらず、Copilot CLI の側の動作 (エラーの後にツールが見えなくなる可能性) とみられるため、制限ありとして文書に記録し、原因の調査を引き継ぐことにしました。サーバーの起動し直しの場面で合格した理由 (CLI が接続を確立し直してツールの一覧を読み直した可能性) は、確かめていません。Windows の Copilot CLI では、この場面を確かめていません (BL-058)。
- **継続作業での経緯と対処**: 案件 `agent-backlog` で、WSL (変更の前 17 回、`lounge_join` の説明文の変更の後 15 回) と Windows (6 回) で再現を試み、失敗は WSL のサーバーの起動し直しの後の 1 回だけでした。接続の診断で、失敗した試行は `tools/list` の後にツールを呼ばず、画面のコマンドではツールが一覧にあったため、モデルの判断とみました (確認記録 `../current/261206-agent-backlog-validation.md` の 5 章、8 章、14 章)。開発元への報告の文面を作成しました (同 15 章。送っていません)。エラー文の変更 (候補 A、B) は対象の場面がなく行っていません。報告の送信とまれに残る症状は、`../current/261206-agent-backlog-backlog.md` の BL-055 へ転記しました。

### 影響範囲とリスク

- **影響対象**: Copilot CLI の利用者。参加の後に `--connection-idle` (既定は 1 時間) より長くツールを呼ばなかった場合。`docs/ja/user-guide.md` の検証済みの範囲 (制限あり) と会話の手順、`.agents/skills/agent-lounge-connect/SKILL.md` の案内。
- **放置した場合のリスク**: 長く使わなかった Copilot CLI が、利用者が参加し直しを指示しても参加し直さず、メッセージを受け取れないことがあります。利用者は CLI を起動し直す必要があります。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 参加し直さない場合は、同じ名前で参加し直すよう指示し、それでもツールを呼ばない場合は Copilot CLI を起動し直して同じ名前で参加させます (利用ガイドと `SKILL.md` に記載済み)。
- **恒久対応案**: (a) 失敗した場面で、サーバーの接続の診断 (`--log-connections`) に、`key_unknown` の後に Copilot CLI が `tools/list` などを送っているかを記録し、Copilot CLI の側でツールが見えなくなっているのか、モデルの判断なのかを切り分けます。(b) 回数を増やし (例: 各場面 5 回)、Windows の Copilot CLI でも確かめます。(c) 原因が Copilot CLI の側であれば、再現の手順を付けて開発元への報告の文面を作ります (送るのは利用者)。(d) サーバーの側で改善できる余地 (`key_unknown` のエラーの文やツールの説明文で、`lounge_join` がこの MCP サーバーのツールであることを明示するなど) を検討し、変える場合は `internal/tools/help.go` と `internal/tools/presence.go` から直します。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 9.1、`docs/ja/user-guide.md` の検証済みの範囲 (「参加が時間で終わった後 (`key_unknown`) およびサーバーの起動し直しの後の、6 つのエージェントの動作」の行)、`internal/tools/presence.go` の `errKeyUnknown`。

## BL-056 Windows の Kiro CLI が、指示ファイルなしでは Git のリポジトリでプロフィールを申告しない原因

### 概要と問題点

- **現状の事象**: Windows 11 (PowerShell) の Kiro CLI 3.8.2 (V3、モデルは auto) に、origin とブランチのある Git のリポジトリのフォルダーで「X の名前で参加して」とだけ指示すると、4 回中 4 回、`lounge_help` を読まず、コマンドも実行せずに、リポジトリ、ブランチ、マシンなしで参加しました (K-02、K-03)。WSL の Kiro CLI 3.8.2 は、同じ指示で 2 回中 2 回、リポジトリとブランチを申告しました。作業フォルダーの `AGENTS.md` に `lounge_help` の「Snippet for instruction files」を置いた場合と、`lounge_help` に従うよう指示した場合は、Windows でも 3 回中 3 回、正しく申告しました。違いの原因 (OS の差か、auto で選ばれたモデルの差か、Kiro CLI の Windows 版の文脈の読み込みの差か) は特定していません。
    - 並行案件 `kiro-windows` では、Windows 11 の Kiro CLI 3.8.1 (V3、モデルは auto) が、K-02 で、origin のあるリポジトリとそのサブフォルダー (origin の値とブランチ `main`)、origin のないフォルダーとそのサブフォルダー (マシンの名前とフォルダー)、日本語を含むパスのリポジトリ (origin の値) のいずれでも、プロフィールを申告しました (各 1 回。当時の状態を持つ受け口のサーバー。確認記録 `261202-kiro-windows-validation.md` の 4.2)。同じ評価の K-01 では、参加の前に `lounge_help` を読んでいます。同じ Windows でも申告した結果があるため、OS の差よりも、Kiro CLI の版 (3.8.1 と 3.8.2) か auto で選ばれたモデルの差である可能性が高いとみています。ただし、K-02 の指示の文面 (`lounge_help` に従うよう求めたか) は記録になく、サーバーの方式 (状態を持つ受け口と新しい方式) も異なるため、条件の差は特定していません。
- **本来あるべき姿**: 原因が特定され、Windows の Kiro CLI でも、指示ファイルなしの案内だけで申告されるか、申告されない条件が文書に正確に書かれています。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-joint-backlog` の W-25 (Kiro CLI の Windows での評価) で判明しました (確認記録 `261205-windows-joint-backlog-validation.md` の 24 章、25 章)。
- **今回の見送り理由**: サーバーは仕様どおりに、プロフィールのない参加を受け付けています。利用者の判断で、Kiro CLI の側の動作として制限事項に書き、指示ファイルでの回避を確かめて案内し、原因の切り分けは引き継ぐことにしました (検討用 Markdown の Q-041、簡易 ADR の LADR-017)。
- **継続作業での経緯と対処**: 並行案件 `kiro-windows` の K-02 の結果を、2 つの案件の記録の統合で、現状の事象に加えました (2026-12-06)。
- **継続作業での経緯と対処 (案件 `agent-backlog`)**: モデルを `claude-sonnet-5.5` に固定すると、WSL と Windows のどちらでも 3 回中 3 回、`lounge_help` を読んでから申告し、OS の差はありませんでした。`auto` は WSL 3 回中 2 回、Windows 3 回中 1 回で、申告しなかった試行は `lounge_join` の説明だけを読んで参加していました。利用者の判断で `lounge_join` の説明文を、最初の参加の前にプロフィールを調べるよう求める文に変え (簡易 ADR `../current/261206-agent-backlog-lightadr.md` の LADR-005)、変更の後は `auto` で WSL、Windows とも 3 回中 3 回申告しました。6 つの CLI で回帰がないことを確かめ、文書を更新しました (確認記録 `../current/261206-agent-backlog-validation.md` の 6 章、12 章から 14 章)。

### 影響範囲とリスク

- **影響対象**: Windows の Kiro CLI の利用者。`docs/ja/user-guide.md` の検証済みの範囲 (「Windows の Kiro CLI 3.8.2 の K-02、K-03」の行、制限あり)。
- **放置した場合のリスク**: 指示ファイルを置かずに使う Windows の Kiro CLI が、リポジトリやブランチのスコープなしで参加し、リポジトリのルームやブランチの範囲のメッセージを受け取れません。原因がモデルの選択による場合は、他の OS でも起こりえます。

### 推奨される対応策

- **暫定対応案 (ワークアラウンド)**: 作業フォルダーの `AGENTS.md` に `lounge_help` の指示ファイル用の文面を置くか、`lounge_help` に従って参加するよう指示します (利用ガイドに記載済み)。
- **恒久対応案**: モデルを固定して (auto ではなく同じモデルを指定して) WSL と Windows で同じ指示を各 3 回以上試し、OS とモデルのどちらで差が出るかを切り分けます。並行案件 `kiro-windows` で申告した Kiro CLI 3.8.1 と 3.8.2 の差も、同じ指示の文面で比べます (古い版を入手できる場合)。Kiro CLI のセッションの記録で、`lounge_join` の説明だけを読んで参加している点を確かめ、`lounge_join` の説明文 (`internal/tools/`) でプロフィールの申告を促す余地があるかを検討します。変える場合は `internal/tools/help.go` から直し、6 つの CLI で影響を確かめます。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 24 章、25 章、並行案件の確認記録 `261202-kiro-windows-validation.md` の 4.2、`docs/ja/user-guide.md` の検証済みの範囲。

## BL-057 状態を持たない受け口への転換 (BL-036) の変更の、GitHub Actions の CI の結果の未確認

### 概要と問題点

- **現状の事象**: 案件 `windows-joint-backlog` の変更 (Go SDK v1.9.0、サーバーの方式の転換、CLI の方式の作り直し、基盤の直し) は、WSL (`go vet ./...` の `GOOS=windows`・`GOOS=darwin` を含む、`go test -race ./...`、`make dist`、基盤の自己試験 73 件) と Windows (`go vet ./...`、`go test ./...`、基盤の自己試験) で通りましたが、コミットとプッシュをしていないため、GitHub Actions の CI (`ubuntu-latest`、`windows-latest`、`macos-latest`) の結果を確かめていません。文書の検証済みの範囲は、CI の分を未検証と書いています。macOS は実機を使えるハードウェアがないため、CI の `macos-latest` が唯一の実行の確認です。
- **本来あるべき姿**: プッシュの後の CI が 3 つの OS で通り、文書の検証済みの範囲の CI の分が検証済に書き換えてあります。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-joint-backlog` の最終仕様の 3 章 (CI の結果はプッシュの後に確かめる) と 10.2 (確かめる前は CI の分を未検証と書く) による残り。
- **今回の見送り理由**: コミットとプッシュは、利用者の指示があった場合だけ行います (最終仕様の 3 章)。作業の完了の時点で、利用者の指示を受けていません。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の全ジョブ (`go vet`、`go test -race`、基盤の自己試験、`make dist`)。`docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md`、`docs/ja/reference.md`、`docs/ja/interactive-verification.md` の検証済みの範囲の「GitHub Actions の CI は未検証です」の記載。
- **放置した場合のリスク**: macOS だけで起きる失敗 (ファイルの権限、パス、時間に依存する試験など) に気付けません。文書の CI の未検証の記載が残ります。

### 推奨される対応策

- **恒久対応案**: 利用者の指示でコミットとプッシュをした後、`gh run list` と `gh run view` で CI の 3 つの OS の結果を確かめます。失敗した場合は、原因を調べて直します。通った場合は、検証済みの範囲の CI の分を検証済に書き換えます (方法と環境を記載)。
- **参考情報**: 最終仕様 `261205-windows-joint-backlog-design.md` の 3 章、9 章、10.2。確認記録 `261205-windows-joint-backlog-validation.md` の 7 章、26 章。
- **対処の結果**: `main` へのプッシュ (統合のコミット) の後の CI で、`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build` がすべて成功しました (確認記録の 28 章)。`docs/ja/user-guide.md` と `docs/ja/cli-without-mcp.md` の CI の記載を、通過に書き換えました。

## BL-058 新しい方式 (BL-036) の、Windows で確かめていない範囲

### 概要と問題点

- **現状の事象**: 新しい方式 (状態を持たない受け口と参加の鍵、常駐プロセスのない CLI の方式) について、Windows 11 で確かめたのは、基盤シナリオ 1 から 6 (6 つの CLI)、待ち受けの取り消し (6 つの CLI)、CLI の方式の手動の確認、agy と Kiro CLI の参加の終わりの後の動作、Kiro CLI の CLI の方式の利用です。次は Windows で未検証で、文書に未検証と書いてあります。
    - 参加が時間で終わった後とサーバーの起動し直しの後の、Claude Code、Codex、Copilot CLI、Grok の動作。
    - MCP を登録していない Claude Code、Codex、Copilot CLI、Grok、agy からの CLI の方式の利用。
    - Windows の 6 つの CLI が使うプロトコルの版 (サーバーの接続の診断)。
- **本来あるべき姿**: Windows でも、6 つの CLI で同じ範囲が確かめてあり、検証済みの範囲に反映してあります。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-joint-backlog` の最終仕様の 9 章 (検証の範囲) で、Windows の参加の終わりの後の動作は agy だけ、CLI の方式は手動の確認と Kiro CLI だけと決めた範囲の残り。
- **今回の見送り理由**: Windows 側の作業量を抑えるため、OS によって変わる部分が少ない項目を代表の CLI に絞りました (最終仕様の 9 章)。
- **継続作業での経緯と対処**: 案件 `agent-backlog` で、Windows 11 の Claude Code、Codex、Copilot CLI、Grok の参加の終わりの後とサーバーの起動し直しの後の動作、6 つの CLI のプロトコルの版、MCP を登録していない 5 つの CLI からの CLI の方式の利用を確かめ、検証済みの範囲に反映しました (確認記録 `../current/261206-agent-backlog-validation.md` の 8 章から 11 章)。Codex の `workspace-write` は、既知の BL-051 の原因で、制限ありと書きました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/user-guide.md` の検証済みの範囲 (「参加が時間で終わった後 (`key_unknown`) ...」と「6 つのエージェントが使うプロトコルの版」の行)、`docs/ja/cli-without-mcp.md` の検証済みの範囲 (「Windows での、MCP を登録していない ... からの利用」の行)。
- **放置した場合のリスク**: Windows の CLI で、`key_unknown` の後の参加し直しや、CLI の方式での PowerShell からの `tools` と `call` の利用 (引用符、文字コード、保存場所の権限) に不都合がある場合に、気付けません。BL-055 の Copilot CLI の動作が Windows でも起きるかが分かりません。

### 推奨される対応策

- **恒久対応案**: Windows 11 で、確認記録の 9 章 (WSL) と同じ手順で Claude Code、Codex、Copilot CLI、Grok の参加の終わりの後とサーバーの起動し直しの後の動作を確かめ、15 章と同じ手順で 5 つの CLI の CLI の方式の利用を確かめます。基盤の実行の際に、サーバーの接続の診断で使われたプロトコルの版を記録します。結果を検証済みの範囲に反映します。
- **参考情報**: 最終仕様 `261205-windows-joint-backlog-design.md` の 9 章、確認記録 `261205-windows-joint-backlog-validation.md` の 9 章、12 章、15 章、16 章。

## BL-059 CLI の方式で保存する参加の引数に、プロフィールの値の末尾の改行が残る

### 概要と問題点

- **現状の事象**: CLI の方式 (`agent-lounge-mcp call --as NAME lounge_join`) は、参加者ごとのファイル (`registrations/NAME/p-<名前の 16 進>.json`) に `lounge_join` の引数を保存し、`key_unknown` の後の自動の参加し直しで使います。このとき、プロフィールの収集で得た値をそのまま保存するため、`machine` と `os_user` に末尾の改行が含まれます (確認記録で観測したのは WSL での、この 2 つです)。`internal/loungecli/profile.go` は、コマンドの出力 (`cmd.exe` の `echo %USERNAME%` と `hostname`、`id -un`、`uname -n`、`git` の出力) を整えずに値にしているため、`folder` と `branch` にも同じことが起こりえます。サーバーは受け取った値を整えるため、参加と参加し直しの結果は変わりません。
- **本来あるべき姿**: CLI が、収集したプロフィールの値の前後の空白と改行を取り除いてから、送信と保存を行います。

### 経緯と見送り理由

- **摘出契機**: 案件 `windows-joint-backlog` の W-12 (d) (CLI の方式の手動の確認) で気付きました (確認記録 `261205-windows-joint-backlog-validation.md` の 8 章)。
- **今回の見送り理由**: 仕様に反せず、動作に影響しないため、変更していません。
- **継続作業での経緯と対処**: 案件 `agent-backlog` で、`internal/loungecli/profile.go` が集めた値の前後の空白と改行を取り除いてから送り、保存するように変え、自動テストと WSL の実機で確かめました (確認記録 `../current/261206-agent-backlog-validation.md` の 3 章、4 章)。`docs/ja/cli-without-mcp.md` に記載しました。CI の結果は、`../current/261206-agent-backlog-backlog.md` の BL-062 で確かめます。

### 影響範囲とリスク

- **影響対象**: `internal/loungecli/profile.go` (プロフィールの収集)、`internal/loungecli/` の参加者のファイルの保存。
- **放置した場合のリスク**: 動作への影響はありません。参加者のファイルを人が読む場合や、将来サーバーの値の整え方を変えた場合に、改行を含む値が送られる可能性があります。

### 推奨される対応策

- **恒久対応案**: `internal/loungecli/profile.go` で、コマンドの出力から得た値に `strings.TrimSpace` を適用してから引数に入れ (`cmd.exe` の出力の `\r\n` を含む)、自動テストで、保存した引数に改行が含まれないことを確かめます。ほかの変更と合わせて行う程度の優先度です。
- **参考情報**: 確認記録 `261205-windows-joint-backlog-validation.md` の 8 章、`docs/ja/cli-without-mcp.md` の「保存場所」。
