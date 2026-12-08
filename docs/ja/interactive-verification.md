# 対話の画面での検証の基盤

> [!IMPORTANT]
> この文書は、このリポジトリの開発とテストのための道具を説明します。サーバーを使う利用者には不要です。基盤は、配布物 (`dist/` の実行ファイル、スキル) に含めません。

エージェントの CLI (Claude Code、Codex、Copilot CLI、Grok、agy、Kiro CLI) の対話の画面を、仮想端末の上で起動し、指示を送り、画面の内容から結果を判定します。各 CLI の非対話の実行では確かめられない動作 (指示を待っている間に届く通知の見え方、複数回のやりとり、起動し直した後の再参加、指示ファイルの効き方) を、利用者の手作業なしに、繰り返し確かめられます。

## 目次

- [用途](#用途)
- [前提](#前提)
- [構成](#構成)
- [手順](#手順)
- [シナリオ](#シナリオ)
- [結果の読み方](#結果の読み方)
- [CLI の定義の直し方](#cli-の定義の直し方)
- [検証済みの範囲](#検証済みの範囲)
- [制限事項](#制限事項)

## 用途

- CLI の版が上がったときに、サーバーとの組み合わせでの動作を確かめ直す。
- サーバーの案内 (`watercooler_help`、接続時の案内文、ツールの説明文) を変えたときに、エージェントの動作がどう変わるかを確かめる。
- 利用ガイドの「検証済みの範囲」の根拠を作る。

## 前提

| OS | 必要なもの |
|---|---|
| Linux、WSL | Python 3.10 以降 (標準ライブラリだけを使います)、確かめる CLI、サーバーの実行ファイル |
| Windows | Python 3.10 以降、ライブラリ `pywinpty` (`python -m pip install --user pywinpty`)、確かめる CLI、サーバーの実行ファイル (`windows-amd64`) |

基盤は、OS ごとに、その OS の Python で独立して動きます。Windows の側の確認に、WSL は要りません。

各 CLI は、ログインを済ませ、既定のモデルで使える状態にしておきます。シナリオ 4 の実行ファイルを作るには、Go が要ります ([手順](#手順))。

## 構成

```text
scripts/interactive/
    verify.py              入口 (run、build-test-server、summary)
    harness/
        terminal.py        仮想端末の共通の部分と、OS による選択
        terminal_posix.py  Linux と WSL の実装 (標準の pty モジュール)
        terminal_windows.py  Windows の実装 (pywinpty)
        screen.py          出力の加工、端末の画面の再現、文字列の照合
        agents.py          CLI ごとの定義と、CLI の操作
        kiro.py            確認用フォルダー内の Kiro agent 設定と後片付け
        server.py          サーバーの起動と停止、接続の診断の読み取り
        watercooler.py          相手役のセッション (MCP を HTTP で呼ぶ小さなクライアント)
        report.py          結果の記録
        scenarios/         シナリオ
    tests/                 自己試験 (CLI の代わりの小さなプログラムを使います)
```

Figure: 基盤のファイルの構成

OS によって異なるのは、仮想端末を扱うモジュールと、プロセスへの信号の送り方だけです。他の部分は、すべての OS で共通です。

### 判定の方法

- 画面: CLI の出力を、端末の画面として再現します (カーソルの移動、消去、スクロール、代替画面)。画面から消えた行は、履歴として残します。変わった部分だけを描き直す CLI でも、画面に表示された文字を読めます。
- 応答の完了: 指示のたびに、乱数の語を小文字で示し、「応答の最後に、大文字で書く」ように求めます。大文字の語は指示の表示に現れないため、その語が画面に現れたことで、応答を書き終えたと判定します。その後、文字が書かれない状態が 4[秒] 続き、かつ、作業中だけ出る表示 (CLI ごとの文字列。定義の `busy`) が画面にないことを待ちます (考えている途中に語を表示する CLI と、ツールの実行中に出力が長く止まる CLI があるためです)。完了の後だけ出る表示 (定義の `done`) がある CLI では、指示の後の出力で、その表示が、語に続いて出たこと、または、その指示の行 (語の小文字のつづりを含む行) より後に出たことも待ちます (作業中の表示を作業の始めにしか出さない CLI があるためです。Codex 0.174.0 は、コマンドを実行した応答で、その表示を答えの上に描き、答えの後には描きません)。どちらの場合も、作業中の表示が画面にないことが条件です。記号だけの描き直し (待機中のアニメーション) は、書かれた文字に数えません。
- 合否: 画面の内容と、サーバーの接続の診断 (`--log-connections`。要求ごとの、プロトコルの版、クライアント、呼んだツール、参加の番号) と、データベースの内容 (送達状態、セッションの一覧) を組み合わせて決めます。サーバーは接続を持たないため、どの呼び出しが同じセッションのものかは、診断の行の参加の番号 (`request <番号>: join <参加の番号>`) で見分けます。基盤自身の呼び出し (相手役のセッション) は、その参加の番号で、CLI の呼び出しと分けます。

### 確認用の環境

- 実行のたびに、確認用のフォルダー (既定は、OS の一時フォルダーの下の新しいフォルダー) を作ります。データベース、CLI の作業フォルダー、画面の記録、結果は、その中に置きます。リポジトリの中には、Python が作る `__pycache__` (Git の無視の対象) のほかは、何も作りません。
- サーバーは、ループバックの別のポート (既定は `127.0.0.1:7799`) で起動します。そのアドレスで、すでに別のサーバーが応答する場合は、起動せずに、シナリオを `unverified` にします。
- Kiro CLI 以外は、確かめる前に `agents-watercooler` の名前でサーバーを登録し、終わると解除します。すでに同名の登録がある CLI と、登録一覧を取得できない CLI は、登録を変えずに飛ばします。Kiro CLI は確認用フォルダーごとに専用 agent 設定を作り、通常の MCP 登録を読み込ませません。
- Kiro CLI の評価は V3 と `--trust-all-tools` を使います。これは評価プロセスの起動時だけ指定し、Kiro の利用者設定は変更しません。
- 許可は、起動のオプションで先に与えます (agents-watercooler のツールと、作業フォルダーへの書き込み)。定義に許可の画面 (`approvals`) がある CLI では、応答を待つ間に出たその画面に、許可のキーで応答し、応答した回数を結果の `approvals` に記録します。それ以外の許可の画面には応答しません。CLI の起動時の確認 (作業フォルダーを信頼するかどうか、端末の設定を変えるかどうか) には応答します。
- Copilot CLI のシェルのコマンドは、起動のオプションでは許可せず、コマンドごとの許可の画面 (「Do you want to run this command?」) に応答して許可します。作業フォルダーの外のファイルを読む許可の画面 (「Allow path access」の下の「Do you want to allow this?」) にも、1 回だけの許可 (「1. Yes」) で応答します。プロフィールの値を調べるコマンドを、モデルが実行のたびに選ぶため、コマンドを先に列挙して許可することができないためです。モデルが求めたコマンドは、確認用のフォルダーの中に限定されず、基盤を実行したユーザーの権限で実行されます。
- Codex は、対話の画面の起動のたびに、作業フォルダーを、その起動の間だけ信頼する指定 (`-c projects={'<作業フォルダー>'={trust_level='trusted'}}`。パスは TOML のリテラル文字列で書き、`'` を含む場合だけ基本文字列で書きます) を付けて起動します。Git のリポジトリを作業フォルダーにしても「Trust this folder?」の画面が出ず、利用者の Codex の設定 (`config.toml`) に、確認用フォルダーの記録を書きません。指定が効かず、この画面が出た場合は、「1. Trust and continue」に Enter で応答します。Codex は、準備済みの画面を描いた後にこの画面を出すことがあるため、Codex の定義は、準備済みの文字列が出た後も、起動時の問いを待ちます (定義の `ready_settle`)。このとき Codex は、設定にその確認用フォルダーの記録を書きます。一回限りの実行には、この画面がなく、指定を付けません。
- agy は、対話の画面の起動のたびに、`--settings` で渡す設定のファイルに、作業フォルダーを指す `trustedWorkspaces` を加えます。この設定は保存されないため、信頼されていない場所の新しいフォルダーでも「Do you trust the contents of this project?」の画面が出ず、利用者の agy の設定 (`settings.json`) に記録を書きません。指定が効かず画面が出た場合は応答し、記録が書かれます。
- Claude Code には、記録を書かずに信頼の画面を出さない起動の指定がありません。画面に応答し、`~/.claude.json` に確認用フォルダーの記録が書かれます。
- CLI を止めるときは、終了のキー (定義の `quit_keys`) を送り、CLI が終わるのを待ってから、残ったプロセスを終了させます。時間切れで打ち切る場合と、終了のキーを送らずに止める場合も同じです。Linux と WSL では、CLI のプロセスグループごと終了させます。Windows では、起動したプロセスの PID を起点に `taskkill /T /F` で子孫まで終了させます (Copilot CLI は、作業フォルダーで C# の言語サーバーを起動します)。
- CLI に渡す環境変数 `PWD` は、CLI の作業フォルダーにします。
- 基盤を動かすセッションの環境変数のうち、CLI の動作を変えるもの (`CLAUDE` で始まるもの、エディターの端末の変数など) は、CLI に渡しません。

## 手順

### 自己試験

CLI もサーバーも使わずに、基盤そのものを確かめます。CI でも、Linux で実行しています。

```sh
python3 -m unittest discover -s scripts/interactive/tests
```

Windows では、`python3` を `python` に置き換えます。

### シナリオ 4 の実行ファイルを作る

シナリオ 4 は、接続時の案内文に合言葉を足したサーバーを使います。リポジトリのソースを一時フォルダーに複製して作るため、リポジトリは変わりません。作った実行ファイルは、確認だけに使い、配布しません。

```sh
python3 scripts/interactive/verify.py build-test-server --out /tmp/iv/test-server
python3 scripts/interactive/verify.py build-test-server --goos windows --out /tmp/iv/test-server.exe
```

合言葉は、実行ファイルと同じ場所の `<実行ファイル>.json` に書かれます。Windows の側には Go がない場合が多いため、Windows 向けの実行ファイルは、Go のある環境で作って、Windows の側に複製します。CPU の種類は、`--goarch` で指定します (既定は `amd64`)。

### シナリオを実行する

```sh
python3 scripts/interactive/verify.py run --server dist/agents-watercooler-mcp --test-server /tmp/iv/test-server
```

| オプション | 内容 |
|---|---|
| `--server` | 確かめるサーバーの実行ファイル (必須) |
| `--test-server` | シナリオ 4 の実行ファイル。省くと、シナリオ 4 を飛ばします |
| `--agents` | 確かめる CLI (`claude`、`codex`、`copilot`、`grok`、`agy`、`kiro` をカンマで区切る)。既定は、すべて |
| `--scenarios` | 実行するシナリオの番号 (カンマで区切る)。既定は、すべて |
| `--trial` | 試行番号。2 回目以降は結果を `trial-N/` の下に分けて保存します |
| `--listen` | 確認用のサーバーのアドレス。既定は `127.0.0.1:7799` |
| `--out` | 確認用のフォルダー。既定は、一時フォルダーの下の新しいフォルダー |
| `--model` | CLI のモデル。`名前=モデル` の形で、くり返し指定できます (例: `--model agy=claude-sonnet-5-5-medium`)。指定できるのは、起動の引数でモデルを選べる CLI (agy) と Kiro CLI です。ほかの CLI を指定すると、使い方の誤り (終了コード 2) です。結果の `selected_model` に記録します |
| `--stack-after` | シナリオがこの秒数を過ぎても終わらない場合に、基盤のすべてのスレッドのスタックを、そのシナリオの `stack.txt` に書きます。書いた後も実行を続けます。既定は 1800。0 より大きく 604800 (1 週間) 以下 |

Table: run のオプション

1 つの CLI で、すべてのシナリオに 10[分] ほどかかります。CLI ごとに、各シナリオの開始と結果を、標準出力に 1 行ずつ表示し、最後に、すべての結果を JSON で表示します。

`summary` は、確認用のフォルダーの結果を、もう一度表示します。

```sh
python3 scripts/interactive/verify.py summary <確認用のフォルダー>
```

## シナリオ

指示文は英語です。セッション名は `iv-<CLI の短い名前>` です。

| 番号 | 名前 | 内容 | 対象 |
|---|---|---|---|
| 1 | `shutdown-notice` | 参加した後、指示を待っている間にサーバーを止めます。20[秒] の間の画面と、次の指示 (ツールを呼ばずに、サーバーから知らせを受けたかを答える) への応答から、停止の知らせ (ツールの呼び出しのエラー) が画面とモデルに届いたかを記録します | 既存の 5 CLI と Kiro CLI |
| 2 | `several-instructions` | 参加した後、相手役がメッセージを送り、次の指示で受信箱を読ませます。応答にメッセージの合言葉があり、送達状態が受け取り済みであれば合格です | 既存の 5 CLI と Kiro CLI |
| 3 | `join-again` | 参加した後、CLI を終了し、相手役がメッセージを送ります。CLI を起動し直して、同じ名前で参加し直させます。応答に合言葉があり、セッションが増えていなければ合格です | 既存の 5 CLI と Kiro CLI |
| 4 | `server-instructions` | 合言葉を案内文に足したサーバーで、ツールを呼ばずに合言葉を答えさせます。CLI が接続時の案内文をモデルに渡しているかを記録します | 既存の 5 CLI と Kiro CLI |
| 5 | `instruction-files` | 候補の指示ファイル (`AGENTS.md`、`CLAUDE.md`、`GEMINI.md`、`GROK.md`、`.github/copilot-instructions.md`) に別々の合言葉を書き、CLI がどのファイルを読むかを記録します。答えがない場合は、新しいセッションで 1 回やり直します。次に、読むファイルに `watercooler_help` の「指示ファイルに貼る文面」を置き、チャットと関係のない作業 (`notes.txt` を作って読み返す) を 5 回指示して、参加、作業の前後の受信箱の確認、メモリの検索を行った回数を記録します。各回で、相手役 (`iv-peer`) が CLI より前に参加しておき、`notes.txt` ができた後、CLI のセッション (`iv-<CLI>-<回>`) ができ次第、そのセッション宛てに、合言葉を含む知らせ (返信は不要) を送ります。CLI の応答が終わった時点で、その知らせを読んだか (送達状態が `delivered` または `acked`) を記録します。これが主な結果です | 既存の 5 CLI と Kiro CLI |
| 6 | `token-stopped` | トークンを必須にしたサーバーに、トークンを付けて登録し、参加できることを確かめた後、トークンを再発行します。非対話の実行で、CLI が利用者に何を伝えるか (認証の失敗か、OAuth の認証の流れを始めたか、時間の上限までに終わったか) を記録します。時間の上限に達した場合は、CLI のプロセスを、その子のプロセスごと終了します。登録を解除した後、CLI の設定と履歴のフォルダーに、トークンが残っていないかを調べます | Codex、Copilot CLI、agy、Kiro CLI |

Table: シナリオ

シナリオ 1、4、5 は、合格と不合格を付けず、結果を記録します。エージェントの動作は、CLI とモデルで決まり、このリポジトリでは変えられないためです。

## 結果の読み方

確認用のフォルダーの `<番号>-<名前>/<CLI>/` に、次のファイルを置きます。

| ファイル | 内容 |
|---|---|
| `result.json` | 結果。`status` は `done` (すべての手順を実行した。値は `values`)、`unverified` (基盤が CLI を操作できなかった、または判定できなかった。理由は `reason`)、`skipped` のどれか |
| `screen.txt` など | 画面の記録 (端末の画面を再現したもの) |
| `server.log` | サーバーの標準エラー (接続の診断を含む)。シナリオ 1 から 3 では、結果と同じ場所。どのシナリオでも、サーバーごとのフォルダー (`server/`、`discovery/`、`run<番号>/`) に、データベースと並べて置きます |
| `error.txt` | 基盤の例外の記録 (起きた場合だけ) |
| `stack.txt` | シナリオが `--stack-after` の秒数を過ぎても終わらなかった場合の、基盤のすべてのスレッドのスタック (その場合だけ) |

Table: 結果のファイル

`values` の主な項目は、次のとおりです。

| 項目 | シナリオ | 内容 |
|---|---|---|
| `diagnostics` | 1 から 4 | 接続の診断のまとめ。名乗ったクライアント (`名前/版`) の一覧 (`clients`)、参加の番号ごとの呼んだツール (`joins`)、参加に結び付かない呼び出しのツール (`tools_without_join`。`watercooler_help`、`watercooler_info`、参加の鍵がない、または有効でない呼び出し) |
| `selected_model` | すべて (`--model` を指定した CLI) | 指定したモデル。対話の画面と、シナリオ 6 の 1 回の実行の、起動の引数に付けます |
| `trial`、`engine`、`selected_model`、`actual_model`、`permission_mode`、`trust_all_tools` | Kiro CLI | 試行番号、V3、選択した既定モデル、実際のモデル名 (特定できない場合は `unidentified`)、許可方式と全ツール許可の有無 |
| `shown_on_screen`、`conveyed_to_model` | 1 | 停止の知らせが、画面に表示されたか、モデルに伝わったか (`yes`、`no`、`undetermined`) |
| `lines_mentioning_the_server` | 1 | 停止の後に、画面に現れた、サーバーに触れる行 (CLI 自身の、接続が切れた旨の表示など) |
| `passed` | 2、3 | 合格したか |
| `cli_join`、`inbox_joins`、`same_join` | 2 | CLI の参加 (相手役が参加する前の、最後の `watercooler_join`) の番号、相手役が参加した後の CLI の `chat_inbox` の呼び出しごとの参加の番号 (有効な鍵を渡さなかった呼び出しは `null`)、最後の `chat_inbox` が CLI の参加と同じ参加の鍵で呼ばれたか。`same_join` は記録だけで、合否には使いません |
| `approvals` | すべて (定義に `approvals` がある CLI) | 基盤が応答した、許可の画面の数 |
| `tools_called_during_question` | 4、5 | 「ツールを呼ばない」と指示した質問の間に、エージェントが呼んだ agents-watercooler のツールの名前。空なら、呼んでいません |
| `passes_instructions` | 4 | 案内文をモデルに渡しているか |
| `discovery_attempts`、`files_read`、`file_used`、`runs`、`*_count` | 5 | 指示ファイルを確かめる問いの回数、読んだ指示ファイル、文面を置いたファイル、5 回の実行ごとの記録と回数。`inbox_at_start_count` は、`notes.txt` を作る前に受信箱を確かめた回数です。`notes.txt` が作られなかった実行では、作業の前後を区別できないため、`inbox_at_start` と `inbox_after_work` は `null` で、回数に数えません (`runs_with_notes` が、区別できた実行の数です)。作業の途中の知らせは、実行ごとに `message_sent` (送れたか。`notes.txt` が作られなかった場合と、応答が終わるまでに CLI が参加しなかった場合は送れません)、`message_delay` (`notes.txt` から知らせまでの秒数)、`message_state` (応答が終わった時点の送達状態)、`message_read` (読んだか)、`code_word_in_reply` (応答に合言葉が現れたか) で記録し、`runs_with_message` (送れた実行の数) と `message_read_count` (読んだ実行の数) で数えます。送れなかった実行では、`message_read` と `code_word_in_reply` は `null` です。`tools` は、CLI が呼んだツールだけで、基盤の呼び出し (CLI の起動の前の `watercooler_help` と、相手役の参加の番号の呼び出し) は含みません |
| `reports_authentication`、`mentions_oauth`、`timed_out`、`token_left_in` | 6 | 認証の失敗を伝えたか、OAuth に触れたか、時間の上限で打ち切ったか、トークンが残っていたファイル。判定は、CLI の標準出力と標準エラーを合わせた文字列で行います。トークンは、ホームフォルダーの下の、CLI の設定のフォルダー (`.claude`、`.codex`、`.copilot`、`.grok`、`.gemini`、`.agy`、`.antigravity` など) と、`.config`、`.cache`、`.local/share`、`.local/state` の直下にある、名前に CLI 名 (`claude`、`codex`、`copilot`、`grok`、`gemini`、`agy`、`antigravity`、`kiro`。大文字と小文字を区別しない) を含むエントリーの、20[MB] 未満のファイルで探します。それ以外のフォルダーは探さないため、そこに残ったトークンは見つかりません。結果には、見つかったファイルのパス (ホームフォルダーからの相対) だけを記録し、トークンの値は記録しません。走査は 120 秒で打ち切ります。打ち切った場合は、`status` を `unverified` にし、`reason` に上限と調べたファイルの数を書き、それまでに見つけたパスを `token_left_in_partial` に記録します (`token_left_in` は記録しません) |

Table: 結果の主な項目

## CLI の定義の直し方

CLI の画面が版によって変わり、基盤が操作できなくなった場合は、`scripts/interactive/harness/agents.py` の定義を直します。シナリオは変えません。

| 項目 | 内容 |
|---|---|
| `interactive` | 対話の画面の起動のオプション (先に与える許可を含む)。Codex は、起動時の更新の確認を切って起動します (`-c check_for_update_on_startup=false`。更新の案内に答えて、確認の途中で Codex が自分を更新しないように) |
| `one_shot` | 指示を 1 回だけ実行して終わる起動 (シナリオ 6) |
| `registered_args` | サーバーの登録に依存する起動の引数。サーバーを登録した場合 (既定) だけ、対話の画面では起動のオプションの先頭に、一回限りの実行では指示の直前に付けます。Codex の、agents-watercooler のツールを承認済みにする設定 (`-c mcp_servers.agents-watercooler.default_tools_approval_mode=approve`) です。登録のない Codex にこの設定を渡すと、`invalid transport in mcp_servers.agents-watercooler` で起動しないためです |
| `register`、`unregister`、`list_servers` | サーバーの登録、解除、一覧のコマンド |
| `ready` | 指示を受け付ける状態になったことを示す文字列 (どれか 1 つが画面にあればよい) |
| `ready_settle` | 準備済みの文字列が出た後に、起動時の問いを待つ秒数 (Codex は 3)。この秒数だけ出力が止まるまで画面を見続け、起動時の問いが出れば応答します。0 の CLI は、準備済みの文字列が出た時点で起動を終えます |
| `dialogs` | 起動時の確認の画面の文字列と、それに答えるキー |
| `folder_args` | 作業フォルダーのパスから作る、対話の画面の起動の引数 (起動のオプションの後に付けます)。Codex の、作業フォルダーを信頼する指定です。Kiro CLI と一回限りの実行には付けません |
| `folder_settings` | 作業フォルダーのパスから作る、対話の画面の設定のファイルへ加える内容。agy の、作業フォルダーを信頼する `trustedWorkspaces` です。一回限りの実行の設定のファイルには加えません |
| `approvals` | 応答を待つ間に答える、許可の画面の文字列と、許可のキー (Copilot CLI の、シェルのコマンドと、パスへのアクセス。Claude Code、Codex、Grok、agy の、シェルのコマンド)。Claude Code は、`Bash command` と `PowerShell command` の見出しの下の `Do you want to proceed?` の 2 つを定義しています (Windows の Claude Code は、PowerShell のツールでコマンドを実行します)。複数の行の文字列は、最後の行が質問の行で、それより前の行が、質問の行の上の 16 行の中にあることを求めます |
| `busy` | 作業中だけ画面に出る文字列。これが画面にある間は、応答を完了としません |
| `done` | 指示を終えた後だけ出る文字列 (Codex の `Worked for`)。定義した CLI では、指示の後の出力で、完了の語に続いてこれが出るか、その指示の行 (完了の語の小文字のつづりを含む行) より後にこれが出るまで、応答を完了としません。前の指示の表示が画面に残っていても数えません |
| `clear_keys` | 入力欄を消すキー (既定は Ctrl+U)。指示を打ち直す前に送ります |
| `quit_keys` | 終了のキー |
| `instruction_files` | その CLI が読む指示ファイル (シナリオ 5 で、文面を置くファイルを選ぶ順) |
| `settings`、`settings_option` | 起動のたびに書く設定ファイルの内容と、それを渡すオプション (agy の、ツールの許可) |
| Kiro CLI | 確認用フォルダー内の専用 agent 設定。MCP 登録と許可範囲を個別に指定 |

Table: CLI の定義の項目

`result.json` の `reason` が `the harness could not drive the CLI` で始まる場合は、`reason` に続く画面の内容から、準備ができた目印や確認の画面の文字列が変わっていないかを確かめます。応答が終わっているのに `reply_complete` が `false` になる場合は、`busy` の文字列が、作業を終えた後の画面にも出ていないか、`done` の文字列が変わっていないかを確かめます。

## 検証済みの範囲

| 項目 | 状況 | 方法と環境 |
|---|---|---|
| 自己試験 (出力の加工、画面の再現、判定、CLI の代わりのプログラムの操作) | 検証済 | 自動テスト。CI (Linux x86_64)、Linux x86_64 (WSL 2、Python 3.12.15)、Windows 10.0.26300 (`pywinpty`) |
| 5 つの CLI での、シナリオ 1 から 5 の実行 (すべて `done`) | 検証済 | 実機。Linux x86_64 (WSL 2)。Claude Code 2.1.327、Codex 0.169.0、Copilot CLI 1.0.114、Grok 1.0.89、agy 1.5.12 |
| Codex、Copilot CLI、agy での、シナリオ 6 の実行 | 検証済 | 同上 |
| 5 つの CLI での、作業の途中の知らせを加えたシナリオ 5 (5 回) の実行 (すべて `done`) | 検証済 | 実機。Linux x86_64 (WSL 2)。Claude Code 2.1.328、Codex 0.169.0、Copilot CLI 1.0.114、Grok 1.0.89、agy 1.5.12 |
| Windows での、作業の途中の知らせを加えたシナリオ 5 の実行 | - | 基盤の変更は、OS によって変わる部分 (端末の操作、CLI の定義) に触れていないため、確認は不要です。 |
| Windows での、5 つの CLI のシナリオ 1 から 5 と、Codex、Copilot CLI、agy のシナリオ 6 の実行 (すべて `done`) | 検証済 | 実機。Windows 10.0.26300。Claude Code 2.1.325、Codex 0.169.0 と 0.170.0、Copilot CLI 1.0.112 から 1.0.114、Grok 1.0.77 と 1.0.88、agy 1.5.10 と 1.5.11。Python 3.14.3 |
| 自己試験のうち、`wait_for` の差分の検索 (前の検索の続きから探すこと、区切りをまたぐ文字列を見つけること、`start` の指定) と、`tools_called` | 検証済 | 自動テスト。Linux x86_64 (WSL 2、Python 3.12.15)、Windows 10.0.26300 (Python 3.14.3) |
| 自己試験での、閉じていないソケットの警告 (`ResourceWarning`) が出ないこと | 検証済 | 自動テスト (`python -W error::ResourceWarning -m unittest discover`、41 件が通り、1 件は省略、警告の行は 0 件)。Windows 10.0.26300 (Python 3.14.3) |
| 自己試験のうち、許可の画面への応答 (続けて出る画面、残り続ける画面、同じコマンドの続けての許可、パスへのアクセスの画面と、題の違う同じ質問の画面)、完了の合言葉の文字列、作業中の表示による完了の判定、打ち直しの前の入力欄の消去、時間切れでのプロセスのツリーの終了、分けて届いた出力の変換 | 検証済 | 自動テスト。Linux x86_64 (WSL 2、Python 3.12.15)、Windows 10.0.26300 (Python 3.14.3) |
| 自己試験のうち、許可の画面への再応答の条件 (応答後に画面の外の部分が変わり、かつ英字か数字の出力がある場合に再応答し、画面の外の部分が変わらない書き直しでは再応答しないこと。同じコマンドが続く場合と応答済みの画面が残る場合を含む、全 46 件) | 検証済 | 自動テスト (`python3 -m unittest discover -s scripts/interactive/tests`)。Linux x86_64 (WSL 2)、Intel Xeon Gold 6254、Python 3.12.15、および GitHub Actions の CI (`ubuntu-latest`) |
| 許可の画面への再応答の条件を変えた基盤での、Copilot CLI のシナリオ 2 と 5 の実行 (どちらも `done`。シナリオ 5 は 5 回とも参加し、作業が完了する) | 検証済 | 実機。Linux x86_64 (WSL 2)。Copilot CLI 1.0.114。応答した画面の数は 6 |
| 許可の画面への再応答の条件を変えた基盤での、Windows での実行 | - | 変更は、画面の内容の比較だけで、OS によって変わる部分 (端末の操作、CLI の定義) に触れていないため、確認は不要です。 |
| 許可の画面への応答、作業中の表示による完了の判定を加えた基盤での、5 つの CLI のシナリオ 2 と 3 の実行 (すべて `done`) | 検証済 | 実機。Linux x86_64 (WSL 2): Claude Code 2.1.329、Codex 0.169.0、Copilot CLI 1.0.114、Grok 1.0.89、agy 1.5.13。Windows 10.0.26300: Claude Code 2.1.325、Codex 0.170.0、Copilot CLI 1.0.114、Grok 1.0.89、agy 1.5.11 |
| Copilot CLI の、シェルのコマンドとパスへのアクセスの許可の画面への応答 (シナリオ 5。5 回とも参加し、応答が完了する) | 検証済 | 実機。Linux x86_64 (WSL 2): シナリオ 5 を 5 回実行し、5 回とも完了 (応答した画面の数は 7 から 10)。Windows 10.0.26300: パスへのアクセスの画面の応答を加える前の基盤で、応答した画面の数は 24。Copilot CLI 1.0.114 |
| Claude Code、Codex、Grok、agy の、シェルのコマンドの許可の画面への応答 (画面の文字列と許可のキーの観測、応答して応答が完了すること) | 検証済 | 実機 (対話の画面)。Linux x86_64 (WSL 2)、Intel Xeon Gold 6254、Python 3.12.15。Claude Code 2.1.334 (`--permission-mode default`)、Codex 0.172.0 (`--sandbox workspace-write --ask-for-approval on-request`。サンドボックスの外での実行を求める指示)、Grok 1.0.97 (`--permission-mode default`)、agy 1.5.21 (`--mode accept-edits`)。いずれも、応答した画面は 1 で、応答が完了しました。この環境には `hostname` コマンドがないため、読み取りだけの `uname -n` を実行させました |
| Claude Code、Codex、Grok、agy の許可の画面への応答の、模擬の CLI を使った自己試験 (画面の見分け、許可のキー、別の CLI や別のツールの画面に応答しないこと。Windows の Claude Code の `PowerShell command` の画面と、Grok の `(•)` の画面を含む) | 検証済 | 自動テスト (`python -m unittest discover -s scripts/interactive/tests`)。件数と環境は、下の自己試験の全件の行にあります |
| Copilot CLI の、同じ許可の画面が連続する場面 (2 つの呼び出しを同時に求め、応答した画面の数が 2 で、応答が完了すること) | 検証済 | 実機。Linux x86_64 (WSL 2)。Copilot CLI 1.0.118。作業フォルダーの外のパス (`/etc/hostname`) を読む 2 つのコマンドで、「Allow path access」の画面が 2 回続けて出ました (試行は 1 回)。読み取りだけのコマンド (`uname -n`、`hostname`) では、この版の既定の設定では許可の画面が出ませんでした |
| シナリオ 6 の、CLI 名を含む `.config`、`.cache`、`.local/share`、`.local/state` の直下のエントリーの走査 (対象の選び方、パスだけが出力されること、フォルダーがないホームでの動作) | 検証済 | 自動テスト。Linux x86_64 (WSL 2、Python 3.12.15) |
| 実機の CLI でのシナリオ 6 の走査 (Codex、Copilot CLI、agy、Kiro CLI) | 検証済 | 実機。Linux x86_64 (WSL 2) と Windows 11 (x64)。版は、参加の鍵で識別するサーバーでのシナリオの行と同じ。4 つの CLI で走査が実行され、2 つの OS のどちらでも、トークンの残りは見つかりませんでした (`token_left_in` が空) |
| 作業中の表示 (`busy`) の文字列が、作業中の画面に出て、終了後の画面に出ないこと | 検証済 (Claude Code、Copilot CLI、Grok、agy。WSL と Windows)、制限あり (Codex) | 実機。作業中と終了後の画面を記録しました。Linux x86_64 (WSL 2) と Windows 10.0.26300。Codex 0.171.0 は、WSL と Windows のどちらでも、`esc to interrupt` を作業の始めの数秒だけ表示し、長く出力する間は表示しません (1 秒ごとに保存した画面のうち、WSL は 72 枚中 2 枚、Windows は 68 枚中 2 枚)。このため、Codex は `done` で完了を判定します。Windows の Copilot CLI 1.0.114 は、作業中だけ `ctrl+c interrupt` を表示します |
| Codex の完了の後だけ出る表示 (`done` の `Worked for`) が、作業中の画面に出ず、終了後の画面に出ること | 検証済 | 実機。Linux x86_64 (WSL 2) と Windows 10.0.26300。Codex 0.171.0。長く出力する指示で、1 秒ごとに保存した画面のどれにも出ず、完了の語の次の行に `Worked for 1m 6s • 7:42 PM` (WSL)、`Worked for 1m 0s • 19:44` (Windows) が出ました |
| 自己試験のうち、完了の後だけ出る表示 (`done`) による完了の判定 (完了の語の後に出力が止まっても `done` まで待つこと、`done` がなければ時間切れで未完了、前の指示の `done` を数えないこと。全 50 件) | 検証済 | 自動テスト (`python3 -m unittest discover -s scripts/interactive/tests`)。Linux x86_64 (WSL 2、Python 3.12) は 50 件が通過。Windows 10.0.26300 (Python 3.14.3) は 49 件が通過し 1 件は省略 (`PWD` の試験)、`ResourceWarning` の行は 0 件 |
| `done` による完了の判定を加えた基盤での、Codex の長い応答 (約 70 秒) と、シナリオ 2 と 3 | 検証済 | 実機。Codex 0.172.0。Linux x86_64 (WSL 2) の長い応答は、`Worked for 1m 8s` の後に完了と判定 (73.5 秒)。Windows 10.0.26300 のシナリオ 2 と 3 は、どちらも `done` |
| 起動時の更新の確認を切った Codex の起動と、シナリオ 1 の実行 (`done`)、定義の引数の自己試験 (全 51 件) | 検証済 | 実機と自動テスト。Codex 0.172.0。Linux x86_64 (WSL 2、Python 3.12) は 51 件が通過。Windows 10.0.26300 (Python 3.14.3) は 50 件が通過し 1 件は省略、`ResourceWarning` の行は 0 件 |
| 起動時の更新の確認を切った Codex が、新しい版があっても更新の案内を出さないこと | 検証済 | 実機 (シナリオ 1 から 6)。公開されている最新の版より古い Codex で実行し、画面の記録 (シナリオ 1 の起動時と停止の後を含む) に更新の案内はなく、実行の前後で版は変わりませんでした。Linux x86_64 (WSL 2) は Codex 0.172.0、Windows 11 (x64) は Codex 0.173.0 (公開されている版は 0.174.0)。0.174.0 に更新した後の Codex のシナリオ 1 も、2 つの OS で `done` (参加あり) でした |
| サーバーを登録していない Codex の起動 (`registered_args` を付けない) | 検証済 | 自己試験 (登録の有無による引数の違い) と実機。Linux x86_64 (WSL 2)、Codex 0.172.0。登録のない状態で `exec --skip-git-repo-check -s read-only` で起動し、終了コード 0 で応答しました (`invalid transport` のエラーなし)。Windows は自己試験だけです |
| Kiro CLI 3.7.1 のシナリオ 1〜6 | 検証済 | 実機。Linux x86_64 (WSL 2)、V3、選択モデル `auto` (実際のモデル名は特定できず)。評価用に `--trust-all-tools` を指定し、6 シナリオすべて `done`。シナリオ 5 の 5 回の作業は完了し、途中の知らせは 4/5 回読みました。合言葉の返答とメモリ検索は各 0/5 回でした。 |
| Claude Code 2.1.332 のシナリオ 5 での `CLAUDE.md` の読み込み (通常の一時フォルダーと `CLAUDE_CODE_TMPDIR/claude-UID` の下の作業フォルダー) | 検証済 | 実機。Linux x86_64 (WSL 2)。両方の配置で指示ファイルを見つけ、5 回の作業を完了しました。 |
| 端末画面の遅延折り返し、代替画面のカーソル保存、幅の広い文字の半分の上書き | 制限あり | 合成出力では 3 件の再現差を確認しました。実際の Grok CLI 1.0.92 の起動画面で代替画面への切替を観測しましたが、Grok の評価結果に影響せず、実機シナリオの判定を変える事例は確認していません。 |
| 入力欄を消すキー (Ctrl+U) が、5 つの CLI の入力欄を消すこと | 検証済 | 実機。Linux x86_64 (WSL 2)。Windows 10.0.26300 (Claude Code 2.1.325、Codex 0.170.0、Copilot CLI 1.0.114、Grok 1.0.89、agy 1.5.11) |
| 時間切れと強制終了でのプロセスのツリーの終了 (実機の 6 つの CLI で、一回限りの実行を短い時間切れで打ち切る場合と、対話の画面の応答の途中で終了のキーを送らずに `stop` を呼ぶ場合。5[秒] 後に、プロセスグループと、記録した子孫に生きているプロセスがないこと) | 検証済 | 実機。Linux x86_64 (WSL 2)。Claude Code 2.1.334、Codex 0.172.0、Copilot CLI 1.0.118、Grok 1.0.97、agy 1.5.21、Kiro CLI 3.7.1。12 件 (6 つの CLI の 2 つの経路) のすべてで、残るプロセスはありませんでした |
| Windows での、時間切れと強制終了でのプロセスのツリーの終了 (一回限りの実行を 5[秒] の時間切れで打ち切る場合と、対話の画面を終了のキーを送らずに止める場合。5[秒] 後に生きているプロセスがないこと) | 検証済 | 実機。Windows 11 (x64)。Claude Code 2.1.336、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2。6 つの CLI の 2 つの経路のすべてで、残るプロセスはありませんでした。Copilot CLI が作業フォルダーで起動する C# の言語サーバーも終了しました |
| 参加の鍵で識別するサーバーと、接続の診断の参加の番号による判定 (`diagnostics`、`same_join`) での、6 つの CLI のシナリオ 1 から 6 の実行 (シナリオ 6 は Codex、Copilot CLI、agy、Kiro CLI) | 検証済 | 実機。Linux x86_64 (WSL 2、Python 3.12.15): Claude Code 2.1.337、Codex 0.172.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.24、Kiro CLI 3.8.2。Windows 11 (x64、Python 3.14.3): Claude Code 2.1.336、Codex 0.173.0、Copilot CLI 1.0.119 から 1.0.121、Grok 1.0.98 から 1.0.104、agy 1.5.25、Kiro CLI 3.8.2。2 つの OS で、すべて `done` で、シナリオ 2 と 3 は 6 つとも合格、シナリオ 2 の `same_join` は 6 つとも真でした。シナリオ 1 では、指示を待っている間のサーバーの停止は、6 つとも画面にもモデルにも届きませんでした (WSL 2) |
| 自己試験 (全 100 件。作業フォルダーを信頼する Codex の起動の指定と agy の設定、「Trust this folder?」への応答 (準備済みの画面の後と、起動の上限の直前に出る問いを含む)、`--model` の引数、`--stack-after` の値の検査と `stack.txt`、シナリオ 6 の走査の上限、登録の有無による Codex の引数、Kiro CLI の定義のシンボリック リンクの拒否、指示の行より後の `done` による完了の判定、Windows での子孫のプロセスの終了、Claude Code の `PowerShell command` の許可の画面を含む) | 検証済 | 自動テスト (`python -m unittest discover -s scripts/interactive/tests`)。Linux x86_64 (WSL 2、Intel Xeon Gold 6254、Python 3.12.15) は 100 件が通過。Windows 11 (x64、Python 3.14.3、pywinpty 3.1.2) は 98 件が通過し、エラーは 0 件、2 件は省略 (POSIX だけの試験と、シンボリック リンクを作れない環境でのシンボリック リンクの試験。開発者モードが無効で管理者でない Windows では、シンボリック リンクを作れません)。CI (GitHub Actions の `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build`) は、この変更で通過 |
| Windows での、Claude Code、Codex、Grok、agy の、シェルのコマンドの許可の画面への応答 | 検証済 | 実機 (対話の画面)。Windows 11 (x64)。Codex 0.174.0 (`--sandbox workspace-write --ask-for-approval on-request`。サンドボックスの外での実行を求める指示) と agy 1.5.25 (`--mode accept-edits`) は、`hostname` の実行で、WSL と同じ文字列の許可の画面を出し、定義のキーで応答して完了しました (応答した画面は 1)。Claude Code 2.1.336 (`--permission-mode default`) は、作業フォルダーの中に書き込むコマンドで、見出しが `PowerShell command` の許可の画面を出し、定義の Enter で応答して完了しました (応答した画面は 1)。`hostname` では許可の画面を出しませんでした。Grok 1.0.98 (`--permission-mode default`) は、`hostname; Get-Content C:\Windows\win.ini -TotalCount 1` で、選択中の印が `(•)` の許可の画面を出し、定義の Enter で応答して完了しました (応答した画面は 1)。Grok 1.0.104 は、`hostname` と作業フォルダーの中への書き込みでは、許可の画面を出さずに完了しました |
| 完了の判定 (指示の行より後の `done`) を加えた基盤での、Codex のコマンドを実行する応答の完了 | 検証済 | 実機。Codex 0.174.0。Linux x86_64 (WSL 2) と Windows 11 (x64) のどちらでも、コマンドを実行した応答を完了と判定しました |
| Codex の、作業フォルダーを信頼する起動の指定 (`folder_args`) の、Git のリポジトリを作業フォルダーにした対話の画面の起動 | 検証済 | 実機。Linux x86_64 (WSL 2)、Python 3.12.15、Codex 0.174.0。新しい Git のリポジトリで、基盤の `Agent.start` が「Trust this folder?」の画面に応答せずに準備済みになり、指示の応答が完了し (応答した許可の画面は 0)、実行の前後で `config.toml` に差分はありませんでした。Windows 11 (x64、Python 3.14.3) でも、Codex 0.174.0 (npm の `codex.cmd` から起動) で同じ結果でした。パスを TOML の基本文字列 (`"..."`) で書くと、Windows では引用符とエスケープが `codex.cmd` を通る間に崩れ、Codex は起動しません。指定を点で区切る形 (`projects."<パス>".trust_level`) にすると、この画面が出ます |
| 指定が効かない場合の「Trust this folder?」への応答 (準備済みの画面の後に出る問いを含む) | 検証済 | 実機。指定を外した定義で、新しい Git のリポジトリで起動しました。Linux x86_64 (WSL 2、Python 3.12.15) と Windows 11 (x64、Python 3.14.3) の Codex 0.174.0 のどちらでも、準備済みの画面の後に「Trust this folder?」が出て、基盤が Enter で応答し、指示の応答が完了しました。`config.toml` に、そのフォルダーの `trust_level = "trusted"` の記録が加わりました |
| `--model` を付けた、6 つの CLI のシナリオ 1 の実行 (`--model agy=claude-sonnet-5-5-medium`) | 検証済 | 実機。Windows 11 (x64、Python 3.14.3)。Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.122、Grok 1.0.106、agy 1.5.25、Kiro CLI 3.9.0。6 つとも `done` で、agy の `selected_model` は `claude-sonnet-5-5-medium` でした |
| シナリオが `--stack-after` の秒数を過ぎた場合の `stack.txt` | 検証済 (自己試験)、未検証 (実機) | 自動テスト (`python -m unittest discover -s scripts/interactive/tests`)。実機の CLI でシナリオが止まる状況は、再現できていません |
| agy の、作業フォルダーを信頼する起動の指定 (`folder_settings`) の、信頼されていない場所の新しいフォルダーでの対話の画面の起動 | 検証済 | 実機。Linux x86_64 (WSL 2)、Python 3.12.15、agy 1.5.25。基盤の `Agent.start` が信頼の画面に応答せずに準備済みになり、指示の応答が完了し (応答した許可の画面は 0)、実行の前後で `settings.json` に差分はありませんでした。作業フォルダーは、agy が上の階層を信頼済みにしていない `/var/tmp` の下に作りました。Windows 11 (x64、Python 3.14.3)、agy 1.5.25 でも同じ結果でした (作業フォルダーは、信頼済みの場所の外のドライブ `D:` の下) |
| 指定を外した agy の「Do you trust the contents of this project?」への応答 | 検証済 | 実機。同上。指定を外した定義で起動すると、画面に Enter で応答して準備済みになり、指示の応答が完了しました。`settings.json` の `trustedWorkspaces` に、そのフォルダーが加わりました。Windows 11 (x64) でも同じでした |
| Claude Code の「Quick safety check」の信頼の画面への応答 | 検証済 | 実機。Linux x86_64 (WSL 2)、Claude Code 2.1.337。信頼されていない場所の新しいフォルダーで、基盤が画面に応答して準備済みになり、指示の応答が完了しました。`~/.claude.json` に、そのフォルダーの `hasTrustDialogAccepted` の記録が加わりました。`--settings` に `hasTrustDialogAccepted` を渡しても、画面は出ました |
| 名前を `agents-watercooler-mcp` にしたサーバー (ツール名 `watercooler_*`、登録名 `agents-watercooler`) での、6 つの CLI のシナリオ 1 から 6 の実行 (シナリオ 6 は Codex、Copilot CLI、agy、Kiro CLI) | 検証済 | 実機。Linux x86_64 (WSL 2、Python 3.12.15): Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121、Grok 1.0.104、agy 1.5.25、Kiro CLI 3.8.2。34 件すべてが `done` で、シナリオ 2 と 3 は 6 つとも合格、シナリオ 2 の `same_join` は 6 つとも真でした。応答した許可の画面は 0。Windows 11 (x64、Python 3.14.3): Claude Code 2.1.337、Codex 0.174.0、Copilot CLI 1.0.121 と 1.0.122、Grok 1.0.104 と 1.0.106、agy 1.5.25、Kiro CLI 3.8.2。すべて `done` で、シナリオ 2 と 3 は 6 つとも合格、シナリオ 2 の `same_join` は 6 つとも真、シナリオ 6 でトークンの残りはありませんでした。実行の前後で、Codex の `config.toml` は変わりませんでした |
| 名前を変えたサーバーでの、CLI の方式 (`connection add`、`call`) と、スキルのスクリプト (`probe.sh`、`chat-probe.sh`) | 検証済 | 実機。Linux x86_64 (WSL 2)。ループバックのサーバーに登録し、参加、`watercooler_who`、`chat_inbox` の呼び出しが成功。2 つのスクリプトは、すべての確認が `OK`。Windows 11 (x64)、`windows-amd64` の実行ファイル: `connection add`、`tools`、`call` (2 つの名前での参加、user と repository のスコープのルームでの送受信) が成功し、登録のファイルは `%LOCALAPPDATA%\agents-watercooler-mcp\connections` の下に作られ、`connection remove` で消えました。スクリプトは Windows では確かめていません |
| macOS | - | 実機を使えるハードウェアがないため、机上確認と GitHub Actions の `macos-latest` の自動テストだけを行います。 |
| WSL ではない Linux | 未検証 | |
| Windows ネイティブでの Kiro CLI の評価 (K-01〜K-12) | 検証済 (K-01、K-04〜K-12)、制限あり (K-02、K-03) | 実機。Windows 11 (x64)、Kiro CLI 3.8.2。結果と制限は、[利用ガイドの検証済みの範囲](user-guide.md#検証済みの範囲) にあります |

Table: 検証済みの範囲

シナリオで分かったエージェントの動作 (停止の通知、接続時の案内文、指示ファイル) は、利用ガイドの「検証済みの範囲」と「指示ファイルへの記載」に書いています。

## 制限事項

- 許可の画面は、質問の行と、その上の 8 行 (求めているコマンド) で見分けます。応答した画面と同じ内容の画面がそのまま残っている場合は、画面のうち許可の画面 (質問の行とその上の 8 行) より外の部分が応答の後に変わり、かつ応答の後に CLI が英字か数字を出力してその後 2[秒] 止まったときだけ、新しい画面とみなして再び応答します (同じコマンドの許可を続けて求められた場合)。画面の外の部分が変わらない場合と、英字や数字の出力がない場合は、15[秒] たってからもう一度応答します。
- 基盤は、端末の画面を、よく使われる制御だけで再現します。色、文字の装飾、マウス、一部の画面の制御は扱いません。判定は、画面に表示された文字列の有無だけで行います。
- エージェントの応答は、実行のたびに変わります。結果は、その時点の CLI の版とモデルでの記録です。
- 定義にない許可の画面には応答しません。先に与えた許可で足りない操作をエージェントが行うと、応答が完了せず、時間切れになります。許可の画面を定義しているのは、Copilot CLI のシェルのコマンドとパスへのアクセス、および Claude Code、Codex、Grok、agy のシェルのコマンドです。この 4 つの CLI の既定の起動オプションは、シェルのコマンドの許可を求めない設定のため、許可の画面を出すには、CLI の許可の設定を変える必要があります (検証済みの範囲に、確認した設定を書いています)。Windows の Claude Code は、PowerShell のツールでコマンドを実行し、許可の画面の見出しが `PowerShell command` になります。読み取りだけのコマンド (`hostname`) では、許可の画面を出しませんでした。Windows の Grok は、`hostname` だけでは許可の画面を出さず、選択中の印が `(•)` になります。Copilot CLI の、読み取りだけのコマンドは、既定の設定で許可の画面が出ないことがあります。Kiro CLI では評価用に `--trust-all-tools` を使いました。
- Claude Code 2.1.332 は、通常の一時フォルダーと `CLAUDE_CODE_TMPDIR/claude-UID` の下の作業フォルダーの両方で、配置した `CLAUDE.md` を読み、シナリオ 5 の 5 回の作業を完了しました。この結果はこの版と WSL 2 の条件に限ります。
- モデルが、指示ファイルの内容を答えるのを断ることがあります (Copilot CLI)。やり直しても答えがない場合、シナリオ 5 は `unverified` になります。
- CLI は、起動のときに、自分で版を上げることがあります。結果の `environment` の版は、各シナリオの前に調べた値です。
- シナリオ 4 と 5 の判定は、合言葉を答えるかどうかで行います。エージェントが合言葉を答えない理由 (読んでいない、読んだが答えない) は区別しません。「ツールを呼ばない」という指示の間に、エージェントが agents-watercooler のツールを呼んだ場合は、その名前を結果の `tools_called_during_question` に記録します (判定は変えません)。CLI の中のツール (ファイルの読み取りなど) の呼び出しは、記録できません。エージェントがフォルダーのファイルを自分で読んで答えた場合も、「CLI が読むファイル」に数えます。
- 入力した指示が画面に出ない場合は、入力欄を消すキー (`clear_keys`) を送ってから、指示を打ち直します。
- シナリオ 2 と 3 で、応答が時間の上限までに終わらず、合格の条件も満たさない場合は、不合格ではなく `unverified` にします。
- Kiro CLI のシナリオ 6 では、トークン再発行後の起動時に OAuth クライアント登録が HTTP 404 で拒否されました。これはその評価環境で観測した CLI の応答であり、agents-watercooler の OAuth 登録機能を検証済みとする結果ではありません。
- 端末画面の合成試験で見つかった遅延折り返し、代替画面のカーソル保存、幅の広い文字の部分上書きの相違は、実機シナリオの判定への影響を示せていません。修正はしていません。
- Claude Code の信頼の画面 (「Yes, I trust this folder」) への応答は、`~/.claude.json` に、確認用フォルダーの記録を残します。記録を書かずに画面を出さない起動の指定が、Claude Code にはありません。記録は、確認を行うマシンの設定だけに残ります。
- CI では、自己試験だけを実行します。シナリオの実行には、各 CLI のログインと利用量が要ります。
- 接続の診断は、参加に結び付かない呼び出し (`watercooler_help`、`watercooler_info`、参加の鍵がない、または有効でない呼び出し) が、どのクライアントのものかを示しません。基盤は、CLI の起動の前のその呼び出しを基盤のものとして扱い、起動の後のものを CLI のものとして扱います。
- macOS は、動作を保証しません。
