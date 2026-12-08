<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-08 06:43:51 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-remaining-backlog-overview.md` (全体管理文書)、`261208-remaining-backlog-discussion.md` (検討用 Markdown)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261208 残課題の続き 簡易 ADR

ファイル名: `261208-remaining-backlog-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR (Architecture Decision Record: 設計判断の記録) です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-この案件で扱う残課題) | この案件で扱う残課題 | 2026-12-08 | 対話での指示 |
| [LADR-002](#ladr-002-windows-の側の作業の担い手) | Windows の側の作業の担い手 | 2026-12-08 | 対話での指示、[Q-006](261208-remaining-backlog-discussion.md#q-006-仮想マシン-test-bed-の操作の方法) |
| [LADR-010](#ladr-010-作業の分担とレビュー) | 作業の分担とレビュー | 2026-12-08 | 対話での指示 (第 2 ゲートの承認) |
| [LADR-003](#ladr-003-承認とコミットの進め方) | 承認とコミットの進め方 | 2026-12-08 | [Q-001](261208-remaining-backlog-discussion.md#q-001-最終仕様の承認の単位)、[Q-002](261208-remaining-backlog-discussion.md#q-002-コミットとプッシュの時期) |
| [LADR-004](#ladr-004-bl-064-の-windows-の確認の範囲) | BL-064 の Windows の確認の範囲 | 2026-12-08 | [Q-003](261208-remaining-backlog-discussion.md#q-003-bl-064-の確認の範囲)、[Q-004](261208-remaining-backlog-discussion.md#q-004-windows-に残る旧名の登録と保存場所)、[Q-005](261208-remaining-backlog-discussion.md#q-005-windows-の確認で-cli-の設定に加わる記録の扱い) |
| [LADR-005](#ladr-005-bl-051-の仮想マシンでの確認の方法) | BL-051 の仮想マシンでの確認の方法 | 2026-12-08 | [Q-006](261208-remaining-backlog-discussion.md#q-006-仮想マシン-test-bed-の操作の方法)、[Q-007](261208-remaining-backlog-discussion.md#q-007-仮想マシンに入れるもの)、[Q-008](261208-remaining-backlog-discussion.md#q-008-codex-の開発元への報告の送信)、[Q-017](261208-remaining-backlog-discussion.md#q-017-確認の後の仮想マシンの状態)、[Q-018](261208-remaining-backlog-discussion.md#q-018-test-bed-を戻す先)、[Q-026](261208-remaining-backlog-discussion.md#q-026-ssh-での確認の条件) |
| [LADR-006](#ladr-006-bl-031-の権限の区分) | BL-031 の権限の区分 | 2026-12-08 | [Q-009](261208-remaining-backlog-discussion.md#q-009-bl-031-で扱う機能)、[Q-010](261208-remaining-backlog-discussion.md#q-010-権限の区分で分ける操作)、[Q-019](261208-remaining-backlog-discussion.md#q-019-管理者の区分の指定の方法)、[Q-020](261208-remaining-backlog-discussion.md#q-020-mcp-で提供する管理の操作)、[Q-021](261208-remaining-backlog-discussion.md#q-021-ユーザー-local-の権限の区分) |
| [LADR-007](#ladr-007-bl-031-の接続元の制限) | BL-031 の接続元の制限 | 2026-12-08 | [Q-011](261208-remaining-backlog-discussion.md#q-011-接続元の制限の単位)、[Q-012](261208-remaining-backlog-discussion.md#q-012-リバース-プロキシ経由の接続元)、[Q-022](261208-remaining-backlog-discussion.md#q-022-プロキシ経由でのユーザーごとの接続元の制限)、[Q-028](261208-remaining-backlog-discussion.md#q-028-信頼するプロキシの指定の形) から [Q-032](261208-remaining-backlog-discussion.md#q-032-接続元の制限を設定していないユーザーの扱い)、[Q-034](261208-remaining-backlog-discussion.md#q-034-読めない-x-forwarded-for-の扱い-q-030-の見直し) |
| [LADR-008](#ladr-008-トークンの接頭辞) | トークンの接頭辞 | 2026-12-08 | [Q-013](261208-remaining-backlog-discussion.md#q-013-トークンの接頭辞-alm_)、[Q-023](261208-remaining-backlog-discussion.md#q-023-トークンの新しい接頭辞)、[Q-024](261208-remaining-backlog-discussion.md#q-024-旧い接頭辞のトークンの扱い) |
| [LADR-009](#ladr-009-bl-013-の英訳) | BL-013 の英訳 | 2026-12-08 | [Q-014](261208-remaining-backlog-discussion.md#q-014-英訳する文書の範囲)、[Q-015](261208-remaining-backlog-discussion.md#q-015-readme-の言語の構成)、[Q-016](261208-remaining-backlog-discussion.md#q-016-英訳の作業の順序)、[Q-025](261208-remaining-backlog-discussion.md#q-025-agy-に英訳させる方法)、[Q-027](261208-remaining-backlog-discussion.md#q-027-github-の概要の英語化) |

## LADR-001 この案件で扱う残課題

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

案件 `agent-backlog` と `codex-trust` の合意フローは完了し、それぞれの残課題一覧に未着手の項目が残っています。利用者の指示「docs/prompts/current の残件から推進可能なものを進めてください」を受け、新しい継続案件で扱う項目を決める必要がありました。

### 得られた事実

- 未着手の項目は、`261206-codex-trust-backlog.md` の BL-064 と、`261206-agent-backlog-backlog.md` の BL-055、BL-013、BL-030、BL-031、BL-035、BL-040、BL-051、Kiro CLI native Linux、BL-054 です。
- この環境 (WSL 2) から、Windows の相互運用でコマンドを実行でき、Windows の側に 6 つの CLI と Python があります。Hyper-V の仮想マシン `test-bed` があります (`Get-VM`)。
- 物理的に別のマシン (BL-030) と、WSL ではない Linux (BL-035 の一部、Kiro CLI native Linux) の環境はありません。BL-055 と BL-040 の残りは、開発元への報告の送信 (外部への送信) です。BL-054 は再発を待つ項目です。

### 決定

この案件では、BL-064、BL-051、BL-031、BL-013 の 4 件を扱います。BL-051 のインストーラー版の PowerShell 7 の確認は、Hyper-V の仮想マシンで行います。ほかの項目は対象外とし、この案件の残課題一覧へ転記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:21 以降 | 対話での意向確認 (複数選択) | BL-064、BL-031、BL-013、BL-051 | 「BL-051 は、Hyper-V のマシンで検証する。」 | 新規に決定 |

## LADR-002 Windows の側の作業の担い手

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

BL-064 と BL-051 には、Windows の実機での確認が含まれます。このセッション (watercooler-main-WSL) は Linux (WSL) で動いており、Windows の側の作業を誰が行うかを決める必要がありました。

### 得られた事実

- Windows の側に、Claude Code の Remote Control のセッション watercooler-sub-Win があり、このセッションからメッセージを送れます (`ListAgents` の一覧)。
- `docs/ja/interactive-verification.md` は、基盤を OS ごとにその OS の Python で独立して動かす構成で、Windows の側の確認に WSL は要らないと定めています。

### 決定

Windows の側の作業 (Windows の実機の確認、仮想マシンの操作、Windows での自己試験) は、watercooler-sub-Win が Windows の側で実行し、結果をこのセッションに返します。このセッションは、検討文書、最終仕様、成果物の文書、Linux の側の作業を担います。各ゲートの承認と書き込みの境界は、watercooler-sub-Win の作業にも適用します。例外として、仮想マシン `test-bed` の作業は、接続の設定が WSL の側にあるため、このセッションが SSH で行います (LADR-005)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:21 以降 | 対話での指示 | - | 「watercooler-sub-Win という名前のエージェントが Windows 側に待機しているので、連携して作業してください。」 | 新規に決定 |
| 2026-12-08 05:54 | [Q-006](261208-remaining-backlog-discussion.md#q-006-仮想マシン-test-bed-の操作の方法) | D: その他 | 「その鍵を作業後に受け取って継続する」 | 決定を補足 (仮想マシンの作業はこのセッションが行う例外) |

## LADR-003 承認とコミットの進め方

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

4 件の課題の最終仕様を、課題ごとに承認するか、まとめて承認するかと、成果物のコミットとプッシュの時期を決める必要がありました。

### 得られた事実

- 文書の検証済みの範囲に書く CI (GitHub Actions の 3 つの OS) の結果は、プッシュの後にしか得られません。前案件では、プッシュまで CI の結果が未確認として残りました (BL-062、BL-065)。

### 決定

- 最終仕様 `261208-remaining-backlog-design.md` は、4 件の課題の合意がそろってから、まとめて 1 回で承認を受けます。
- 承認の後は、課題ごとに、作業と局所の検証の後にコミットして `main` へプッシュし、CI の結果を確かめて文書に反映します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-001](261208-remaining-backlog-discussion.md#q-001-最終仕様の承認の単位) | B: 4 件の合意がそろってから、まとめて 1 回で承認する | なし | 新規に決定 |
| 2026-12-08 05:54 | [Q-002](261208-remaining-backlog-discussion.md#q-002-コミットとプッシュの時期) | A: 課題ごとに、作業と局所の検証の後にコミットしてプッシュし、CI を確かめる | なし | 決定を補足 (コミットとプッシュ) |

## LADR-004 BL-064 の Windows の確認の範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

BL-064 で、Windows の実機で確かめる範囲と、Windows の側の旧名の名残と、確認で CLI の設定に加わる記録の扱いを決める必要がありました。

### 得られた事実

- Windows の側 (watercooler-sub-Win の調査、読むだけ): リポジトリの複製の `HEAD` は `064346b`。Python 3.14.3、pywinpty 3.1.2。Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2。サーバーの Windows 向けの実行ファイルはなく、6 つの CLI のどれにも旧名と新名の MCP の登録はない。
- 旧名の保存場所 `%LOCALAPPDATA%\agent-lounge-mcp` は、空のフォルダーだけ。`~/.claude.json` に旧名のリポジトリのパスの記録 (`projects`、`githubRepoPaths`)、Grok の履歴に旧名のフォルダーがある。

### 決定

- Windows の実機で、(a) 信頼の画面を出さない起動の指定 (Codex、agy)、(b) 名前を変えたサーバーの 6 つの CLI への登録、基盤のシナリオ 1 から 6、CLI の方式 (`connection add`) と保存場所、(c) 基盤の自己試験の全件を確かめます。
- 空の旧名の保存場所 `%LOCALAPPDATA%\agent-lounge-mcp` を取り除きます。`.claude.json` の記録と Grok の履歴は残します。
- 確認で各 CLI の設定に加わる記録は許容し、取り除かず、件数を記録します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-003](261208-remaining-backlog-discussion.md#q-003-bl-064-の確認の範囲) | A: (a)、(b)、(c) のすべて | なし | 新規に決定 |
| 2026-12-08 05:54 | [Q-004](261208-remaining-backlog-discussion.md#q-004-windows-に残る旧名の登録と保存場所) | A: 空の旧名の保存場所だけを取り除く | なし | 決定を補足 (旧名の名残) |
| 2026-12-08 05:54 | [Q-005](261208-remaining-backlog-discussion.md#q-005-windows-の確認で-cli-の設定に加わる記録の扱い) | A: 加わった記録を許容し、取り除かない (件数は記録する) | なし | 決定を補足 (加わる記録) |

## LADR-005 BL-051 の仮想マシンでの確認の方法

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

BL-051 の、インストーラー版の PowerShell 7 での Codex のサンドボックスの確認を、Hyper-V の仮想マシン `test-bed` でどう行うかを決める必要がありました。

### 得られた事実

- `test-bed` は、ほかのセッション back-wsl が別のリポジトリの検証に使っています。back-wsl の回答 (2026-12-08): 接続は SSH (この WSL の同じユーザーの `~/.ssh/config` の `Host test-bed`、ホストの中継を ProxyCommand に使う)。ゲストは Windows 11 Enterprise 10.0.26300 で、Node.js、npm、Codex、PowerShell 7 (Store 版、MSI 版とも)、Git はない。チェックポイントは「test-bed - (2026/12/07 - 6:42:31)」とその子の「before-bl134-ssh-setup」で、どちらへ戻しても SSH の設定は消える。back-wsl の作業の終わりは未確定。
- 報告の文面は、確認記録 `../past/261205-windows-joint-backlog-validation.md` の 21.1 にある。

### 決定

- back-wsl の作業が終わった後、このセッション (watercooler-main-WSL) が、back-wsl の SSH の設定 (`ssh test-bed`) で test-bed に接続して作業します (LADR-002 の例外)。確認は SSH のセッションで行い、その条件を検証済みの範囲に書きます。
- 準備は可能な限りエージェントが行い、足りないもの (PowerShell 7 の MSI、Node.js、Codex) を入れます。Codex のログインだけを利用者が行います。
- 確認の結果を Codex の開発元への報告の文面に反映し、送信は残課題に残します。
- この案件の作業の直前に新しいチェックポイントを作り、確認の結果を記録した後にそこへ戻します (back-wsl の SSH の設定は残ります)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-006](261208-remaining-backlog-discussion.md#q-006-仮想マシン-test-bed-の操作の方法) | D: その他 | 「セッション bask-wsl が今 test-bed に接続して利用中なので、その鍵を作業後に受け取って継続する。セッション間通信で聞いてください。」(`back-wsl` と解釈) | 新規に決定 |
| 2026-12-08 05:54 | [Q-007](261208-remaining-backlog-discussion.md#q-007-仮想マシンに入れるもの) | A: 足りないものはエージェントが入れ、Codex のログインは利用者が行う | 「準備は可能な限りエージェントが行ってください。」 | 決定を補足 (準備) |
| 2026-12-08 05:54 | [Q-008](261208-remaining-backlog-discussion.md#q-008-codex-の開発元への報告の送信) | B: 文面に反映するだけで、送信は残課題に残す | なし | 決定を補足 (報告) |
| 2026-12-08 05:54 | [Q-017](261208-remaining-backlog-discussion.md#q-017-確認の後の仮想マシンの状態) | A: 結果を記録した後、既存のチェックポイントに戻す | なし | 決定を補足 (確認の後に戻す)。戻す先は、back-wsl の利用が分かったため Q-018 で確認中 |
| 2026-12-08 06:02 | [Q-018](261208-remaining-backlog-discussion.md#q-018-test-bed-を戻す先) | A: 作業の直前に新しいチェックポイントを作り、確認の後にそこへ戻す | なし | 決定を変更 (戻す先を、新しいチェックポイントにした) |
| 2026-12-08 06:02 | [Q-026](261208-remaining-backlog-discussion.md#q-026-ssh-での確認の条件) | A: SSH のセッションで確かめ、その条件を検証済みの範囲に書く | なし | 決定を補足 (確認の条件) |


## LADR-006 BL-031 の権限の区分

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

BL-031 (トークンの運用) のうち、この案件で作る機能と、権限の区分で分ける操作を決める必要がありました。

### 得られた事実

- 今の認証は、トークンのハッシュ値でユーザーを引くだけで、ユーザーに区分の属性はありません (`internal/auth/auth.go`、`internal/store/users.go`)。管理は、データベース ファイルを開ける人が管理コマンドで行います。

### 決定

- この案件で、権限の区分と、接続元の制限 (LADR-007) の両方を作ります。
- 権限の区分は「管理者」と「一般」の 2 つです。書き込みを制限する区分 (読み取り専用、共有の空間への書き込みの制限) は作りません。
- 管理者の区分は、管理コマンドだけで指定します (`user add --admin`、`user role`)。MCP のツールで区分は変えられません。
- 管理者に MCP のツールで提供する管理の操作は、ユーザーの一覧、トークンの有効期限の変更、ユーザーの削除、接続元の制限の変更の 4 つです。トークンの発行と、セッション、メッセージ、メモリの管理は提供しません。
- トークンのない要求のユーザー `local` は常に一般とし、管理の操作には管理者のトークンを求めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-009](261208-remaining-backlog-discussion.md#q-009-bl-031-で扱う機能) | A: (2) 権限の区分、B: (3) 接続元の制限 | なし | 新規に決定 |
| 2026-12-08 05:54 | [Q-010](261208-remaining-backlog-discussion.md#q-010-権限の区分で分ける操作) | C: 管理の操作を、管理者の区分のユーザーに MCP のツールで提供する | 「権限として、書き込みを制限する運用は、このMCPの目的からすると想定しなくてよいが、管理操作はできたほうがいい。」 | 決定を補足 (区分の内容) |
| 2026-12-08 06:02 | [Q-019](261208-remaining-backlog-discussion.md#q-019-管理者の区分の指定の方法) | A: 管理コマンドだけで指定する | なし | 決定を補足 (指定の方法) |
| 2026-12-08 06:02 | [Q-020](261208-remaining-backlog-discussion.md#q-020-mcp-で提供する管理の操作) | A、B、C、D: ユーザーの一覧、有効期限の変更、ユーザーの削除、接続元の制限の変更 | なし | 決定を補足 (提供する操作) |
| 2026-12-08 06:02 | [Q-021](261208-remaining-backlog-discussion.md#q-021-ユーザー-local-の権限の区分) | A: `local` は常に一般 | なし | 決定を補足 (`local`) |


## LADR-007 BL-031 の接続元の制限

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

接続元のアドレスによる制限を、どの単位で指定し、リバース プロキシを経由した要求をどう判定するかを決める必要がありました。

### 得られた事実

- リバース プロキシを前段に置く構成では、サーバーに届く要求の接続元はプロキシのアドレスになります。本来の接続元は `X-Forwarded-For` ヘッダーにありますが、要求の送り手が偽れます。

### 決定

- 許可する接続元は、ユーザーごとに管理コマンドで指定し、データベースに保存します。接続元の制限を設定していないユーザーは、どこからでも使えます (今と同じ)。
- 信頼するプロキシは、起動のオプション `--trusted-proxy` (アドレスまたは CIDR、くり返し指定可) で明示します。指定がなければ、`X-Forwarded-For` は読まず、直接の接続元で判定します。
- 信頼するプロキシから届いた要求は、`X-Forwarded-For` を右から辿り、信頼するプロキシでない最初の値を接続元にし、その左は読みません。すべて信頼するプロキシなら、最も左の値を接続元にします。ヘッダーがない場合は、直接の接続元 (プロキシのアドレス) を接続元にします。右から辿る途中で読めない値に当たった場合は、接続元を「不明」とし、許可の一覧があるユーザーは拒否します (クライアントが書ける左側の値で、接続元をプロキシのアドレスにすり替えられないようにするため)。
- `Forwarded` (RFC 7239) は読みません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-011](261208-remaining-backlog-discussion.md#q-011-接続元の制限の単位) | A: ユーザーごと (管理コマンドで指定し、データベースに保存する) | なし | 新規に決定 |
| 2026-12-08 05:54 | [Q-012](261208-remaining-backlog-discussion.md#q-012-リバース-プロキシ経由の接続元) | A: 直接の接続元だけで判定し、プロキシの設定で制限するよう案内する | なし | 決定を補足 (プロキシ経由)。Q-011 との組み合わせの影響を Q-022 で確認中 |
| 2026-12-08 06:02 | [Q-022](261208-remaining-backlog-discussion.md#q-022-プロキシ経由でのユーザーごとの接続元の制限) | B: Q-012 を見直し、信頼するプロキシの指定と `X-Forwarded-For` の読み取りを加える | なし | 決定を変更 (直接の接続元だけの判定から、信頼するプロキシの `X-Forwarded-For` を読む方式へ) |
| 2026-12-08 06:24 | [Q-028](261208-remaining-backlog-discussion.md#q-028-信頼するプロキシの指定の形) | A: `--trusted-proxy` で明示する | なし | 決定を補足 (指定の形) |
| 2026-12-08 06:24 | [Q-029](261208-remaining-backlog-discussion.md#q-029-x-forwarded-for-から接続元を選ぶ規則) | A: 右から辿り、信頼するプロキシでない最初の値 | なし | 決定を補足 (選ぶ規則) |
| 2026-12-08 06:24 | [Q-030](261208-remaining-backlog-discussion.md#q-030-x-forwarded-for-がない場合の扱い) | A: 直接の接続元を接続元とする | なし | 決定を補足 (ヘッダーがない場合) |
| 2026-12-08 06:24 | [Q-031](261208-remaining-backlog-discussion.md#q-031-forwarded-ヘッダーの扱い) | A: `X-Forwarded-For` だけを読む | なし | 決定を補足 (`Forwarded`) |
| 2026-12-08 06:24 | [Q-032](261208-remaining-backlog-discussion.md#q-032-接続元の制限を設定していないユーザーの扱い) | A: どこからでも使える (今と同じ) | なし | 決定を補足 (未設定のユーザー) |
| 2026-12-08 08:44 | [Q-034](261208-remaining-backlog-discussion.md#q-034-読めない-x-forwarded-for-の扱い-q-030-の見直し) | A: 右から辿って確定し、途中の読めない値は「不明」 | なし | 決定を変更 (Q-030 の、読めない値は直接の接続元とする扱いを置き換え。実装のレビューで見つかったすり抜けへの対処) |


## LADR-008 トークンの接頭辞

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

トークンの接頭辞が、旧名 (agent-lounge-mcp) に由来する `alm_` のままでした。この案件で扱うかを決める必要がありました。

### 得られた事実

- `internal/auth/auth.go` の `TokenPrefix = "alm_"`。`docs/ja/reference.md` の「トークンの形」。名前の変更の案件 (`../past/261206-rename-watercooler-*`) の記録に、トークンの接頭辞の判断はありません。

### 決定

- トークンの接頭辞を、`alm_` から `awm_` に変えます (全体で 47 文字、長さは同じ)。
- 旧い接頭辞 `alm_` のトークンは受け付けません。既存のトークンは `user rotate` で発行し直します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-013](261208-remaining-backlog-discussion.md#q-013-トークンの接頭辞-alm_) | A: この案件で扱う | なし | 新規に決定 |
| 2026-12-08 06:02 | [Q-023](261208-remaining-backlog-discussion.md#q-023-トークンの新しい接頭辞) | A: `awm_` | なし | 決定を補足 (新しい接頭辞) |
| 2026-12-08 06:02 | [Q-024](261208-remaining-backlog-discussion.md#q-024-旧い接頭辞のトークンの扱い) | A: 受け付けない (完全な移行) | なし | 決定を補足 (旧い接頭辞) |


## LADR-009 BL-013 の英訳

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

BL-013 で、英訳する文書の範囲、README の言語の構成、作業の順序と担い手を決める必要がありました。

### 得られた事実

- `docs/ja/` の文書は 4 つ (`reference.md`、`user-guide.md`、`cli-without-mcp.md`、`interactive-verification.md`)。`docs/agents-watercooler-mcp-proposal.md` は、`AGENTS.md` の規定で日本語のみ。
- 参考のリポジトリ `/home/user/backscratcher-mcp` は、`README.md` と `docs/README.md` を、冒頭に `[English](#english) | [日本語](#日本語)` を置いて `## English`、`## 日本語` の順に併記し、文書の本体を `docs/en/` と `docs/ja/` に分けています。
- agy 1.5.25 は、非対話の実行 (`-p`) と編集の自動の許可 (`--mode accept-edits`) に対応しています。

### 決定

- `docs/ja/` の 4 文書すべてを `docs/en/` に英訳します。
- `README.md` と `docs/README.md` は、1 つのファイルに英語、日本語の順に併記します。`docs/` の下の文書は、言語ごとのフォルダー (`docs/en/`、`docs/ja/`) に置きます。
- 英訳は、ほかの 3 件の課題の文書の変更の後に行います。
- 英訳の作業は agy が行います。このセッションが文書ごとに agy を非対話 (`agy -p`) で起動して訳させ、結果を確認し、修正も agy に指示します。agy の起動に `--dangerously-skip-permissions` を付けてよいです。
- GitHub の概要の英語の文面を最終仕様で承認した後、英訳の作業の終わりに設定します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 05:54 | [Q-014](261208-remaining-backlog-discussion.md#q-014-英訳する文書の範囲) | B: `docs/ja/` の 4 文書すべてと 2 つの README | 「agy に実施させること。」 | 新規に決定 |
| 2026-12-08 05:54 | [Q-015](261208-remaining-backlog-discussion.md#q-015-readme-の言語の構成) | C: その他 | 「参考: /home/user/backscratcher-mcp。代表的ファイルはA, docs配下は言語別。」 | 決定を補足 (README の構成) |
| 2026-12-08 05:54 | [Q-016](261208-remaining-backlog-discussion.md#q-016-英訳の作業の順序) | A: ほかの 3 件の文書の変更の後に訳す | なし | 決定を補足 (順序) |
| 2026-12-08 06:02 | [Q-025](261208-remaining-backlog-discussion.md#q-025-agy-に英訳させる方法) | A: このセッションが agy を非対話で起動して訳させ、結果を確認する | 「--dangerously-skip-permissions の付与を許可する。」 | 決定を補足 (agy の動かし方) |
| 2026-12-08 06:02 | [Q-027](261208-remaining-backlog-discussion.md#q-027-github-の概要の英語化) | A: 文面を最終仕様で承認した後、英訳の作業の終わりに設定する | なし | 決定を補足 (GitHub の概要) |

## LADR-010 作業の分担とレビュー

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

最終仕様の承認の際に、作業の進め方 (仮想マシンの調整、Codex の利用の上限、ほかのエージェントの活用、レビュー) について指示がありました。

### 得られた事実

- この環境で、Grok、agy、Kiro CLI、Codex、Copilot CLI、Claude Code の CLI が使えます。
- 仮想マシン `test-bed` は、別のセッション back-wsl が先に使っています (LADR-005)。

### 決定

- 仮想マシンの作業は、先に使っている back-wsl の作業と調整してから行います。
- Codex (BL-064 のシナリオ、BL-051 の確認) が利用の上限で使えない場合は、回復を待ってから行います。
- 作業には Grok (推論の強さ High) を活用し、このセッションが作業の管理とレビューを行います。Grok は `--permission-mode bypassPermissions` で起動して構いません (テストの実行を含めて任せます)。agy と Kiro CLI も使えます。英訳は agy が行います (LADR-009)。
- 複雑な変更 (BL-031 の製品の変更など) は、Fable にレビューを依頼します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 06:33 | 対話での指示 | 最終仕様の承認 | 「承認。Hyper-Vは先行作業と調停すること。codexは5時間リミットが近いので、利用不可の場合は待機して回復後に実施。進行には grok の High も活用し、あなたが管理レビューしてください。その他、agy, kiro-cli も利用可能です。複雑な案件はFableに頼んでレビューしてもらってください。」 | 新規に決定 |
| 2026-12-08 06:43 | 対話での指示 | - | 「Grok を bypassPermissions で起動することを許可します。」 | 決定を補足 (Grok の起動のモード) |
