<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-06 12:57:11 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ
稼働 OS: Linux (WSL)
上流文書: `../past/261202-kiro-backlog-backlog.md` (対策元の残課題一覧)
下流文書: `261205-windows-joint-backlog-discussion.md` (検討用 Markdown)、`261205-windows-joint-backlog-lightadr.md` (簡易 ADR)、`261205-windows-joint-backlog-design.md` (最終仕様)、`261205-windows-joint-backlog-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261205 Windows 協働の残課題 全体管理

ファイル名: `261205-windows-joint-backlog-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261205-windows-joint-backlog-discussion.md`) に、決定事項は簡易 ADR (`261205-windows-joint-backlog-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: windows-joint-backlog

検討用 Markdown の版: 10

状態: 完了 (第 3 ゲートを通過。残課題は `261205-windows-joint-backlog-backlog.md`)

## 作業 WBS と進捗管理

この案件の作業 WBS です。4 章は、最終仕様 `261205-windows-joint-backlog-design.md` の「作業の一覧」(W-01 から W-31) と同じ順序です。各項目の手順、実施者、受入条件は、最終仕様の該当する節にあります。Windows 側の作業は、WSL 側の主セッションが Windows 側の Claude Code のセッションへ依頼し、結果を受け取って記録します (LADR-003)。停止点 (S-1 から S-4) は、最終仕様の 4.2 にあります。

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (対策元 `../past/261202-kiro-backlog-backlog.md` の 13 件の読み取り、WSL 側の CLI の版と公開版の確認、対策元の状態を「検討中」へ更新し継続案件の開始を記録)
    - ✅ 1.2. 実施可能性の区分と、明確化のための確認項目 ([Q-001](261205-windows-joint-backlog-discussion.md#q-001-今回の案件で扱う課題) から [Q-015](261205-windows-joint-backlog-discussion.md#q-015-bl-036-の扱い)) の作成、簡易 ADR への初期指示の記録 (LADR-001)
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名)。版 1 (Q-001 から Q-015)、版 2 (Q-016 から Q-019)、版 3 (Q-026 から Q-032)、版 4 (Q-033 から Q-035) の回答を記録済み
    - ✅ 1.4. Windows 側セッションとの疎通の確認 (主セッションが Windows 側セッションから環境の報告を受け取った。未確認の事項: 作業の依頼と結果の受け取りの手順。確認方法: 4.15 (W-15) で、主セッションが依頼を送って結果を受け取る) W-15 以降、依頼と結果の受け取りを確認
    - ✅ 1.5. Windows 側の導入状況の確認 (Windows 側セッションの表示だけの確認の報告を「対象と参照資料」に記録済み。未確認の事項: 各 CLI のログインの状態と利用枠。確認方法: 4.15 (W-15) で、Windows 側セッションが各 CLI を 1 回起動して確かめる。実行できない CLI の扱いは、最終仕様の 3 章) W-15 で 6 つの CLI のログインと応答を確認
    - ✅ 1.6. BL-036 の設計に必要な事実の調査 (SDK v1.9.0 の取得と読み取り、リポジトリの複製での試験、ツールの目的の要件の一覧と、状態を持たない受け口での成否の調査、試作。結果は「対象と参照資料」)
    - ✅ 1.7. 回答に基づく前提・制約の検証、簡易 ADR (`261205-windows-joint-backlog-lightadr.md`) への決定事項の反映 (LADR-002 から LADR-012)、WBS の見直し、対策元 `../past/261202-kiro-backlog-backlog.md` への合意方針と見送り決定の反映
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認 (未回答と未解決の Q はなし。観点別の確認はすべて確認済み)
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR の LADR-001 から LADR-012 と、解決済み Q の回答またはユーザーの明示的な指示との一致を確認)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261205-windows-joint-backlog-design.md` の作成 (課題ごとの仕様と手順、実施者、受入条件、停止点。対策元 `../past/261202-kiro-backlog-backlog.md` に最終仕様のパスと確定方針を反映し、対象の状態を「対応中」に更新)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (`AGENTS.md` の文書方針: 検証済 / 未検証、macOS は `-`。簡易 ADR の決定との一致)
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)。2026-12-05 に利用者が承認
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. W-01: 第 2 ゲートの通過の直後に、ファイアウォールの受信の規則 (TCP 17788) を追加するコマンドを示して、利用者に追加を促す (BL-028。最終仕様の 8.5) (2026-12-05 11:07 に対話でコマンドを提示。規則の有無は W-18 で確認)
    - ✅ 4.2. W-02: 実機の CLI の互換性の確認 (試作のサーバーと WSL の 6 つの CLI。停止点 S-1。BL-036。7.1) (Kiro CLI の取り消しの不成立は、[Q-036](261205-windows-joint-backlog-discussion.md#q-036-kiro-cli-が待ち受けの取り消しを伝えない場合の扱い) で制限事項として続行と決定)
    - ✅ 4.3. W-03: 現行の方式の実行ファイルの保存 (BL-040 の現象の再確認に使う。7.2)
    - ✅ 4.4. W-04: `go.mod`、`go.sum`: Go SDK を v1.9.0 に更新 (7.3)
    - ✅ 4.5. W-05: `internal/server/`、`internal/tools/`、`internal/config/`、`cmd/agent-lounge-mcp/`: 受け口、参加の鍵、参加の終わり、取り消し、停止、診断の実装 (5 章、7.3)
    - ✅ 4.6. W-06: `internal/tools/help.go` と各ツールの定義: 引数 `session_key` と案内 (5.2、7.3) (4.5 と同時に実施。lounge_help の本文は既定の設定で 19,284 バイト)
    - ✅ 4.7. W-07: `internal/connection/`、`internal/loungecli/`: CLI の方式の作り直し (6 章、7.3)
    - ✅ 4.8. W-08: 自動テストの追加と更新 (7.4) (サーバーの分は完了。CLI の方式の分は 4.7 と同時に実施)
    - ✅ 4.9. W-09: `scripts/interactive/`、`.agents/skills/agent-lounge-connect/scripts/`: 検証の基盤と確認用のスクリプトの更新 (7.5) (4.7 と並行。サブエージェントが実施)
    - ✅ 4.10. W-10: BL-053: `scripts/interactive/harness/agents.py` と `scripts/interactive/tests/` (8.2。完了時に対策元を更新) (4.5 と並行。Sonnet のサブエージェントが実施)
    - ✅ 4.11. W-11: 文書の更新 (BL-036 の仕様の分: `docs/ja/reference.md`、`docs/ja/cli-without-mcp.md`、`docs/ja/user-guide.md`、`docs/ja/interactive-verification.md`、`SKILL.md`。10.2)
    - ✅ 4.12. W-12: WSL の実機での確認 (基盤シナリオ、参加が終わった後の動作、待ち受けの取り消し、CLI の方式。BL-035 (7) のシナリオ 6 を含む。停止点 S-2。7.6、8.3) Copilot CLI の時間切れの後の参加し直しは 3 回中 2 回不合格 (制限ありで記録) (e) CLI の方式 (エージェント) が未実施だったため再開 Copilot CLI の時間切れの後の参加し直しは 3 回中 2 回不合格 (制限ありで記録)。(e) は 7 回すべて完了
    - ✅ 4.13. W-13: BL-052 (WSL): Codex の更新の案内が出ないことの確認 (停止点 S-4。8.1) Codex 0.172.0 は実行の前後で同じ版、更新の案内なし
    - ✅ 4.14. W-14: BL-040 (WSL): agy の更新と再確認 (8.8) agy 1.5.25 (自動で更新済み)。現行の方式と新しい方式、2 つの場面、各 3 回 新しい方式は 6/6 で 1 回目に受信。現行は 2/6
    - ✅ 4.15. W-15: Windows 側の準備 (実行ファイルと作業ツリーの複製、自動テスト、CLI の版とログインの確認。8.4) (W-12 と並行。Windows 側セッションへ依頼) 未確認の事項: Windows の自己試験 1 件 (シンボリックリンクの特権) の扱い。利用者に確認中
    - ✅ 4.16. W-16: Windows の実機での確認 (基盤シナリオ、待ち受けの取り消し、CLI の方式。停止点 S-2。7.7) (Windows 側セッションへ依頼。W-17 を含む) (a) 完了。(b)〜(e) は未着手 (a) 完了。(c)(d) を依頼
    - ✅ 4.17. W-17: BL-052 (Windows): Codex の更新の案内が出ないことの確認 (停止点 S-4。8.1) 停止点 S-4: 実行の後に Codex の版が変わった。利用者に確認中 Q-037 で検証済 (版の変化は利用者の別の操作)
    - ✅ 4.18. W-18: BL-028: Windows の側のサーバー (17788) への、WSL の側からの接続 (停止点 S-3。8.5) 利用者のファイアウォールの規則の追加を待っている 規則は追加済み。Windows 側セッションにサーバーの起動を依頼 停止点 S-3: WSL から 17788 に到達できない。利用者に確認中
    - ✅ 4.19. W-19: Codex の更新 (WSL と Windows。4.13 と 4.17 の後。8.1) WSL の Codex を更新、Windows は 0.174.0 で実行
    - ✅ 4.20. W-20: ファイアウォールの規則の削除の手順を利用者に示し、利用者の削除の後に、表示で確かめる (8.5) 削除のコマンドを利用者に提示
    - ✅ 4.21. W-21: BL-050 (3): Windows の Grok での日本語名の正規化と PowerShell のブランチの申告 (8.6) (Windows 側セッションへ依頼)
    - ✅ 4.22. W-22: BL-051 (3): `System32` を先に置いた `PATH` での `hostname` の確認 (8.7) (Windows 側セッションへ依頼)
    - ✅ 4.23. W-23: BL-040 (Windows): agy 1.5.22 での再確認 (8.8) (Windows 側セッションへ依頼)
    - ✅ 4.24. W-24: BL-035 の Windows 分: 許可の画面の観測、時間切れでのプロセスのツリーの終了 (8.9) (Windows 側セッションへ依頼。W-23 の後) 想定外の結果 (Q-039、Q-040) で停止。(a) は許可を求める設定で再実行が必要 基盤を直した (Q-039、Q-040)。W-25 の後に (a) と (b) の一部を再実行
    - ✅ 4.25. W-25: Kiro CLI Windows: K-01 から K-12 と基盤シナリオ (8.10) (Windows 側セッションへ依頼。W-24 の後) K-02、K-03 の扱いを Q-041 で確認中 Q-041 の A。指示ファイルでの回避を Windows で確認中 10/12 合格。K-02、K-03 は指示ファイルで回避 (3/3)。切り分けは引き継ぎ
    - ✅ 4.26. W-26: 開発元への報告の文面: BL-040 の文面の更新、BL-051 (1) の文面の作成 (どちらも送らない。8.11) Codex (新規) と agy (更新) の文面を確認記録の 21 章に作成。送っていない
    - ✅ 4.27. W-27: 正本ドキュメントの検証済みの範囲と制限事項の更新、コード コメントへの知見の反映の確認 (10.2、10.3) (W-24、W-25 以外の結果を反映中。サブエージェント) W-24、W-25 以外の結果を反映済み (5 つの文書)。W-24、W-25 の結果を待つ W-24、W-25 の結果を反映中
    - ✅ 4.28. W-28: 最終の自動テスト (`go vet ./...`、`go test ./...`、`go test -race ./...`、`python3 -m unittest discover -s scripts/interactive/tests`。WSL と Windows)
    - ✅ 4.29. W-29: 受入条件への適合確認と確認記録 `261205-windows-joint-backlog-validation.md` の作成 (各課題の完了時に、対策元 `../past/261202-kiro-backlog-backlog.md` の状態と対処を随時更新) (サブエージェントで残課題一覧の更新と作成)
    - ✅ 4.30. W-30: Windows 側と WSL 側の後片付け (確認用のサーバー、データベース、試験用の登録、保存した実行ファイル)
    - ✅ 4.31. W-31: 簡易 ADR (`261205-windows-joint-backlog-lightadr.md`) の最終確認と、残課題一覧 (`261205-windows-joint-backlog-backlog.md`) の作成と整理 (対策元の 13 件のうち未対処の項目を同じ課題 ID で転記: BL-013、BL-030、BL-031、BL-035 の残り、BL-051 (2) と報告の送信、BL-040 の報告の送信、Kiro CLI native Linux ほか。対策元の最終状態と転記先を確定) 残課題一覧の作成をサブエージェントで実施中 BL-055〜BL-059 を新設。対策元の 13 件はすべて対応済みか転記済み
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領によるスキル完了) 2026-12-06 に利用者が「承認」と回答

## 対象と参照資料

対象成果物: `go.mod`、`go.sum`、`internal/server/`、`internal/tools/` (`help.go` を含む)、`internal/connection/`、`internal/loungecli/`、`cmd/agent-lounge-mcp/`、`docs/ja/reference.md`、`docs/ja/cli-without-mcp.md`、`SKILL.md` (BL-036)。`scripts/interactive/harness/agents.py`、`scripts/interactive/tests/` (BL-053)。`docs/ja/user-guide.md`、`docs/ja/interactive-verification.md` (検証済みの範囲と制限事項)。`.agents/skills/agent-lounge-connect/scripts/` (確認用のスクリプト)。一覧は、最終仕様の 10 章にあります。

今回の対象範囲: BL-028、BL-035 ((7) の実機のシナリオ 6、(1) と時間切れの Windows 分)、BL-036 (設計と実装)、BL-040 (新しい版での再確認と報告の文面の更新)、BL-050 (3)、BL-051 ((3) の確認と報告の文面の作成。(2) は先送り)、BL-052、BL-053、Kiro CLI Windows。対象外 (次の残課題一覧へ引き継ぐ): BL-013、BL-030、BL-031、BL-035 (9)、Kiro CLI native Linux、開発元への報告の送信 (簡易 ADR の LADR-002)。

書き込み可能な検討文書: この文書、検討用 Markdown (`261205-windows-joint-backlog-discussion.md`)、簡易 ADR (`261205-windows-joint-backlog-lightadr.md`)、最終仕様 (`261205-windows-joint-backlog-design.md`)、残課題一覧 (`261205-windows-joint-backlog-backlog.md`。未作成)、対策元 `../past/261202-kiro-backlog-backlog.md` (状態と経緯の更新だけ)

参照資料と版:

- `../past/261202-kiro-backlog-backlog.md` (対策元。この案件の開始前の最終更新は 2026-12-02 08:00:26 JST)
- `../past/261202-kiro-backlog-validation.md`、`../past/261125-backlog-followup-validation.md` (1 章: agy の報告の文面、3 章: Windows の Codex)、`../past/261129-wsl-backlog-validation.md` (K-01〜K-12)
- リポジトリの `AGENTS.md` (文書方針)、`go.mod` (Go SDK は v1.8.0)

### この案件の開始時に確認した事実 (WSL 側)

2026-12-05 08:28 JST ごろに、WSL 側で次のコマンドを実行して確認しました。Windows 側は確認していません。

| 対象 | 結果 | 確認に使ったコマンド |
| --- | --- | --- |
| Codex (WSL に導入済み) | 0.172.0 | `codex --version` |
| Codex (公開されている正式版) | 0.174.0 (npm の `latest`) | `npm view @openai/codex dist-tags.latest` |
| agy (WSL に導入済み) | 1.5.21 (案件 `kiro-backlog` で確認した版と同じ) | `agy --version` |
| agy (公開されている最新版) | 1.5.22 以上 (Windows 側に 1.5.22 が導入済み)。最新の版の番号は未確認 (`agy update` は導入済みの版を変えるため、実行していません) | Windows 側セッションの報告 |
| Go SDK (公開されている版) | v1.9.0 が正式版として公開済み (一覧に `v1.9.0-pre.1`、`v1.9.0` がある) | `curl -s https://proxy.golang.org/github.com/modelcontextprotocol/go-sdk/@v/list` と `.../@latest` |
| Go SDK v1.9.0 の文書 | `docs/protocol.md` は、2026-07-28 を状態を持たない方式 (stateless) として説明している | `curl -s https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/v1.9.0/docs/protocol.md` |
| Grok、Kiro CLI、Copilot CLI、Claude Code (WSL) | grok 1.0.97、kiro-cli 3.8.1、copilot 1.0.118、claude 2.1.337 | 各 CLI の `--version` |
| Go (WSL) | `go` は `PATH` にない。`/tmp/go/bin/go` は go1.27.4 | `command -v go`、`/tmp/go/bin/go version` |
| WSL のネットワークの方式 | `nat` | `wslinfo --networking-mode` |
| Windows 向けの実行ファイル | `dist/agent-lounge-mcp-windows-amd64.exe` がある (ビルドした時点のソースとの一致は未確認) | `ls dist/` |

補足:

- `@latest` が返す v1.9.0 の時刻は 2026-11-17 ですが、案件 `wsl-backlog` の記録 (2026-11-29) は最新の正式版を v1.8.0 としています。公開された日は、この確認では特定していません。
- Kiro CLI (WSL) は 3.8.1 で、文書の検証済みの版 (3.7.1) より新しくなっています。

### Windows 側の環境 (Windows 側セッションの報告)

主セッションが、Windows 側の Claude Code のセッションから受け取った報告です (2026-12-05。表示だけの確認)。WSL 側のエージェントは、Windows 側を直接は確認していません。

| 対象 | 結果 |
| --- | --- |
| OS、CPU | Windows 11 Pro for Workstations 26H2 (10.0.26300.10075、64 ビット)、Intel Xeon Gold 6254 x 2 (x64) |
| PowerShell | PowerShell 7.7.0 は Microsoft Store 版だけ (`WindowsApps` の下。インストーラー版はない)。Windows PowerShell 5.1 は `System32` にある |
| 開発の道具 | go 1.27.4 windows/amd64、git 2.56.0.windows.3、python 3.14.3、pywinpty 3.1.2 |
| CLI | claude 2.1.336、codex-cli 0.173.0 (npm)、copilot 1.0.119 (WinGet)、grok 1.0.98、agy 1.5.22、kiro-cli 3.8.1 |
| リポジトリ | Windows 側に別の作業フォルダーがある (`main`、変更なし)。WSL のファイルは `\\wsl$` から読める |
| 利用者のコンソール | セッションは Active (利用者が画面の前にいるかは不明) |

この報告から分かること:

- Windows 側に Go があるため、Windows 側でサーバーをビルドして起動できます (BL-028)。
- Codex は、WSL が 0.172.0、Windows が 0.173.0 で、どちらも公開版 0.174.0 より古く、BL-052 の確認の条件がそろっています。
- agy は、Windows が 1.5.22 で、確認済みの 1.5.21 より新しい版です (BL-040)。
- 各 CLI のログインの状態と利用枠は、未確認です。

### BL-036 の設計のために確かめた事実 (WSL 側)

SDK v1.9.0 をモジュール キャッシュへ取得し、リポジトリを一時フォルダーへ複製して試しました。リポジトリの `go.mod` と `go.sum` は変更していません。

| 確認した内容 | 結果 | 確認に使ったコマンド |
| --- | --- | --- |
| SDK を v1.9.0 に上げるだけの場合 | ビルド、`go vet ./...`、`go test ./...` が通る。`TestProtocol20260728` (2026-07-28 を今の方法で断る試験) も通り、今の動作は変わらない | 複製で `go get github.com/modelcontextprotocol/go-sdk@v1.9.0`、`GOFLAGS=-buildvcs=false go vet ./...`、`GOFLAGS=-buildvcs=false go test ./...` (複製は Git の管理外のため `-buildvcs=false` を指定) |
| 2026-07-28 を受け付ける条件 | 状態を持たない受け口 (`StreamableHTTPOptions.Stateless = true`) だけが受け付ける。この受け口は `Mcp-Session-Id` を読まず、発行もせず、要求ごとに一時的なセッションを作る。GET と DELETE は 405。サーバーからクライアントへの要求はできない | SDK v1.9.0 の `mcp/streamable.go` (`StreamableHTTPOptions.Stateless` のコメント、`SupportsProtocolVersion`、`serveStateless`)、`docs/protocol.md` の「Stateless Mode」の読み取り |
| 2026-07-28 の要求に含まれる情報 | `_meta` に版とクライアントの能力 (必須)、`clientInfo` (任意)。ヘッダーに `Mcp-Protocol-Version`、`Mcp-Method`、`Mcp-Name` | SDK v1.9.0 の `docs/protocol.md` の「Per-request metadata keys」「HTTP Headers」の読み取り |
| 受け口の全体を `Stateless: true` にした場合 | `internal/server` の試験 86 件のうち 20 件が失敗 (参加、乗っ取り、idle の切断、待ち受け、接続の診断など)。`server/discover` は 2026-07-28 を含む版を返し、2026-07-28 の `tools/list` は成功する。2025-11-25 の `initialize` は成功するが、`Mcp-Session-Id` を返さない | 複製の `internal/server/server.go` の受け口のオプションを書き換えて `go test ./internal/server/ -v` |
| 参加の仕組み | 参加は MCP の接続 (`*mcp.ServerSession`) に結び付く。`lounge_join` 以外のツールは、接続から呼び出し元を特定する。結び付けはメモリだけにある | `internal/tools/presence.go`、`internal/tools/*.go` の `d.presence.caller(req.Session)` の読み取り |

1 つの URL で新旧の受け口へ振り分ける構成は、試していません (Q-018 の C で、併存しないことになったため不要)。

### ツールの目的の要件と、状態を持たない受け口での成否

Q-018 の補足 (要件を満たせるのであれば、方式の転換は許容する) を受けて、ツールの目的と仕様を文書から抜き出し、状態を持たない受け口 (SDK v1.9.0 の `Stateless: true`) で満たせるかを調べました。試験は、一時フォルダーの試験用のサーバー (ツールは、指定した秒数だけ待って応答するもの 1 つ) と、リポジトリの複製で行いました。リポジトリは変更していません。

| 番号 | 要件 | 出典 | 成否 | 根拠 |
| --- | --- | --- | --- | --- |
| R1 | MCP に対応したエージェントが、種類やマシンを問わず同じサーバーに接続できる | 企画提案書の「目的」 | 満たせる見込み (実機は未確認) | 2025-11-25 の `initialize` は成功し、`Mcp-Session-Id` なしでツールを呼べた (HTTP の要求を直接送る試験と、SDK のクライアント)。2026-07-28 のクライアントも呼べた。実機の 6 つの CLI は未確認 |
| R2 | セッション名を付けて参加し、他のセッションがその名前を宛先にできる。再接続や再起動の後は、同じ名前で参加し直して未読を引き継ぐ | `reference.md` の「セッション」 | 満たせる見込み | セッションと未読はデータベースにあり、接続に依存しない。呼び出し元の識別の作り直しが必要 (Q-026) |
| R3 | ツールの引数で、他のセッションを名乗れない | `reference.md` の「接続とセッションの対応づけ」 | 識別の方法による | 要求ごとに別の一時的なセッションになり、ツールから見たセッションの ID は常に空だった。参加の鍵なら満たせ、名前の引数では満たせない (Q-026) |
| R4 | 同じ名前で後から参加した側がセッションを引き継ぎ、先の側は「引き継がれた」エラーを受け取る (待ち受け中なら中断) | 同上 | 参加の鍵で満たせる | 同上 (Q-026)。試作で、同じ名前でもう一度参加した後の前の鍵に、引き継ぎのエラーが返ることを確かめた (下の「試作の結果 (参加の鍵による識別と、理由のコード)」)。待ち受け中の中断は、試作していない (自動テストで確かめる) |
| R5 | `chat_inbox` の待ち受け (応答の保留。既定の上限は 45 秒) | `reference.md` の「待ち受け」、企画提案書の「受信の制約と対策」 | 満たせる | 45 秒保留した応答が、2025-11-25 と 2026-07-28 の両方で、200 で返った |
| R6 | 待ち受け中にエージェントが呼び出しを取り消したら、待ち受けをやめ、メッセージの状態を変えない | `reference.md` の「待ち受け中の事象と動作」 | 2026-07-28 は満たせる。2025-11-25 までの版は、SDK だけでは満たせないが、サーバーの側で補う試作が成立した (下の「試作の結果」) | オプション `PropagateRequestCancellation` を有効にすると、2026-07-28 の要求の取り消しと中断はサーバーに伝わった。2025-11-25 のクライアントの取り消しは、このオプションを有効にしても 3 秒の間に伝わらず、処理が最後まで続いた。今の方式では、SDK のクライアントの取り消しは伝わった (Q-029) |
| R7 | 使われない接続を閉じて参加を解く。`lounge_who` の `connected` は、接続が参加している間だけ `true` | `reference.md` の「使われない接続」「lounge_who」 | 代わりの基準が必要 | 接続がなく、DELETE は 405 だった。CLI の終了を知る手段がない (Q-027) |
| R8 | 停止の処理に入ると、ツールの呼び出しに停止のエラーを返す。待ち受け中の呼び出しにも、すぐに返す | 企画提案書の「対象とすること」 | エラーの返却は満たせる見込み。猶予の基準は代わりが必要 | 停止のエラーは接続に依存しない。猶予は接続の有無で決めており、複製では `cmd/agent-lounge-mcp` の停止の試験 4 件が失敗した (Q-030) |
| R9 | トークンでユーザーを識別し、他のユーザーを名乗れない。待ち受け中のトークンの無効化を 5 秒以内に反映する | 企画提案書の「識別の考え方」、`reference.md` の「認証」 | 満たせる見込み | 認証は HTTP の要求ごとに行っており (`internal/server/auth.go`)、接続に依存しない。複製で失敗した試験は、参加ができないことによるもの。新しい方式での試験はしていない |
| R10 | 4 つの空間 (自ユーザー、リポジトリ、ブランチ、全ユーザー)、ルーム、送達の確認、メモリと忘却 | 企画提案書の「目的」 | 満たせる見込み | データベースのセッションに結び付いており、呼び出し元を識別できれば変わらない |
| R11 | エージェントは、MCP サーバーが返す情報だけで使い方を確認できる (`instructions`、`lounge_help`) | 企画提案書の「対象とすること」 | 満たせる見込み | 2025-11-25 では `initialize` の応答、2026-07-28 では `server/discover` の応答に `instructions` の項目がある (SDK v1.9.0 の `mcp/protocol.go`)。CLI が 2026-07-28 の `instructions` をモデルに渡すかは未確認 |
| R12 | MCP を登録できないエージェントが、CLI の方式でツールを使える | `cli-without-mcp.md` | 作り直しが必要 | 常駐プロセスが名前ごとに接続を持つ構成で、複製では `internal/loungecli` の試験 4 件が失敗した (Q-031) |
| R13 | 接続の診断 (`--log-connections`) | `reference.md` の「接続の診断」 | 作り直しが必要 | 接続ごとの記録で、複製では `TestConnectionLogInitialize` が失敗した。要求ごとの記録に変える設計が必要 |

Table: 要件と成否

確認に使ったコマンド:

- 試験用のサーバー: 一時フォルダーの Go のモジュール (SDK v1.9.0) で `go test -v -count=1 .`。試験は、HTTP の要求を直接送るもの (2025-11-25 の `initialize`、`Mcp-Session-Id` なしと作った値を付けた `tools/call`、GET、DELETE、2026-07-28 の `tools/call`、45 秒の保留、要求の中断) と、SDK のクライアント (`ClientSessionOptions.ProtocolVersion` で 2025-11-25 を指定した場合と、指定しない場合。2 回の呼び出しと、0.5 秒での取り消し) です。
- リポジトリの複製 (受け口を `Stateless: true` に書き換え): `GOFLAGS=-buildvcs=false go test ./...`。失敗は、`internal/server` が 20 件、`internal/loungecli` が 4 件、`cmd/agent-lounge-mcp` が 4 件でした。

### 試作の結果 (待ち受けの取り消しをサーバーの側で補う実装)

Q-029 の B に従い、一時フォルダーの試験用のサーバーで試作しました。HTTP の受け口の前段で、要求ごとに番号を振って要求のコンテキストを保持し、番号を要求のヘッダーでツールへ渡します。ツールは、番号から要求のコンテキストを引き、その終了で待つのをやめます (ヘッダーは、SDK v1.9.0 の `RequestExtra.Header` でツールから読めます)。

| 試験 | 結果 |
| --- | --- |
| 2025-11-25 の通常の `tools/call` (1 秒待つ) | 200 で成功 |
| 2025-11-25 の `tools/call` を、HTTP の要求ごと 0.5 秒で中断 | サーバーの側の待ちが 3 秒以内に終わった (要求のコンテキストの終了で検出) |
| SDK のクライアント (2025-11-25) が、呼び出しを 0.5 秒で取り消し | 同上 |

確認に使ったコマンド: 一時フォルダーのモジュールで `go test -v -count=1 -run Mitigated .`。実機の CLI が、取り消しの時に HTTP の要求を閉じるかは、確かめていません。

### 試作の結果 (参加の鍵による識別と、理由のコード)

最終仕様の作成の前に、一時フォルダーの試験用のサーバー (SDK v1.9.0、状態を持たない受け口) で、鍵を返すツールと、鍵を受け取るツールを試作しました。エラーの結果には、結果の `_meta` に理由のコードを付けました。

| 試験 (SDK のクライアント。2025-11-25 と、版を指定しない場合の両方) | 結果 |
| --- | --- |
| 鍵を渡した呼び出し | 成功し、鍵の参加者の名前が返った |
| 鍵を渡さない呼び出し | エラーになり、`_meta` の理由のコード (`key_missing`) がクライアントに届いた |
| 同じ名前でもう一度参加した後の、前の鍵での呼び出し | エラーになり、理由のコード (`taken_over`) が届いた |
| 知らない鍵での呼び出し | エラーになり、理由のコード (`key_unknown`) が届いた |

確認に使ったコマンド: 一時フォルダーのモジュールで `go test -count=1 -run KeyIdentification -v .`。

確かめていない点: 実機の CLI が、`Mcp-Session-Id` を返さないサーバーと GET への 405 を受け入れるか。モデルが参加の鍵を毎回渡せるか。実機の CLI が、取り消しの時に HTTP の要求を閉じるか。Codex のサンドボックスから、CLI の方式の保存場所に書き込めるか。これらは、作業の最初 (最終仕様の W-02) に確かめ、成立しない場合は止めて確認します (停止点 S-1)。

### 実施可能性の区分

区分は、実施可能 (WSL)、実施可能 (Windows セッション)、要利用者準備、待機条件未成立、要要求整理の 5 つです。Windows セッションを使う項目は、必要な道具が Windows 側に導入されていることを報告で確認しました。CLI のログインの状態と利用枠は未確認です。

| 課題 ID | 残っている内容 | 区分 | 根拠 |
| --- | --- | --- | --- |
| BL-013 | 英語の文書の作成 | 要利用者準備 (利用者の開始判断) | 「検証が進んでからまとめて作成」という利用者の判断で保留中。作業は WSL で可能 |
| BL-028 | Windows 側のサーバーへ WSL から接続 | 実施可能 (Windows セッション) + 要利用者準備 | Windows 側に Go があり、ビルドとサーバー起動は Windows セッションで可能。ファイアウォールの許可の画面は、利用者が画面を見て操作する必要がある。WSL は `nat` のため、既定のゲートウェイ宛てに接続する構成になる |
| BL-030 | 物理的に別のマシンからの接続 | 要利用者準備 | 別のマシンの存在を確認できていない ([Q-003](261205-windows-joint-backlog-discussion.md#q-003-追加の環境の用意)) |
| BL-031 | 権限の区分、接続元の制限 | 要要求整理 | 機能の要求が未定。過去の案件で対象外と決定 |
| BL-035 (7) | 実機の CLI でのシナリオ 6 | 実施可能 (WSL) | 基盤と 6 つの CLI が WSL にある |
| BL-035 (1)、時間切れ (Windows 分) | 許可画面の観測、時間切れでのプロセスのツリーの終了 | 実施可能 (Windows セッション) | Windows 側に 6 つの CLI、python 3.14.3、pywinpty 3.1.2 がある |
| BL-035 (9) | WSL ではない Linux | 要利用者準備 | その環境の存在を確認できていない ([Q-003](261205-windows-joint-backlog-discussion.md#q-003-追加の環境の用意)) |
| BL-035 (3)、(13)、(17) の残り | 画面の再現の細部、Copilot CLI の `unverified`、読み取りだけのコマンドの許可画面 | 待機条件未成立 | (3) は実機への影響が出た場合、(13) は再発した場合に対処する方針。(17) は読み取りだけのコマンドで画面が出なかった |
| BL-036 | MCP の版 2026-07-28 への対応 | 要要求整理 (待機条件は成立) | Go SDK の正式版 v1.9.0 が公開済み。対応は状態を持たない方式で、参加と接続の結び付けの再設計が必要 ([Q-015](261205-windows-joint-backlog-discussion.md#q-015-bl-036-の扱い)) |
| BL-040 | agy の再接続後のツール呼び出し | Windows の再確認: 実施可能 (Windows セッション)。WSL の再確認: agy の更新が必要 ([Q-002](261205-windows-joint-backlog-discussion.md#q-002-bl-040-を再確認する-agy-の版と-os))。報告: 要利用者準備 | Windows の agy は 1.5.22 (未確認の新しい版)。WSL の agy は確認済みの 1.5.21 のまま。送信は利用者の行為 ([Q-012](261205-windows-joint-backlog-discussion.md#q-012-agy-の開発元への報告)) |
| BL-050 (3) | Windows の Grok での日本語名とブランチの申告 | 実施可能 (Windows セッション) | Windows 側に grok 1.0.98 がある。利用枠は未確認 |
| BL-051 (1) | Codex の開発元への報告 | 要利用者準備 | 文面は作成できる。送信は利用者の行為 ([Q-013](261205-windows-joint-backlog-discussion.md#q-013-codex-の開発元への報告)) |
| BL-051 (2) | インストーラー版 PowerShell 7 での確認 | 実施可能 (Windows セッション) + 要利用者準備 | Windows 側の PowerShell 7 は Microsoft Store 版だけ。ソフトウェアの導入が必要 ([Q-011](261205-windows-joint-backlog-discussion.md#q-011-インストーラー版-powershell-7-の用意)) |
| BL-051 (3) | `System32` の `hostname.exe` での確認 | 実施可能 (Windows セッション) | `PATH` の順序を変えた起動だけで確認できる |
| BL-052 | Codex の更新の確認を切る設定の実機確認 | 実施可能 (WSL、Windows セッション) | 導入済みは WSL が 0.172.0、Windows が 0.173.0 で、正式版 0.174.0 が公開済み。Codex を更新すると条件が失われる |
| BL-053 | 未登録のとき承認設定だけを渡すと Codex が起動しない | 実施可能 (WSL) | `scripts/interactive/harness/agents.py` の変更と自己試験で完結する |
| Kiro CLI Windows | Windows 11 / PowerShell での評価 | 実施可能 (Windows セッション) + 要利用者準備 | Windows 側に kiro-cli 3.8.1 がある。ログインの状態と利用枠は未確認 |
| Kiro CLI native Linux | WSL 以外の Linux での評価 | 要利用者準備 | その環境の存在を確認できていない ([Q-003](261205-windows-joint-backlog-discussion.md#q-003-追加の環境の用意)) |

macOS の実機確認は、`AGENTS.md` の方針により、どの課題でも対象にしません。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 利用者の初期指示 (LADR-001)。BL-036 は、ツールの目的の要件を満たすことが条件 ([Q-018](261205-windows-joint-backlog-discussion.md#q-018-bl-036-の到達目標)。要件と成否は「対象と参照資料」) |
| 範囲・境界 | 確認済み | 対象の課題と BL-036 の方式は確定 (LADR-002、LADR-009 から LADR-012)。CLI の方式のコマンドの扱いも確定 ([Q-035](261205-windows-joint-backlog-discussion.md#q-035-connection-のコマンドの扱い)) |
| 入力・根拠 | 確認済み | WSL 側の版、Windows 側の導入状況、SDK v1.9.0 の事実、要件の成否、試作の結果は「対象と参照資料」のとおり。実機の CLI が状態を持たない受け口で動くかは、作業の最初に確かめ、動かない場合は止めて確認する ([Q-032](261205-windows-joint-backlog-discussion.md#q-032-方式の転換の後の実機での確認)) |
| 整合性・依存関係 | 確認済み | サーバーの識別、参加の終わり方、鍵の保存先、停止の猶予は確定 ([Q-026](261205-windows-joint-backlog-discussion.md#q-026-状態を持たない受け口での呼び出し元の識別)、[Q-027](261205-windows-joint-backlog-discussion.md#q-027-状態を持たない受け口での参加の終わり方)、[Q-028](261205-windows-joint-backlog-discussion.md#q-028-状態を持たない受け口での参加の鍵の保存先)、[Q-030](261205-windows-joint-backlog-discussion.md#q-030-停止の猶予の基準))。CLI の方式は、トークンと鍵を本人だけが読めるファイルに保存する (今の仕様の「保存しない」を変える) ことで確定 ([Q-033](261205-windows-joint-backlog-discussion.md#q-033-cli-の方式での-url-とトークンの渡し方)、[Q-034](261205-windows-joint-backlog-discussion.md#q-034-cli-の方式での参加の鍵の保ち方))。BL-040 の現象の再確認は、接続を閉じる現行の方式の実行ファイルで行う (最終仕様の 7.2、8.8) |
| 実現性・例外 | 確認済み | 待ち受けの取り消しを補う試作が成立 ([Q-029](261205-windows-joint-backlog-discussion.md#q-029-待ち受けの取り消しが伝わらない場合の扱い))。規則の追加を促す時点は確定 ([Q-016](261205-windows-joint-backlog-discussion.md#q-016-規則の追加を促す時点)) |
| 受入条件・検証 | 確認済み | 実機の確認の範囲は確定 ([Q-032](261205-windows-joint-backlog-discussion.md#q-032-方式の転換の後の実機での確認): WSL と Windows の 6 つの CLI)。課題ごとの受入条件と停止点は、最終仕様の 4 章、7 章、8 章、11 章 |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261205-windows-joint-backlog-discussion.md#q-001-今回の案件で扱う課題) | 今回の案件で扱う課題 | 解決済み | Q-003、Q-015、Q-017 | LADR-002 |
| [Q-002](261205-windows-joint-backlog-discussion.md#q-002-bl-040-を再確認する-agy-の版と-os) | BL-040 を再確認する agy の版と OS | 解決済み | Q-001、Q-012 | LADR-006 |
| [Q-003](261205-windows-joint-backlog-discussion.md#q-003-追加の環境の用意) | 追加の環境の用意 | 解決済み | Q-001 | LADR-002 |
| [Q-004](261205-windows-joint-backlog-discussion.md#q-004-windows-側セッションの役割と書き込み範囲) | Windows 側セッションの役割と書き込み範囲 | 解決済み | Q-001 | LADR-003 |
| [Q-005](261205-windows-joint-backlog-discussion.md#q-005-bl-053-の対応方式) | BL-053 の対応方式 | 解決済み | Q-001 | LADR-004 |
| [Q-006](261205-windows-joint-backlog-discussion.md#q-006-bl-052-を確認する-os) | BL-052 を確認する OS | 解決済み | Q-007 | LADR-005 |
| [Q-007](261205-windows-joint-backlog-discussion.md#q-007-確認後の-codex-の更新) | 確認後の Codex の更新 | 解決済み | Q-006、Q-013 | LADR-005 |
| [Q-008](261205-windows-joint-backlog-discussion.md#q-008-bl-028-で使うポート) | BL-028 で使うポート | 解決済み | Q-009 | LADR-007 |
| [Q-009](261205-windows-joint-backlog-discussion.md#q-009-ファイアウォールの許可の方法) | ファイアウォールの許可の方法 | 解決済み | Q-008、Q-010、Q-016 | LADR-007 |
| [Q-010](261205-windows-joint-backlog-discussion.md#q-010-確認後のファイアウォール規則の扱い) | 確認後のファイアウォール規則の扱い | 解決済み | Q-009 | LADR-007 |
| [Q-011](261205-windows-joint-backlog-discussion.md#q-011-インストーラー版-powershell-7-の用意) | インストーラー版 PowerShell 7 の用意 | 解決済み | Q-001、Q-017 | LADR-011 |
| [Q-012](261205-windows-joint-backlog-discussion.md#q-012-agy-の開発元への報告) | agy の開発元への報告 | 解決済み | Q-002 | LADR-006 |
| [Q-013](261205-windows-joint-backlog-discussion.md#q-013-codex-の開発元への報告) | Codex の開発元への報告 | 解決済み | Q-007、Q-017 | LADR-008 |
| [Q-014](261205-windows-joint-backlog-discussion.md#q-014-kiro-cli-の-windows-評価の範囲) | Kiro CLI の Windows 評価の範囲 | 解決済み | Q-001 | LADR-009 |
| [Q-015](261205-windows-joint-backlog-discussion.md#q-015-bl-036-の扱い) | BL-036 の扱い | 解決済み | Q-018 | LADR-010 |
| [Q-016](261205-windows-joint-backlog-discussion.md#q-016-規則の追加を促す時点) | 規則の追加を促す時点 | 解決済み | Q-009、Q-010 | LADR-007 |
| [Q-017](261205-windows-joint-backlog-discussion.md#q-017-bl-051-で先送りする範囲) | BL-051 で先送りする範囲 | 解決済み | Q-001、Q-011、Q-013 | LADR-011 |
| [Q-018](261205-windows-joint-backlog-discussion.md#q-018-bl-036-の到達目標) | BL-036 の到達目標 | 解決済み | Q-015、Q-026、Q-029、Q-030 | LADR-010 |
| [Q-019](261205-windows-joint-backlog-discussion.md#q-019-新旧の版を併存させる方式) | 新旧の版を併存させる方式 | 取り下げ | Q-018、Q-024 | なし |
| [Q-020](261205-windows-joint-backlog-discussion.md#q-020-2026-07-28-での呼び出し元の識別) | 2026-07-28 での呼び出し元の識別 | 取り下げ | Q-018、Q-021、Q-022 | なし |
| [Q-021](261205-windows-joint-backlog-discussion.md#q-021-従来の接続での識別の扱い) | 従来の接続での識別の扱い | 取り下げ | Q-020 | なし |
| [Q-022](261205-windows-joint-backlog-discussion.md#q-022-2026-07-28-での参加の終わり方) | 2026-07-28 での参加の終わり方 | 取り下げ | Q-020、Q-023 | なし |
| [Q-023](261205-windows-joint-backlog-discussion.md#q-023-参加の鍵の保存先) | 参加の鍵の保存先 | 取り下げ | Q-020、Q-022 | なし |
| [Q-024](261205-windows-joint-backlog-discussion.md#q-024-2026-07-28-の受け付けの既定) | 2026-07-28 の受け付けの既定 | 取り下げ | Q-019、Q-025 | なし |
| [Q-025](261205-windows-joint-backlog-discussion.md#q-025-2026-07-28-の実機での確認) | 2026-07-28 の実機での確認 | 取り下げ | Q-018、Q-020、Q-024 | なし |
| [Q-026](261205-windows-joint-backlog-discussion.md#q-026-状態を持たない受け口での呼び出し元の識別) | 状態を持たない受け口での呼び出し元の識別 | 解決済み | Q-018、Q-020、Q-027、Q-028 | LADR-010 |
| [Q-027](261205-windows-joint-backlog-discussion.md#q-027-状態を持たない受け口での参加の終わり方) | 状態を持たない受け口での参加の終わり方 | 解決済み | Q-018、Q-022、Q-026 | LADR-010 |
| [Q-028](261205-windows-joint-backlog-discussion.md#q-028-状態を持たない受け口での参加の鍵の保存先) | 状態を持たない受け口での参加の鍵の保存先 | 解決済み | Q-023、Q-026 | LADR-010 |
| [Q-029](261205-windows-joint-backlog-discussion.md#q-029-待ち受けの取り消しが伝わらない場合の扱い) | 待ち受けの取り消しが伝わらない場合の扱い | 解決済み | Q-018 | LADR-010 |
| [Q-030](261205-windows-joint-backlog-discussion.md#q-030-停止の猶予の基準) | 停止の猶予の基準 | 解決済み | Q-018、Q-027 | LADR-010 |
| [Q-031](261205-windows-joint-backlog-discussion.md#q-031-cli-の方式の作り直し方) | CLI の方式の作り直し方 | 解決済み | Q-018、Q-026、Q-033、Q-034、Q-035 | LADR-012 |
| [Q-032](261205-windows-joint-backlog-discussion.md#q-032-方式の転換の後の実機での確認) | 方式の転換の後の実機での確認 | 解決済み | Q-018、Q-025、Q-026 | LADR-010 |
| [Q-033](261205-windows-joint-backlog-discussion.md#q-033-cli-の方式での-url-とトークンの渡し方) | CLI の方式での URL とトークンの渡し方 | 解決済み | Q-031、Q-034、Q-035 | LADR-012 |
| [Q-034](261205-windows-joint-backlog-discussion.md#q-034-cli-の方式での参加の鍵の保ち方) | CLI の方式での参加の鍵の保ち方 | 解決済み | Q-026、Q-031、Q-033 | LADR-012 |
| [Q-035](261205-windows-joint-backlog-discussion.md#q-035-connection-のコマンドの扱い) | connection のコマンドの扱い | 解決済み | Q-031、Q-033 | LADR-012 |
| [Q-036](261205-windows-joint-backlog-discussion.md#q-036-kiro-cli-が待ち受けの取り消しを伝えない場合の扱い) | Kiro CLI が待ち受けの取り消しを伝えない場合の扱い (停止点 S-1) | 解決済み | Q-018、Q-029 | LADR-013 |
| [Q-037](261205-windows-joint-backlog-discussion.md#q-037-windows-の-codex-の版が確認の後に変わった場合の扱い-停止点-s-4) | Windows の Codex の版が確認の後に変わった場合の扱い (停止点 S-4) | 解決済み | Q-036 | LADR-014 |
| [Q-038](261205-windows-joint-backlog-discussion.md#q-038-wsl-から-windows-の側のサーバーに到達できない場合の扱い-停止点-s-3) | WSL から Windows の側のサーバーに到達できない場合の扱い (停止点 S-3) | 解決済み | Q-037 | LADR-015 |
| [Q-039](261205-windows-joint-backlog-discussion.md#q-039-codex-01740-で基盤が応答の完了を判定できない場合の扱い) | Codex 0.174.0 で、基盤が応答の完了を判定できない場合の扱い | 解決済み | Q-037 | LADR-016 |
| [Q-040](261205-windows-joint-backlog-discussion.md#q-040-windows-で基盤が対話の画面を止めた後に-cli-の子孫のプロセスが残る場合の扱い) | Windows で、基盤が対話の画面を止めた後に CLI の子孫のプロセスが残る場合の扱い | 解決済み | Q-039 | LADR-016 |
| [Q-041](261205-windows-joint-backlog-discussion.md#q-041-windows-の-kiro-cli-が-git-のリポジトリでプロフィールを申告しない場合の扱い) | Windows の Kiro CLI が Git のリポジトリでプロフィールを申告しない場合の扱い | 解決済み | Q-036 | LADR-017 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261205-windows-joint-backlog-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 5 (2026-12-05。未回答と未解決の Q はなく、Q-019 から Q-025 は取り下げ)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-05 に承認

更新予定の成果物: 最終仕様の 10 章のとおり (`go.mod`、`go.sum`、`internal/server/`、`internal/tools/`、`internal/config/`、`internal/connection/`、`internal/loungecli/`、`cmd/agent-lounge-mcp/`、`scripts/interactive/`、`.agents/skills/agent-lounge-connect/scripts/`、`docs/ja/` の 4 つの文書、2 つの `SKILL.md`。必要な場合だけ `README.md` と `docs/agent-lounge-mcp-proposal.md`)

受入条件: 最終仕様の 11 章のとおり (自動テストと自己試験が WSL と Windows で通ること、各作業の受入条件を満たすこと、文書の検証済みの範囲が規則のとおりであること、後片付け、対策元と残課題一覧の更新、外部への送信をしていないこと)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-05 08:30 ごろ | 案件の開始 | 全体管理文書、検討用 Markdown (Q-001 から Q-015)、簡易 ADR (LADR-001) を作成。対策元 `../past/261202-kiro-backlog-backlog.md` に継続案件の開始を記録。1.1 と 1.2 は、この作成の中で続けて実施 |
| 2026-12-05 08:35 | Windows 側の環境の報告 | 主セッション経由で、Windows 側セッションの表示だけの確認の報告を受領。「対象と参照資料」と実施可能性の区分に反映し、Q-002 を、導入状況の調べ方から「BL-040 を再確認する agy の版と OS」に差し替え (利用者への提示の前) |
| 2026-12-05 08:52 | Q-001 から Q-015 の回答 | 利用者が検討用 Markdown に回答して保存 (版 1) |
| 2026-12-05 09:01 | 回答の検証と追加の質問 | Q-001 から Q-015 に回答者と Assessment を記録。Q-009 (促す時点) と Q-011 (先送りの範囲) は未解決。Q-015 の C により BL-036 を対象に加え、SDK v1.9.0 の事実を調査。Q-016 から Q-025 を追加し、版を 2 に更新。簡易 ADR に LADR-002 から LADR-010 を追加。作業 WBS を見直し (BL-036 を最初の作業に配置)。対策元の残課題一覧に方針を反映。この表の最初の 2 行の時刻は、記録の時に見積もりで書いていたため、ファイルの更新時刻に基づいて訂正 |
| 2026-12-05 09:10 | Q-016 から Q-019 の回答 | 利用者が検討用 Markdown に回答して保存 (版 2)。対話で「Q-018をCとしたので、それを前提にQを見直し、取り下げが必要なものを取り下げて」と指示 |
| 2026-12-05 09:20 | 回答の検証、取り下げ、追加の質問 | Q-016、Q-017 を解決済みにし、Q-009、Q-011 も解決済みに更新。Q-018 は C (状態を持たない受け口への転換。目的の要件を満たすことが条件) で、条件の成否が未確定のため未解決。Q-019 から Q-025 を取り下げ。要件の一覧と成否を調査して「対象と参照資料」に記録。Q-026 から Q-032 を追加し、版を 3 に更新。簡易 ADR の LADR-007、LADR-010 を更新し、LADR-011 を追加。作業 WBS の 4.1、4.2、4.11 を見直し |
| 2026-12-05 09:28 | Q-026 から Q-032 の回答 | 利用者が検討用 Markdown に回答して保存 (版 3) |
| 2026-12-05 09:31 | 回答の検証、試作、追加の質問 | Q-026 から Q-032 を解決済みに記録。Q-029 の B に従い、待ち受けの取り消しをサーバーの側で補う実装を試作し、成立を確認。Q-018 を解決済みに更新。Q-031 の B (常駐プロセスをなくす) で生じた分岐を、Q-033 から Q-035 として追加し、版を 4 に更新。簡易 ADR の LADR-010 を更新し、LADR-012 を追加。未回答が残るため、第 1 ゲートは未通過 |
| 2026-12-05 09:39 | Q-033 から Q-035 の回答 | 利用者が検討用 Markdown に回答して保存 (版 4)。Q-033 は B、Q-034 は A、Q-035 は B |
| 2026-12-05 09:53 | 第 1 ゲートの通過と最終仕様の作成 | Q-033 から Q-035 を解決済みに記録。未回答と未解決の Q、観点別の未解決がないことを確かめ、簡易 ADR の決定と回答の一致を確認して、第 1 ゲートを通過。参加の鍵による識別と理由のコードを試作で確認。最終仕様 `261205-windows-joint-backlog-design.md` を作成し、版を 5 に更新。作業 WBS の 4 章を、最終仕様の作業の一覧 (W-01 から W-31) に合わせて見直し。簡易 ADR の LADR-012 を更新。対策元の残課題一覧に最終仕様のパスを反映し、対象の状態を「対応中」に更新。最終仕様の承認待ち (第 2 ゲート) |
| 2026-12-05 11:06 | 第 2 ゲートの通過 | 利用者が対話で最終仕様を「承認します。」と回答。作業 (4 章) に着手 |
| 2026-12-05 11:17 | 停止点 S-1 での中断 | W-02 で、Kiro CLI 3.8.1 の待ち受けの取り消し (c) が 2 回とも成立せず、停止点 S-1 に当たった。ほかの 5 つの CLI と (a)、(b)、(d) は成立。結果は確認記録 `261205-windows-joint-backlog-validation.md` の 1 章。リポジトリは未変更。[Q-036](261205-windows-joint-backlog-discussion.md#q-036-kiro-cli-が待ち受けの取り消しを伝えない場合の扱い) を追加し、版を 6 に更新 |
| 2026-12-05 11:21 | Q-036 の回答と作業の再開 | 利用者が A を選択 (Kiro CLI の取り消しは制限事項として案内し、作業を続ける)。簡易 ADR に LADR-013 を追加。W-03 から再開 |
| 2026-12-05 22:20 | 停止点 S-4 での中断 | W-17 で、Windows の Codex のシナリオは 0.173.0 で案内なしに終わったが、全 CLI の実行の後に版が 0.174.0 に変わり、停止点 S-4 に当たった。結果は確認記録の 13 章。[Q-037](261205-windows-joint-backlog-discussion.md#q-037-windows-の-codex-の版が確認の後に変わった場合の扱い-停止点-s-4) を追加し、版を 7 に更新 |
| 2026-12-05 22:21 | Q-037 の回答と作業の再開 | 利用者が A を選択 (版の変化は利用者の別の操作による更新で、無視する)。簡易 ADR に LADR-014 を追加。W-17 を完了とし、W-18 以降を再開 |
| 2026-12-05 22:51 | 停止点 S-3 での中断 | W-18 で、WSL から Windows の側のサーバー (17788) への TCP の接続が時間切れになり、停止点 S-3 に当たった。結果は確認記録の 17 章。[Q-038](261205-windows-joint-backlog-discussion.md#q-038-wsl-から-windows-の側のサーバーに到達できない場合の扱い-停止点-s-3) を追加し、版を 8 に更新 |
| 2026-12-05 23:03 | Q-038 の回答と作業の再開 | 利用者が A を選択し、WSL のアドレスの範囲に限った規則を追加。簡易 ADR に LADR-015 を追加。W-18 を再開して完了 |
| 2026-12-06 08:42 | 想定外の結果による中断 | W-24 で、Codex 0.174.0 の完了の判定の不成立と、Windows の対話の画面の終了の後の子孫のプロセスの残りが見つかり、3 章に従って止めた。Q-039、Q-040 を追加し、版を 9 に更新 |
| 2026-12-06 08:44 | Q-039、Q-040 の回答と作業の再開 | 利用者が両方とも A を選択。簡易 ADR に LADR-016 を追加。基盤を直し、W-24 を再開 |
| 2026-12-06 09:02 | 想定外の結果の確認 | W-25 で、Windows の Kiro CLI が Git のリポジトリでプロフィールを申告せずに参加した (K-02、K-03)。Q-041 を追加し、版を 10 に更新。W-24 のやり直しは続行 |
| 2026-12-06 09:03 | Q-041 の回答 | 利用者が A を選択。簡易 ADR に LADR-017 を追加。指示ファイルでの回避を Windows で確かめる |
| 2026-12-06 09:31 | 作業の完了と第 3 ゲートの提示 | W-01 から W-31 を完了。対策元の残課題一覧を最終の状態に更新し、残課題一覧 `261205-windows-joint-backlog-backlog.md` (BL-055 から BL-059 を新設) を作成。成果物を利用者に提示 |
| 2026-12-06 11:13 | 第 3 ゲートの通過 | 利用者が対話で「承認」と回答。スキルを完了 |
| 2026-12-06 12:57 | 並行案件 kiro-windows との統合 | main の、同じ対策元 (`../past/261202-kiro-backlog-backlog.md`) から並行して進めた案件 `kiro-windows` をマージ。利用者の判断で、両方の案件の記録を残して統合。この案件の新しい課題を BL-054〜BL-058 から BL-055〜BL-059 に振り直し (案件 `kiro-windows` の BL-054 と重なったため)。案件 `kiro-windows` の残課題一覧の全項目を、この案件で解消したか、残課題一覧 `261205-windows-joint-backlog-backlog.md` へ転記 (BL-054 を追加、BL-035 から Windows の Grok の許可の画面を除外、BL-056 に Kiro CLI 3.8.1 の K-02 の結果を追加)。案件 `kiro-windows` の記録 6 件を `../past/` へ移動 |

## 反映と検証の記録

未着手。作業後の対応箇所、検証結果、未完了項目を記録します。
