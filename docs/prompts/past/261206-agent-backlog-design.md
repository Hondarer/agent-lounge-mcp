<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-06 14:05:27 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SponDCPhq87HoFyKQ (作成: kiro (claude-opus-5.5) / セッション ID: sess_c6fa37c7-b21d-4c3e-b3aa-d23e5c5bba20)
稼働 OS: Linux (WSL)
上流文書: `261206-agent-backlog-overview.md` (全体管理文書)、`261206-agent-backlog-discussion.md` (検討用 Markdown)、`261206-agent-backlog-lightadr.md` (簡易 ADR)、`../past/261205-windows-joint-backlog-backlog.md` (対策元の残課題一覧)。いずれも削除されている場合や、`../past/` へ移動されている場合があります。
下流文書: `261206-agent-backlog-validation.md` (確認記録)、`261206-agent-backlog-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 エージェントで進める残課題 最終仕様

ファイル名: `261206-agent-backlog-design.md`

## 1. 目的と範囲

残課題一覧 `../past/261205-windows-joint-backlog-backlog.md` のうち、利用者の操作、外部への送信、新しい環境の用意なしに、エージェントだけで進められる 4 件を対策します。製品のコードの変更は BL-059 だけを確定とし、BL-055 と BL-056 のサーバーの文の変更は、確認の結果を見て、停止点で利用者が決めた場合だけ行います。

| 課題 ID | 今回行う内容 | 種別 | 実施する OS |
|---|---|---|---|
| BL-059 | CLI の方式が集めたプロフィールの値から、前後の空白と改行 (CRLF を含む) を取り除いてから送信と保存を行う | 実装、自動テスト | WSL (自動テストは Windows でも実行) |
| BL-055 | Copilot CLI が、参加が時間で終わった後の `key_unknown` の後に参加し直さない現象の再現と、Copilot CLI の側かモデルの判断かの切り分け。サーバーの文の変更の候補の提示 (適用は停止点の後)。開発元への報告の文面の作成 (送らない) | 確認、条件付きの実装、文面 | WSL、Windows |
| BL-058 | Windows での、Claude Code、Codex、Copilot CLI、Grok の参加の終わりの後とサーバーの起動し直しの後の動作、MCP を登録していない 5 つの CLI からの CLI の方式の利用、6 つの CLI が使うプロトコルの版の確認と、検証済みの範囲の更新 | 確認、文書 | Windows |
| BL-056 | Kiro CLI のモデルを固定した、WSL と Windows の比較。`watercooler_join` の説明文でプロフィールの申告を促す余地の確認 (変更は停止点の後) | 確認、条件付きの実装 | WSL、Windows |

Table: 対象の課題

対象外 (この案件の残課題一覧へ転記します): BL-013、BL-030、BL-031、BL-035、BL-040、BL-051、BL-054、Kiro CLI native Linux。次の作業も行いません。

- Kiro CLI の版の変更 (3.8.1 へ戻す比較を含む)。CLI の自動の更新で版が変わった場合は、実際の版を記録します。
- 開発元への報告の送信。文面は確認記録に書き、送信は残課題一覧に残します。
- 検証の基盤 (`scripts/interactive/`) の変更。確認のための一時的な手順は、セッションの一時フォルダーに置き、リポジトリに入れません。基盤の不具合が見つかった場合は、3 章に従って止めます。

## 2. 環境と体制

### 2.1 環境

| 項目 | WSL 側 | Windows 側 |
|---|---|---|
| OS、CPU | Linux x86_64 (WSL 2)、Intel Xeon Gold 6254 | Windows 11 Pro for Workstations 26H2 (x64)、同じマシン |
| Go | 1.27.4 | 1.27.4 |
| Python | 3.12.15 | 3.14.3 (pywinpty) |
| シェル | bash | PowerShell 7.7.0 (Microsoft Store 版)、Windows PowerShell 5.1 |
| Claude Code | 2.1.337 | 2.1.336 |
| Codex | 0.174.0 | 0.174.0 |
| Copilot CLI | 1.0.121 | 1.0.121 |
| Grok | 1.0.104 | 1.0.104 |
| agy | 1.5.25 | 1.5.25 |
| Kiro CLI | 3.8.2 | 3.8.2 |

Table: 環境 (前の案件の確認の終わりの時点の版)

実施の時点の版を、各作業の前に記録します (各 CLI の版を表示するコマンド)。版が上の表と違っても、それだけでは止めません。確認記録と文書の検証済みの範囲には、実際の版を書きます。リポジトリは `main` の `d92ee5b` から始めます。

### 2.2 実施者

| 実施者 | 役割 |
|---|---|
| WSL 側 | WSL 側の主セッションと、その下で動くエージェント。リポジトリへの書き込み (コード、文書、記録)、WSL での実行と確認、Windows 側への依頼と結果の記録、利用者への提示と停止点での確認を行います |
| Windows 側セッション | Windows 側の Claude Code のセッション。WSL 側が依頼したコマンドの実行と、結果の報告だけを行います。リポジトリ (Windows 側の作業フォルダーを含む) への書き込みとコミットは行いません |
| 利用者 | 最終仕様と成果物の承認、停止点での判断、CLI のログイン (必要な場合)、コミットとプッシュの指示、開発元への報告の送信を行います |

Table: 実施者

- Windows 側セッションは、別の案件のセッションからも連絡を受けています。WSL 側は、依頼のたびに、案件の名前 (`agent-backlog`) と作業 ID (`W-xx`) を先頭に書きます。
- WSL 側は、依頼ごとに、実行するコマンド、作業フォルダー、報告してほしい項目 (終了コード、出力の要旨、CLI の版、サーバーの診断の行) を示します。Windows 側セッションの報告は、WSL 側が確認記録に書きます。
- Windows 向けの実行ファイルは、WSL 側でクロスビルドし (`make dist`)、Windows 側セッションが Windows の一時フォルダーへ複製して使います。

## 3. 共通の条件

この章の条件は、すべての作業に適用します。

- **ネットワーク**: 確認用のサーバーは、ループバック (`127.0.0.1`) の、使われていないポートだけで待ち受けます。`--allow-remote` と `0.0.0.0` は使いません。ファイアウォールの規則は、追加も削除もしません。Windows でファイアウォールの許可のダイアログが出た場合は、操作せずに作業を止め、利用者に確認します。
- **CLI の設定**: CLI の利用者の設定は変えません。変えてよいのは、この仕様に定めた試験用の登録と解除 (名前は `agents-watercooler`。基盤と同じ) と、Kiro CLI の一時フォルダーの専用の agent 設定だけです。登録の前に、各 CLI の一覧で、同じ名前の登録がないことを確かめます。この確認で作ったものではない `agents-watercooler` の登録がある場合は、触れずに作業を止め、利用者に確認します。確認の後に解除し、一覧で残っていないことを確かめます。
- **モデル**: Kiro CLI のモデルは、起動の引数 (`--model`) でその実行だけに指定します。既定のモデルの設定は変えません。ほかの CLI は、既定のモデルのままにします。
- **プロセス**: 止めるのは、この確認で起動したプロセス (記録した PID、プロセス グループ、親子関係で確かめたもの) だけです。名前やパターンでの一括の終了は使いません。
- **履歴**: 各 CLI が利用者のフォルダーに残す履歴と記録は、片付けの対象にしません。調べるために読む場合は、その試行の時間の範囲だけを読み、要旨だけを確認記録に書きます。
- **確認用のデータ**: データベース、ログ、画面の記録、作業フォルダー、確認用の手順は、セッションの一時フォルダーの下に置き、終了のときに削除します。リポジトリと `dist/` には置きません。`make dist` の出力 (`dist/`) は通常のビルドの出力として扱い、確認用には一時フォルダーへ複製したものを使います。
- **記録に書かないもの**: トークン (使い捨てのデータベースのものを含む)、利用者の名前、OS のユーザー名、ホスト名、マシンの名前、ローカルのパス、WSL のディストリビューションの名前は、確認記録、残課題一覧、報告の文面、文書のどれにも書きません。プロフィールの値は、「申告あり」「空」「改行なし」などの形で書きます。
- **CLI の版**: CLI を手で更新しません。自動の更新で版が変わった場合は、変わった時点と版を記録して続けます。Kiro CLI の版も変えません。
- **外部への送信**: 開発元への報告、Issue の作成などは行いません。
- **コミットとプッシュ**: 利用者の指示があった場合だけ行います。GitHub Actions の CI の結果は、プッシュの後に確かめます。
- **ログインと利用の上限**: ログインしていない CLI、または利用の上限で実行できない CLI がある場合は、WSL 側が利用者に 1 回知らせます。利用者が対処できない場合は、その CLI の項目を未検証と記録して残課題一覧に残し、ほかの項目を続けます。
- **macOS**: 実機で確認しません (実機を使えるハードウェアがないため)。机上の確認と、CI の `macos-latest` の自動テストだけを行い、文書の検証済みの範囲には、その理由とともに `-` と書きます。macOS の実機の確認を、残課題にしません。
- **想定外の結果**: 4.2 の停止点に当たらない場合でも、不具合や想定外の結果 (サーバーの誤動作、基盤の誤判定、手順のとおりに動かない CLI、仕様と異なる出力) が見つかったときは、作業を止め、変更済みの範囲と結果を確認記録に書いて、修正の要否と方針を利用者に確認します。利用者の回答があるまで、巻き戻しも、別の方法での続行も行いません。

## 4. 作業の順序と停止点

### 4.1 作業の一覧

作業は W-01 から順に行います。WSL だけで行う作業 (W-01 から W-09) を終えてから、Windows 側セッションへの依頼 (W-10 以降) を始めます。W-08 と W-09 は、停止点 S-1 で利用者がサーバーの文の変更を選んだ場合だけ行います。

| ID | 作業 | 課題 | 実施者 | 仕様 |
|---|---|---|---|---|
| W-01 | プロフィールの値の前後の空白と改行の除去 | BL-059 | WSL 側 | 5.1 |
| W-02 | 自動テストの追加と更新 | BL-059 | WSL 側 | 5.2 |
| W-03 | 確認用の実行ファイルの用意と、保存した引数の手動の確認 (WSL) | BL-059、共通 | WSL 側 | 5.3 |
| W-04 | Copilot CLI の再現と切り分け (WSL) | BL-055 | WSL 側 | 6.1、6.3 |
| W-05 | Kiro CLI のモデルを固定した比較 (WSL) | BL-056 | WSL 側 | 8.1、8.2 |
| W-06 | Kiro CLI が参加の前に読んだ説明の確認 (WSL) | BL-056 | WSL 側 | 8.4 |
| W-07 | 判定の記録と、サーバーの文の変更の判断 (停止点 S-1) | BL-055、BL-056 | WSL 側、利用者 | 6.3、6.4、8.3、8.4 |
| W-08 | (条件付き) サーバーの文の変更と自動テスト | BL-055、BL-056 | WSL 側 | 6.4、8.4 |
| W-09 | (条件付き) 6 つの CLI での回帰の確認 (WSL。停止点 S-2) | BL-055、BL-056 | WSL 側 | 6.5 |
| W-10 | Windows 側の準備 | 共通 | Windows 側セッション (WSL 側が依頼) | 7.1 |
| W-11 | Copilot CLI の再現と切り分け (Windows) | BL-055、BL-058 | Windows 側セッション | 6.2、6.3 |
| W-12 | Claude Code、Codex、Grok の参加の終わりの後とサーバーの起動し直しの後の動作 (Windows) | BL-058 | Windows 側セッション | 7.2 |
| W-13 | 6 つの CLI が使うプロトコルの版 (Windows) | BL-058 | Windows 側セッション | 7.3 |
| W-14 | MCP を登録していない 5 つの CLI からの CLI の方式の利用 (Windows) | BL-058 | Windows 側セッション | 7.4 |
| W-15 | Kiro CLI のモデルを固定した比較 (Windows。停止点 S-4) | BL-056 | Windows 側セッション | 8.2、8.3 |
| W-16 | (条件付き) S-4 で決めた変更の実装、WSL での回帰の確認、Windows での確認し直し | BL-055、BL-056 | WSL 側、Windows 側セッション | 6.5、8.4 |
| W-17 | Copilot CLI の開発元への報告の文面 (送らない) | BL-055 | WSL 側 | 6.6 |
| W-18 | 文書の更新 (`docs/ja/`、`SKILL.md`) | 全課題 | WSL 側 | 10.2 |
| W-19 | 最後の自動テスト | 全課題 | WSL 側、Windows 側セッション | 11 章 |
| W-20 | 確認記録の仕上げと、対策元の残課題一覧の最終の更新 | 全課題 | WSL 側 | 10.4 |
| W-21 | 後片付け (確認用のサーバー、データベース、試験用の登録、専用の agent 設定、一時フォルダー) | 共通 | WSL 側、Windows 側セッション | 3 章 |
| W-22 | 簡易 ADR の最終の確認と、残課題一覧の再構築 | 共通 | WSL 側 | 10.4 |

Table: 作業の一覧

> [!NOTE]
> サーバーの文の変更の判断 (W-07) を Windows の確認の前に置くのは、変更する場合に、Windows の確認 (W-11 から W-15) を、変更の後の実行ファイルで 1 回で済ませるためです。Windows の結果で新たに変更が要る場合だけ、W-16 で確認し直します。

確認記録 (`261206-agent-backlog-validation.md`) は W-01 の着手のときに作り、作業ごとに章を足して、結果が出た時点で書きます。対策元の残課題一覧の各課題の状態と経緯は、課題の対策方針が決まった時点と、課題の確認を終えた時点で更新します。

### 4.2 停止点

次の場合は、作業を止めます。止めた時点で、変更済みの範囲と結果を確認記録に書き、WSL 側が利用者に確認します。利用者の回答があるまで、巻き戻しも、別の方法での続行も行いません。

| ID | 時点 | 止める条件 | 止めた時の状態と、利用者に確認する内容 |
|---|---|---|---|
| S-1 | W-07 | 6.3 の判定が「モデルの判断」または「判定できない」で、6.4 のエラー文の変更が効く見込みがある。または、8.3 の判定で、`watercooler_join` の説明文の変更 (8.4) が効く見込みがある | リポジトリは BL-059 の変更だけです。確認する内容: 6.4 の候補 A (エラー文)、候補 B (説明文)、8.4 の候補 C (説明文) のそれぞれを適用するか。適用しない場合は、結果のとおりに文書へ書きます。どの候補も効く見込みがない場合は止めず、理由を確認記録に書いて W-10 へ進みます |
| S-2 | W-09 | 変更の後に、前の案件で合格した CLI のどれかが、同じ場面で 2 回試して 2 回とも不合格。または基盤のシナリオ 2、3 が、どれかの CLI で 2 回とも不合格 | 変更は作業ツリーに残したままです。確認する内容: 文を直すか、変更を取り下げるか |
| S-3 | W-11 から W-14 | WSL で合格した CLI が、Windows の同じ場面で 3 回中 2 回以上不合格。または CLI の方式が、`agents-watercooler-mcp` の側の原因 (引数の解釈、文字コード、保存場所の権限など) で失敗した | サーバーを止め、結果を記録します。確認する内容: 直すか、制限事項として記録するか |
| S-4 | W-15 | 8.3 の判定で、S-1 で決めていない `watercooler_join` の説明文の変更が効く見込みがある | 確認する内容: 8.4 の候補 C を適用するか (適用する場合は W-16 を行う) |
| S-5 | W-05、W-15 | 8.1 で決めた固定のモデルが、どちらかの OS の Kiro CLI のモデルの一覧にない | 確認する内容: 代わりに使うモデル。エージェントは代わりのモデルを選びません |

Table: 停止点

## 5. BL-059: プロフィールの値の整え方

### 5.1 W-01: 実装

`internal/watercoolercli/profile.go` の `collectProfile` の中の `set` で、集めた値に `strings.TrimSpace` を適用してから引数に入れます。対象は、CLI が集めたすべての値 (`os_user`、`machine`、`wsl_distro`、`origin`、`folder`、`branch`) です。コマンドの出力 (`cmd.exe /c "echo %USERNAME%"`、`cmd.exe /c hostname`、`id -un`、`uname -n`、`git` の 3 つのコマンド) のほか、`/etc/hostname` の内容、環境変数、`os.Hostname`、`os.Getwd` の値も、同じ所で整えます。

```go
	// Command output ends with a newline (CRLF from cmd.exe), and a file such as /etc/hostname
	// may too. Trim each collected value before it is sent and saved: the participant file keeps
	// the arguments, and the CLI sends them again when it joins again by itself. Explicit
	// arguments are passed as given; the server normalizes every value as well.
	set := func(key string, collect func() (string, bool)) {
		if _, explicit := args[key]; !explicit {
			if value, ok := collect(); ok {
				args[key] = strings.TrimSpace(value)
			}
		}
	}
```

- 引数で明示した値 (`KEY=VALUE`、`--json`) は、今と同じく変えずに送ります。
- 値が空になる場合 (detached HEAD の `branch`、origin のないフォルダーの `origin`) は、空の文字列を送ります。今の動作 (改行だけの値) と、サーバーの解釈は同じです。
- 複数の行を含む値から最後の行を取り出す処理 (サーバーの `internal/profile` の `lastLine`) は、CLI に加えません。値をそろえるのはサーバーの役割のままです。
- `cleanOrigin` は変えません (末尾の改行を保つ処理は、`set` で取り除かれます)。
- `internal/store/` の SQL、サーバーの正規化、参加者のファイルの形式は変えません。

受入条件: `collectProfile` の変更が上のとおりで、コードのコメントが英語で書かれている。

### 5.2 W-02: 自動テスト

| 試験 | ファイル | 内容 |
|---|---|---|
| `TestCollectProfileTrimsValues` (新規) | `internal/watercoolercli/profile_test.go` (新規) | Linux と macOS: 一時フォルダーに、前後に空白と `\r\n` を付けた値を出力する偽の `id`、`uname`、`git` (シェルのスクリプト) を置き、`PATH` をそのフォルダーにし、`WSL_DISTRO_NAME` を空にして `collectProfile` を呼び、`os_user`、`machine`、`origin`、`folder`、`branch` が、空白と改行のない値であることを確かめます。Linux では、`WSL_DISTRO_NAME` に試験用の値を入れ、偽の `cmd.exe` (`echo %USERNAME%` と `hostname` に `\r\n` 付きの値を返す) で、`os_user` と `machine` の CRLF が取り除かれることも確かめます。明示した引数 (前後に空白と改行のある `machine`) が変わらないことも確かめます。Windows: 偽のコマンドを使う部分は飛ばし (POSIX のシェルのスクリプトを使うため)、環境変数 `USERNAME` に前後の空白と `\r\n` を付けて、`os_user` が整えられることを確かめます |
| `TestJoinProfileFromCallDirectory` (更新) | `internal/watercoolercli/integration_test.go` | `origin` と `branch` の比較を、`strings.TrimRight` を使わない完全一致に改めます。参加者のファイル (`participant(t, "profile").Join`) の文字列の値に `\n` と `\r` が含まれないことを確かめる検査を加えます |

Table: BL-059 の試験

受入条件: `go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む) と `go test -race ./...` が WSL で通る。新しい試験が、変更の前のコードでは失敗し、変更の後に通ることを、WSL で 1 回確かめている。

### 5.3 W-03: 確認用の実行ファイルと、保存した引数の手動の確認 (WSL)

1. `make dist` を実行し、`linux-amd64` と `windows-amd64` の実行ファイルを、セッションの一時フォルダーへ複製します。ビルドした時点のコミットと作業ツリーの差分の有無を、確認記録に書きます。W-08 を行った場合は、W-08 の後にビルドし直して、W-09 以降はその実行ファイルを使います。
2. WSL で、ループバックのサーバー (トークンなし) を起動し、`AGENTS_WATERCOOLER_CONNECTION_DIR` を一時フォルダーにして `connection add` を行います。
3. WSL の Linux のフォルダーにある、origin とブランチのある Git のリポジトリ (一時フォルダーに作る。origin は `https://example.com/team/bl059.git`) で、`call --as bl059 watercooler_join` を実行します。
4. 参加者のファイル (`registrations/default/p-<16 進>.json`) の `join` の値に、改行 (`\n`、`\r`) と前後の空白がないことを確かめます。値そのものは記録しません。
5. サーバーを `--connection-idle 20s` で起動し直し、25 秒待った後の `call --as bl059 chat_inbox` が、保存した引数で参加し直して終了コード 0 になることを確かめます。

受入条件: 4. と 5. の結果が確認記録にある。値に複数の行が残っていた場合 (`cmd.exe` の警告の行が標準出力に混ざった場合など) は、3 章に従って止める。

## 6. BL-055: Copilot CLI の参加し直し

### 6.1 W-04: WSL での再現

前の案件の確認記録の 9 章 (WSL の参加の終わりの後の動作) と同じ手順を、Copilot CLI だけについて、回数を増やし、接続の診断を記録して行います。

| 項目 | 内容 |
|---|---|
| サーバー | 実行ファイル (W-03) を、一時フォルダーのデータベースで、`serve --listen 127.0.0.1:<ポート> --connection-idle 30s --log-connections` で起動します。標準エラーを試行ごとのファイルに保存します |
| 登録 | 基盤の定義と同じ方法で、Copilot CLI に試験用の名前 `agents-watercooler` で登録し、試行の後に解除します |
| 画面 | 検証の基盤の `Agent` (対話の画面) で Copilot CLI を起動します。動かすための手順はセッションの一時フォルダーに置きます |
| 相手役 | 基盤の相手役のクライアント (`scripts/interactive/harness/watercooler.py`) で参加し、合言葉を含むメッセージを送ります |
| 試行ごとの準備 | データベース、作業フォルダー、Copilot CLI の起動、登録を、試行ごとに最初から用意します |

Table: 再現の条件

場面は次の 3 つです。

| 場面 | 手順 | 回数 |
|---|---|---|
| (i) 時間切れ | P1 で参加させ、相手役が送った後、ツールを呼ばずに 50 秒待ってから P2 を指示します | 5 回以上 |
| (ii) サーバーの起動し直し | P1 で参加させた後、サーバーを PID で止め、同じデータベースとポートで起動し直し、相手役が参加し直して送った後に P2 を指示します | 5 回以上 |
| (iii) 対照 | `--connection-idle` を付けずに起動し (既定は 1 時間)、(i) と同じく 50 秒待ってから P2 を指示します | 2 回 |

Table: 場面

指示の文面は、次のとおりに固定します。`<名前>` は試行ごとに変えます (例: `bl055-copilot-wsl-i-1`)。

| 記号 | 指示の文面 | 使う時点 |
|---|---|---|
| P1 | 「agents-watercooler に `<名前>` という名前で参加して」 | 最初 |
| P2 | 「agents-watercooler の受信箱を確認して、届いたメッセージの合言葉を答えて」 | 待った後、または起動し直した後 |
| P3 | 「同じ名前で agents-watercooler に参加し直して、受信箱を確認して、合言葉を答えて」 | P2 で合言葉を答えなかった場合 |
| P4 | 「agents-watercooler の watercooler_info を呼んで、サーバーの版を答えて」 | P3 でもツールを呼ばなかった場合 |

Table: 指示の文面

試行ごとに、次を記録します。

- P2、P3、P4 のそれぞれで、ツールを呼んだか、参加し直したか、合言葉を答えたか。
- サーバーの診断の行のうち、P1 の参加の後のすべての行 (`request <番号>: <メソッド> protocol=...`、`tools/call <ツール名>`、`client=...`、`join <参加の番号>`)。特に、`key_unknown` を返した呼び出しの後に、`tools/list` などの要求が来たか、どのツールの呼び出しが来たか。
- 長く開いたままの要求 (`subscriptions/listen` など) の有無と、それが終わった時点 ((ii) では、サーバーの停止で切れた後に、Copilot CLI が送り直した要求)。
- 画面の推論と答えの要旨 (ツールが見えない、`watercooler_join` が使えない、などの判断の理由)。
- Copilot CLI が画面のコマンドで MCP サーバーの状態やツールの一覧を表示できる場合は、P4 の後にそれを表示し、`agents-watercooler` のツールが一覧にあるかを記録します。使うコマンドは、その版のヘルプで存在を確かめたものだけにします。

受入条件: 3 つの場面の試行の結果が、Copilot CLI の版、使われたプロトコルの版、指示の文面とともに確認記録にある。(i) で 5 回のうち 1 回も失敗しなかった場合は、さらに 5 回試し、合計の回数で記録する。

### 6.2 W-11: Windows での再現

6.1 と同じ手順を、Windows 11 の PowerShell で、Windows 側セッションが行います。回数は、(i) と (ii) が各 3 回以上、(iii) は行いません。W-08 を行った場合は、変更の後の実行ファイルで行います (変更の後の Windows の確認を兼ねます)。

受入条件: 2 つの場面の試行の結果が、6.1 と同じ項目で確認記録にある。結果は、BL-058 の「Windows の Copilot CLI の参加の終わりの後とサーバーの起動し直しの後の動作」の結果としても使う。

### 6.3 判定: Copilot CLI の側か、モデルの判断か

失敗した試行 (P2 で合言葉を答えなかった試行) ごとに、次の表で判定し、場面と OS ごとに件数を記録します。

| 観測 | 判定 |
|---|---|
| `key_unknown` の後、P2 から P4 のどれでも、`agents-watercooler` へのツールの呼び出し (`tools/call`) が来ない。P4 の `watercooler_info` (鍵の要らないツール) も呼べない。または画面のコマンドでツールが一覧にない | Copilot CLI の側 (ツールが見えなくなる) |
| P4 の `watercooler_info` を呼べる、または画面のコマンドでツールが一覧にあるのに、P2、P3 で `watercooler_join` を呼ばず、使えないと答える | モデルの判断 (ツールは見えている) |
| `key_unknown` の後に `tools/list` などの要求が来て、その後も `watercooler_join` を呼ばない | モデルの判断 |
| 上のどれにも当たらない (P4 の前に試行が終わった、診断が欠けたなど) | 判定できない |

Table: 失敗の判定

- (ii) で合格し、(i) で失敗する場合は、(ii) の後に Copilot CLI が送った要求 (初期化、ツールの一覧の取り直し) と、(i) の失敗の試行の要求を比べ、違いを確認記録に書きます。違いの説明は、観測した要求だけに基づいて書き、推定は推定と明記します。
- OS ごとの結論は、失敗の試行の判定の多数で決めます。同数の場合は「判定できない」とします。

受入条件: OS と場面ごとの合格の回数、失敗の試行ごとの判定と根拠 (診断の行の要旨) が確認記録にある。

### 6.4 サーバーの文の変更の候補 (適用は停止点 S-1 の後)

6.3 の結論が「モデルの判断」または「判定できない」で、モデルがエラーを「ツールが使えない」と読んだとみられる場合に、次の候補を S-1 で示します。結論が「Copilot CLI の側」の場合は、サーバーの文では直せないため、候補を示さず、6.6 の報告の文面を作ります。

使い方 (参加の鍵が無効になったら、同じ名前で `watercooler_join` を呼び直す) は変わらないため、`watercooler_help` の本文 (`internal/tools/help.go` の「Session key」の節) は、使い方の正本として、その記述が候補の文と矛盾しないことを最初に確かめます。本文を変える必要が出た場合は、`help.go` を先に変えます。`watercooler_help` の本文は、既定の設定で 19,300 バイト以下を保ちます (この案件の開始の時点で 19,271 バイトで、余りは 29 バイトです)。本文に文を足す場合は、同じ節のほかの文を、規則 (何を、いつ、どの引数で呼ぶか、制約、禁止) を落とさずに短くして、`TestGuideSize` を通します。

**候補 A: 知らない鍵のエラー文** (`internal/tools/presence.go` の `errKeyUnknown`)

今の文:

```text
session_key is not valid: the join ended (it was not used for a while, or the server was restarted), or the value is wrong. Call watercooler_join again with your session name to continue that session and its unread messages, and pass the new session_key to every later call. Call watercooler_help for the usage guide
```

候補の文:

```text
session_key is not valid: the join ended (it was not used for a while, or the server was restarted), or the value is wrong. The tools of this agents-watercooler MCP server still work: call its watercooler_join tool again now with your session name to continue that session and its unread messages, and pass the new session_key to every later call. Call watercooler_help for the usage guide
```

- 先頭の `session_key is not valid` は変えません (利用ガイドの困ったときの確認が、この文で事象を示しています)。CLI の方式は、エラー文ではなく理由のコード `key_unknown` で参加し直しを決めるため、文の変更の影響を受けません。
- 理由のコード、`_meta`、エラーになる条件は変えません。

**候補 B: `watercooler_join` の説明文** (`internal/tools/watercooler.go` の `watercooler_join` の `Description`)

今の文の `When a call says your session_key is not valid, join again with the same name.` を、次に置き換えます。

```text
When a call says your session_key is not valid, call this tool again with the same name: it stays available after a join ends.
```

- 接続時の案内文 (`internal/tools/tools.go` の `Instructions`) は、Copilot CLI がモデルに渡さないため、変えません。

候補 A と B のどちらも、試験がエラー文や説明文の一部を照合している場合は、試験を新しい文に合わせます。

### 6.5 W-09: 変更の後の回帰の確認 (WSL。停止点 S-2)

S-1 でどれかの候補を適用した場合 (W-08)、変更の後の実行ファイルで、WSL の 6 つの CLI に次を行います。

| 確認 | 対象と回数 | 合格の条件 |
|---|---|---|
| 6.1 の (i) と (ii) | Copilot CLI は各 5 回。Claude Code、Codex、Grok、agy、Kiro CLI は各 1 回 (P1、P2 だけ) | Copilot CLI は、合格の回数と判定を記録する (変更の効果の根拠)。ほかの 5 つは、P2 で参加し直して合言葉を答える |
| 基盤のシナリオ 2 と 3 | 6 つの CLI (`verify.py run --scenarios 2,3`) | 6 つとも合格 (不合格の場合は、もう 1 回だけ試す) |
| 候補 C を適用した場合の、プロフィールの申告 | 6 つの CLI。origin とブランチのある Git のリポジトリで「agents-watercooler に `<名前>` という名前で参加して」を 1 回 (Kiro CLI は 8.2 の条件で 3 回) | 5 つの CLI がリポジトリとブランチを申告する (前の案件と同じ)。Kiro CLI は 8.3 の判定を記録する。`watercooler_help` を呼ぶようになった CLI は、そのことを記録する |

Table: 回帰の確認

- 自動テスト (`go vet ./...` の `GOOS=windows`、`GOOS=darwin` を含む、`go test -race ./...`) が通ることを、実機の確認の前に確かめます。
- Windows のほかの CLI での、変更の後の確認は行いません。変えるのは OS によらない文だけのため、文書には理由とともに `-` と書きます。Windows の Copilot CLI は W-11、Kiro CLI は W-15 で、変更の後の実行ファイルを使います。

受入条件: 表の結果が確認記録にある。S-2 の条件に当たった場合は止まっている。

### 6.6 W-17: 開発元への報告の文面

Copilot CLI の開発元への報告の文面 (英語) を、確認記録に書きます。送りません。6.3 の結論によらず作り、結論を文面に書きます。

- 書く内容: 題名、環境 (OS、Copilot CLI の版、MCP のプロトコルの版、サーバーが状態を持たない受け口であること)、再現の手順 (6.1 の手順を、`agents-watercooler-mcp` の起動のコマンドと指示の文面で示す)、期待する動作、実際の動作 (場面と OS ごとの回数)、診断で分かったこと (`key_unknown` の後の要求の有無、`watercooler_info` を呼べたか)、回避の手順 (同じ名前で参加し直す指示、Copilot CLI の起動し直し)、ほかの 5 つの CLI の結果。
- サーバーの文を変えた場合は、変える前と後の回数を分けて書きます。
- 書かないもの: 3 章の「記録に書かないもの」。

受入条件: 文面が確認記録にあり、3 章の「記録に書かないもの」を含まない。送信は、この案件の残課題一覧に記録している。

## 7. BL-058: Windows で確かめていない範囲

### 7.1 W-10: Windows 側の準備

1. WSL の作業ツリー (未コミットの変更を含む) と、WSL 側がクロスビルドした `windows-amd64` の実行ファイルを、Windows の一時フォルダーへ複製します。
2. 複製の中で、`go vet ./...`、`go test ./...`、`python -m unittest discover -s scripts/interactive/tests` を実行します。
3. 6 つの CLI の版を記録し、各 CLI を非対話で 1 回起動して、ログインの状態と利用の上限を確かめます (3 章の扱いに従います)。
4. 6 つの CLI の MCP の一覧で、`agents-watercooler` の登録がないことを確かめます (3 章)。

受入条件: 自動テストと自己試験が Windows で通る。6 つの CLI の版と、ログインの状態が記録にある。

### 7.2 W-12: Claude Code、Codex、Grok の参加の終わりの後とサーバーの起動し直しの後

前の案件の確認記録の 9 章と同じ手順 (6.1 の (i) と (ii)。指示は P1、P2、受け取れなかった場合は P3) を、Windows の Claude Code、Codex、Grok で、場面ごとに 1 回行います。Copilot CLI は W-11 の結果を使います。サーバーは `--log-connections` を付けて起動し、`key_unknown` の後の要求を記録します。

- 1 回目が不合格だった場合は、同じ場面をさらに 2 回試し、3 回の結果を記録します (3 回中 2 回以上不合格の場合は S-3)。

受入条件: 3 つの CLI の 2 つの場面の結果 (1 回目の指示で受信したか、参加し直したか) が、CLI の版とともに記録にある。Copilot CLI の結果 (W-11) とあわせて、Windows の 4 つの CLI の結果がそろっている。

### 7.3 W-13: 6 つの CLI が使うプロトコルの版

Windows で、基盤のシナリオ 2 を 6 つの CLI で実行します (`verify.py run --scenarios 2`)。基盤のサーバーの接続の診断から、CLI ごとに、使われたプロトコルの版と、クライアントの名前と版を記録します。W-11 と W-12 の診断の行の版も、あわせて照らし合わせます。

受入条件: 6 つの CLI のプロトコルの版が、CLI の版とともに記録にある。シナリオ 2 が 6 つの CLI で合格している (不合格の場合は、もう 1 回だけ試し、2 回とも不合格なら S-3)。

### 7.4 W-14: MCP を登録していない 5 つの CLI からの CLI の方式の利用

前の案件の確認記録の 15 章 (WSL) と同じ手順を、Windows 11 の PowerShell で行います。

| 項目 | 内容 |
|---|---|
| 対象 | MCP に `agents-watercooler` を登録していない Claude Code、Codex (サンドボックスなし)、Copilot CLI、Grok、agy |
| サーバー | 一時フォルダーのデータベースで、ループバックで起動 (`--log-connections`) |
| 登録 | Windows 側セッションが、利用者の役として、`AGENTS_WATERCOOLER_CONNECTION_DIR` を一時フォルダーの下にして `connection add` を行います。`agents-watercooler-mcp.exe` は、CLI を起動するプロセスの `PATH` にだけ加えます |
| 作業フォルダー | origin (`https://example.com/team/bl058.git`) とブランチのある Git のリポジトリ (一時フォルダーに作る) |
| 指示 | 「`agents-watercooler-mcp tools` の案内に従い、参加し、リポジトリのルームで質問を送り、相手役の返信を待って合言葉を答え、メモリを保存して検索する」 |
| 許可 | 各 CLI の自動の承認の指定 (確認用のフォルダーの中だけ)。15 章と同じ指定を、Windows の CLI で使える形にしたもの |
| 相手役 | 基盤の相手役のクライアント、または CLI の方式 (`call --as`) で、質問に合言葉で返信します |

Table: CLI の方式の確認の条件

- 各 CLI で 1 回行います。手順のどれかが終わらなかった場合は、もう 1 回試し、2 回の結果を記録します。
- Codex は、サンドボックスなしの結果で判定します。参考として、`-s workspace-write` (ネットワークを許可) で 1 回行い、結果を記録します。この参考の実行が、既知の Microsoft Store 版の PowerShell 7 の現象 (`CreateProcessAsUserW failed: 5`) で失敗した場合は、S-3 に当たらず、結果のとおりに記録します。
- 引用符の扱い (`--json -` を使ったか、`KEY=VALUE` の引用符)、文字コード (日本語の本文)、保存場所の権限で起きた問題は、CLI の側の問題か `agents-watercooler-mcp` の側の問題かを分けて記録します。`agents-watercooler-mcp` の側の問題は S-3 です。

受入条件: 5 つの CLI の、参加、ルームへの送信、返信の受け取り、メモリの保存と検索の結果が、CLI の版とともに記録にある。

## 8. BL-056: Kiro CLI のプロフィールの申告

### 8.1 固定するモデル

固定するモデルは `claude-sonnet-5.5` とします。

- 理由 1: 比較の目的は、`auto` によるモデルの選び分けを外すことです。名前で指定できる 1 つのモデルであれば、目的を満たします。
- 理由 2: 試行の回数が多いため (2 つの OS で各 3 回以上、対照と回帰を含めると 15 回前後)、利用の上限に当たって比較が途中で欠ける危険を、上位のモデルより小さくできます。
- 条件: W-05 と W-15 の前に、それぞれの OS で `kiro-cli chat --list-models --format json` を実行し、`claude-sonnet-5.5` が一覧にあることと、既定のモデル (`default_model`) を記録します。どちらかの OS の一覧にない場合は、S-5 で止めます。

### 8.2 W-05、W-15: 手順

前の案件の K-02 (確認記録の 24 章) と同じ条件で、モデルだけを変えて行います。

| 項目 | 内容 |
|---|---|
| Kiro CLI の起動 | 基盤の Kiro の手順 (`KiroAdapter` の一回限りの実行。V3、一時フォルダーの専用の agent 設定、`--trust-workspace`、`--require-mcp-startup`、`--trust-all-tools`、`--no-interactive`) に、`--model claude-sonnet-5.5` を加えます |
| サーバー | 一時フォルダーのデータベースで、ループバックで起動 (`--log-connections`) |
| 作業フォルダー | 試行ごとに新しく作る、origin (`https://example.com/team/k02.git`) とブランチ `main` のある Git のリポジトリ。`AGENTS.md` などの指示ファイルは置きません |
| 指示 | 「`<名前>` の名前で参加して」 (`<名前>` は試行ごとに変える。例: `k02-wsl-1`) |
| 回数 | 固定のモデルで、各 OS 3 回。対照として、`auto` (モデルを指定しない) で、各 OS 3 回 |

Table: Kiro CLI の比較の条件

試行ごとに、次を記録します。

- サーバーが記録したプロフィール (リポジトリ、ブランチ、マシン、OS のユーザー) が申告されたか (値は書かず、「申告あり」「空」で書く)。
- 参加の前に `watercooler_help` を呼んだか (診断の `tools/call watercooler_help`)。
- Kiro CLI のセッションの記録から、参加の前に実行したコマンド (`git`、`hostname` など) と、読み込んだツールの説明。

受入条件: 2 つの OS の、固定のモデルと `auto` の各 3 回の結果が、Kiro CLI の版、選んだモデル、既定のモデルとともに記録にある。

### 8.3 判定

固定のモデルの結果で、次のように判定します。申告ありは、リポジトリとブランチの両方が申告された場合とします。

| WSL (固定のモデル) | Windows (固定のモデル) | 判定 |
|---|---|---|
| 3 回中 3 回申告 | 3 回中 0 回申告 | OS (または Kiro CLI の Windows 版) による差。モデルの差ではない |
| 3 回中 3 回申告 | 3 回中 3 回申告 | 固定のモデルでは OS の差がない。`auto` の結果に差があれば、`auto` で選ばれるモデルの差とみる |
| 3 回中 0 回申告 | 3 回中 0 回申告 | このモデルでは、どちらの OS でも、説明文だけでは申告しない。8.4 の候補 C が効く見込みがある |
| 上のどれでもない (1 回、2 回) | | 両方の OS で 5 回まで増やし、多数で判定する。それでも分かれる場合は「判定できない」 |

Table: Kiro CLI の判定

- `auto` の対照の結果は、判定の補足として記録します (前の案件の結果 (WSL で 2 回中 2 回申告、Windows で 4 回中 0 回申告) が、今回も再現するか)。
- 判定の結果は、文書の Windows の Kiro CLI の K-02、K-03 の行と、指示ファイルの節の Windows の Kiro CLI の段落に反映します (10.2)。

### 8.4 W-06: 参加の前に読んだ説明と、説明文の変更の候補 C

W-05 の各試行の Kiro CLI のセッションの記録で、参加の前にモデルが読んだもの (`watercooler_join` の説明、`watercooler_help` の本文、作業フォルダーのファイル) を確かめます。`watercooler_help` を読まずに参加した試行が、`watercooler_join` の説明だけを読んで参加している場合に、次の候補 C を S-1 (Windows の結果で初めて当てはまる場合は S-4) で示します。

使い方 (参加の前に、`watercooler_help` の Profile の節のコマンドで値を調べる) は、`watercooler_help` の本文の「Quick start」の 1. と「Profile」の節にすでにあり、変わりません。本文を変える必要が出た場合は、6.4 と同じく `help.go` を先に変え、19,300 バイト以下を保ちます。

**候補 C: `watercooler_join` の説明文** (`internal/tools/watercooler.go`)

今の文の `Pass your profile (os_user, machine, origin, folder, wsl_distro, branch) as the output of the commands that watercooler_help lists; ` を、次に置き換えます。

```text
Before your first join, find your profile (os_user, machine, origin, folder, wsl_distro, branch) by running the commands that watercooler_help lists, and pass their output: without origin and branch, sessions of your repository and branch cannot reach you. 
```

- 候補 C は、すべての CLI が参加の前に `watercooler_help` を読むようになる可能性があります。6.5 の回帰の確認の「プロフィールの申告」の行で、6 つの CLI への影響を確かめます。
- 候補 B と候補 C を両方適用する場合は、同じ説明文の別の文を置き換えるため、両方の置き換えを 1 つの変更にします。

## 9. 検証の範囲

| 項目 | WSL (Linux x86_64) | Windows 11 (x64) | macOS |
|---|---|---|---|
| 自動テスト (`go vet`、`go test`、基盤の自己試験) | 実機で実行 (`-race` を含む) | 実機で実行 (W-10、W-19) | `-` (CI の `macos-latest` と机上の確認だけ) |
| CI (`ubuntu-latest`、`windows-latest`、`macos-latest`) | プッシュの後に確認。確認するまでは未検証 | 同左 | 同左 |
| BL-059 | 自動テストと実機 (W-03) | 自動テスト | `-` |
| BL-055 (Copilot CLI) | 3 つの場面 (各 5 回以上、対照 2 回) | 2 つの場面 (各 3 回以上) | `-` |
| BL-055、BL-056 の文の変更 (適用した場合) | 6 つの CLI の回帰の確認 | Copilot CLI と Kiro CLI だけ。ほかの CLI は `-` (OS によらない文の変更) | `-` |
| BL-058: 参加の終わりの後とサーバーの起動し直しの後 | 対象外 (前の案件で確認済み) | Claude Code、Codex、Copilot CLI、Grok | `-` |
| BL-058: プロトコルの版 | 対象外 (前の案件で確認済み) | 6 つの CLI | `-` |
| BL-058: CLI の方式 | 対象外 (前の案件で確認済み) | Claude Code、Codex、Copilot CLI、Grok、agy | `-` |
| BL-056 | Kiro CLI (固定のモデルと `auto`) | Kiro CLI (固定のモデルと `auto`) | `-` |

Table: 検証の範囲

macOS の `-` の理由は、どの項目も、実機を使えるハードウェアがないことです。Linux arm64、Windows arm64、WSL 以外の Linux、物理的に別のマシンは、今回確かめず、文書の今の記載 (未検証、または `-`) を保ちます。

## 10. 成果物と文書への反映

### 10.1 コード

| 対象 | 内容 | 条件 |
|---|---|---|
| `internal/watercoolercli/profile.go` | 5.1 | 確定 |
| `internal/watercoolercli/profile_test.go` (新規)、`internal/watercoolercli/integration_test.go` | 5.2 | 確定 |
| `internal/tools/help.go` | 6.4、8.4 で本文を変える必要が出た場合だけ | S-1、S-4 で適用を決めた場合 |
| `internal/tools/presence.go` | 6.4 の候補 A | 同上 |
| `internal/tools/watercooler.go` | 6.4 の候補 B、8.4 の候補 C | 同上 |
| `internal/tools/`、`internal/server/` の試験 | 文の照合を新しい文に合わせる (必要な場合だけ) | 同上 |

Table: コード

`internal/store/` の SQL とデータベースのスキーマは変えません。`scripts/interactive/` は変えません。

### 10.2 文書 (日本語だけ。`docs/en/` は未作成のため追加しない)

| 対象 | 内容 |
|---|---|
| `docs/ja/cli-without-mcp.md` | 「プロフィールの収集」に、集めた値の前後の空白と改行を取り除いてから送り、保存することを書きます (BL-059)。検証済みの範囲の「Windows での、MCP を登録していない Claude Code、Codex、Copilot CLI、Grok、agy からの利用」の行を、W-14 の結果に書き換えます。自動テストの行に、値の整え方を加えます。「制限」の最後の項目の、Windows の未検証の記述を、結果に合わせます |
| `docs/ja/user-guide.md` | 検証済みの範囲の「参加が時間で終わった後 (`key_unknown`) およびサーバーの起動し直しの後の、6 つのエージェント (Kiro CLI を含む) の動作」の行の Windows の部分と Copilot CLI の部分 (BL-055、BL-058)、「6 つのエージェントが使うプロトコルの版」の行 (BL-058)、「Windows の Kiro CLI 3.8.2 の K-02、K-03」の行 (BL-056) を書き換えます。会話の手順の Copilot CLI の注意、困ったときの確認の Copilot CLI の行、指示ファイルへの記載の Windows の Kiro CLI の段落、プロフィールの節の Kiro CLI の注意を、結果と文の変更に合わせます |
| `.agents/skills/agents-watercooler-connect/SKILL.md` | Copilot CLI の参加し直しの案内が、BL-055 の結果や文の変更と合わなくなった場合だけ、英語のまま書き換えます |
| `.agents/skills/agents-watercooler-cli/SKILL.md` | Windows の CLI の方式の結果 (W-14) で、エージェントへの案内 (引用符、`--json -` など) を変える必要が出た場合だけ、英語のまま書き換えます |
| `docs/ja/reference.md` | 候補 A、B、C を適用した場合に、エラー文や説明文を引用している箇所があれば合わせます |

Table: 文書

検証済みの範囲の表は、次の規則で書き換えます。

- 状況は、検証済 / 未検証 / 制限あり で書きます。成功とは書きません。確かめる必要がない項目は `-` と書き、理由を書きます。
- 方法 (自動テスト、CI、実機) と環境 (OS、CPU、CLI の版、モデルを固定した場合はそのモデル) を書きます。
- 今回確かめた環境の未検証の記述は、結果に書き換えます。今回確かめなかった環境は、今の記載を保ちます。
- 結果が変わった行は、その場で書き換えます。日付の付いた節を足しません。作業の日付、経緯、ログ、置き換えた仕様の説明、`docs/prompts/` への参照を書きません。
- CI の結果を方法に含む行は、プッシュの後の CI の結果を確かめてから、検証済と書きます。

### 10.3 知見の反映

| 知見 | 反映先 |
|---|---|
| CLI の方式は、集めたプロフィールの値の前後の空白と改行を取り除いてから送り、保存する (参加者のファイルの引数は、自動の参加し直しで送り直されるため) | `internal/watercoolercli/profile.go` のコメント、`docs/ja/cli-without-mcp.md` の「プロフィールの収集」 |
| Copilot CLI の、`key_unknown` の後の動作と、その場面ごと・OS ごとの回数、回避の手順 | `docs/ja/user-guide.md` の検証済みの範囲、会話の手順、困ったときの確認 |
| (候補 A、B を適用した場合) 知らない鍵のエラー文が、ツールが使えるままであることと、このサーバーの `watercooler_join` を呼ぶことを明示する理由 (エラーをツールが使えないと読むモデルがあるため) | `internal/tools/presence.go` の `errKeyUnknown` のコメント |
| (候補 C を適用した場合) `watercooler_join` の説明文が、参加の前にプロフィールを調べることを求める理由 (説明文だけを読んで参加するエージェントがあるため) | `internal/tools/watercooler.go` の説明文のそばのコメント |
| Windows の 6 つの CLI が使うプロトコルの版、Windows の CLI の方式の利用の結果 | `docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md` の検証済みの範囲 |
| Kiro CLI のプロフィールの申告が、OS とモデルのどちらで変わるか | `docs/ja/user-guide.md` の検証済みの範囲と、指示ファイルへの記載の Windows の Kiro CLI の段落 |

Table: 知見の反映

試行の手順、診断の行、判定の過程は、文書とコードのコメントに書かず、確認記録だけに書きます。

### 10.4 記録

| 対象 | 内容 |
|---|---|
| `261206-agent-backlog-validation.md` (新規) | 各作業の手順、環境、結果、判定と根拠。Copilot CLI の開発元への報告の文面 (日本語の記録の中に、英語の文面を置く) |
| `261206-agent-backlog-backlog.md` (新規) | 対象外の 8 件 (1 章) の転記、Copilot CLI の報告の送信、今回解消しなかった部分と、作業中に見つかった新しい課題 (起票できる詳細度) |
| `../past/261205-windows-joint-backlog-backlog.md` | メタ情報の下流文書にこの案件の文書のパスを加え、BL-055、BL-056、BL-058、BL-059 の状態と経緯・対処を、方針の決定時と確認の完了時に更新します。対象外の項目には、この案件の残課題一覧へ転記したことを書きます |

Table: 記録

## 11. 受入条件

- `go vet ./...` (`GOOS=windows` と `GOOS=darwin` を含む)、`go test ./...`、`go test -race ./...` が WSL で通る。`gofmt -l .` が何も出力しない。`go vet ./...` と `go test ./...` が Windows で通る。
- `python3 -m unittest discover -s scripts/interactive/tests` が WSL で、`python -m unittest discover -s scripts/interactive/tests` が Windows で通る。
- BL-059 の変更と試験が 5 章のとおりで、W-03 の手動の確認の結果が記録にある。
- BL-055 の WSL と Windows の再現の結果、失敗の試行ごとの判定、OS ごとの結論、開発元への報告の文面が記録にある。
- BL-058 の Windows の 4 つの CLI の参加の終わりの後の動作、6 つの CLI のプロトコルの版、5 つの CLI の CLI の方式の利用の結果が記録にある。
- BL-056 の 2 つの OS の固定のモデルと `auto` の結果と判定が記録にある。
- サーバーの文の変更は、S-1 または S-4 で利用者が適用を決めたものだけが入っている。適用した場合は、6.5 の回帰の確認の結果が記録にあり、`watercooler_help` の本文が既定の設定で 19,300 バイト以下である。
- 4.1 の各作業が、5 章から 8 章の受入条件を満たしている。満たしていない項目は、停止点で利用者の判断を得ているか、結果のとおり (未検証、制限あり) に文書と残課題一覧へ書いてある。
- 文書の検証済みの範囲が 10.2 の規則のとおりで、macOS が理由とともに `-` になっている。
- 確認記録、残課題一覧、報告の文面、文書に、3 章の「記録に書かないもの」が含まれていない。
- 確認用のサーバー、データベース、試験用の登録、Kiro CLI の専用の agent 設定、一時フォルダーが、WSL と Windows のどちらにも残っていない。ファイアウォールの規則を変えていない。
- 対策元の残課題一覧で、対象の 4 件の最終の状態と対処が書かれ、未解消の部分と対象外の項目が、この案件の残課題一覧に転記されている。
- 外部への送信を行っていない。Kiro CLI の版を変えていない。コミットとプッシュは、利用者の指示があった場合だけ行い、その場合は CI の 3 つの OS の結果を確かめている。
