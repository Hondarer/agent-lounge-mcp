<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-08 20:00:21 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-proxy-harness-followup-overview.md` (全体管理文書)、`261208-proxy-harness-followup-discussion.md` (検討用 Markdown、合意版 3)、`261208-proxy-harness-followup-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261208-proxy-harness-followup-backlog.md` (残課題一覧)、`261208-proxy-harness-followup-validation.md` (確認記録)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。この文書は、案件 `proxy-harness-followup` の最終仕様です。
-->

# 261208 プロキシと基盤の続き 最終仕様

ファイル名: `261208-proxy-harness-followup-design.md`

## 1. 目的と範囲

前の案件の残課題のうち、この環境で確かめを完結できるものを確かめ、文書の未検証の行を減らします。あわせて、検証の基盤 (`scripts/interactive/`) の既知の弱点を直します。

| 項目 | 内容 | 章 |
| --- | --- | --- |
| BL-066 | 実在のリバース プロキシ (nginx) での `X-Forwarded-For` と `--trusted-proxy` による接続元の制限 | 3 |
| BL-030 の一部 | nginx 経由の `chat_inbox` の待ち受けと、待ち受けの中断 | 3 |
| BL-067 | Windows の実行ファイルでの、区分、接続元の制限、管理のツールの手での確認 | 4 |
| BL-068 | 準備済みの後に出る Codex の「Trust this folder?」に、基盤が応答すること | 5 |
| BL-054 の一部 | シナリオが止まったときの証拠 (スタック) と、残りのトークンの走査の時間の上限 | 6 |
| 未検証の行 | `cli-without-mcp.md` の終了コードの行、`user-guide.md` の即時終了の行、Linux arm64 の行、物理的なキーボードの Ctrl+C の行 | 7 |

範囲外:

- 物理的に別のマシンからの接続、WSL ではない Linux での確認 (BL-035 の (1) と (9)、Kiro CLI native Linux) は、未検証のまま、この案件の残課題一覧に残します。
- 開発元への報告 (BL-051、BL-055、BL-040) は送りません。
- BL-035 の (3)、(13)、(17) は残課題から外します。(3) の文書の記載 (検証済みの範囲と制限事項) は残します。
- サーバーの製品のコード (`internal/`、`cmd/`) は、確認で想定と違う結果が出た場合だけ変えます。その場合は作業を止め、直し方を利用者に確認します。

## 2. 作業の順序とコミット

1. 7 章の WSL の確認 (`cli-without-mcp.md` の 309 行、`user-guide.md` の 650 行) と、651 行の書き換え。
2. 3 章 (BL-066、BL-030 の一部)。WSL の確認の後に、Windows のホストからの接続を watercooler-sub-Win が行います。
3. 4 章 (BL-067)。watercooler-sub-Win。2 と並行してよい。
4. 5 章と 6 章 (基盤の変更)。実装は Grok (推論の強さ High) が行い、このセッションがレビューします。基盤の変更は Fable もレビューします。
5. 5.4 の実機の確認 (Linux と Windows) と、Windows の回帰。
6. 7 章の物理的なキーボードの Ctrl+C (利用者の操作)。2 から 5 のどこで行ってもよい。

項目ごとに、`docs/ja/` を先に変え、同じコミットで `docs/en/` に反映します。コミットの前に `go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む) と `go test ./...` を、基盤の変更では基盤の自己試験 (`python3 -m unittest discover -s scripts/interactive/tests`) を通します。コミットは main にプッシュし、CI を確かめます。

## 3. BL-066 と BL-030 の一部: nginx 経由の接続

### 3.1 構成

- WSL (Linux x86_64) で、作業ツリーから作った `linux-amd64` の実行ファイルを、新しい一時的なデータベースで起動します。

    ```bash
    agents-watercooler-mcp serve --listen 127.0.0.1:<ポート> --allowed-host watercooler.test --trusted-proxy 127.0.0.1 --db <一時フォルダー>/w.db
    ```

- nginx は、ルートレスの podman のコンテナー (`docker.io/library/nginx`) を `--network host` で動かします。待ち受けは `listen <ポート> ssl;` と `listen [::]:<ポート> ssl;`、証明書は一時フォルダーで作る自己署名の証明書 (`watercooler.test`) です。`location /` は、利用ガイドの nginx の設定の例と同じ指定 (`proxy_set_header Host`、`X-Forwarded-For $proxy_add_x_forwarded_for`、`proxy_http_version 1.1`、`proxy_buffering off`、`proxy_read_timeout 600s`) にします。
- 要求は `curl` で `https://watercooler.test:<ポート>/mcp` に送り、名前を `--resolve` で接続先のアドレスに結び付け、自己署名の証明書は `--cacert` で信頼します。
- ユーザーは `user add` で作り、トークンは一時フォルダーのファイルにだけ置きます (表示しません)。
- 接続元は次の 4 つです。
    - WSL のループバック (`127.0.0.1`)
    - WSL の `::1`
    - WSL の `eth0` のアドレスへの、WSL 自身からの接続
    - Windows のホストから WSL の `eth0` のアドレスへの接続 (watercooler-sub-Win の `curl.exe`)。サーバーから見た接続元は、WSL の NAT の Windows の側のアドレスになる見込みで、実際の値を記録します。
- 確認の後、コンテナー、一時フォルダー、データベースを消します。ホストの設定 (ファイアウォールの規則など) は変えません。Windows から WSL のアドレスに届かない場合は、作業を止めて利用者に確認します。

### 3.2 確認すること

| # | 確認 | 期待する結果 |
| --- | --- | --- |
| P1 | 許可の一覧のないユーザーの `tools/call` (`watercooler_info`)、4 つの接続元から | すべて成功 |
| P2 | 許可の一覧を Windows の側の接続元のアドレスだけにしたユーザーの要求 | Windows から成功。WSL の 3 つの接続元から 403 (本文の接続元が実際の接続元) |
| P3 | 許可の一覧を `127.0.0.1` だけにしたユーザーの要求 | WSL のループバックから成功。`::1`、WSL の `eth0`、Windows から 403 |
| P4 | P2 のユーザーが、WSL から、許可したアドレスを書いた偽の `X-Forwarded-For` を付けた要求 (1 つの値、複数の値、ヘッダーを 2 行) | すべて 403 (nginx が付け足す実際の接続元で判定する) |
| P5 | トークンなしと、許可していない `Host` の要求 | 401 と 403 (利用ガイドの既存の検証の結果と同じ) |
| P6 | nginx 経由の `chat_inbox` (`wait_seconds` 40) の待ち受け中に、別のユーザーが送信 | 待ち受けが、送られたメッセージを受け取って返る |
| P7 | nginx 経由の `chat_inbox` (`wait_seconds` 40) の待ち受け中に、クライアントの `curl` を止める | サーバーの `/healthz` (ループバックへの直接の要求) の `waiting` が、待ち受け中の 1 から 0 に戻る |
| P8 | Claude Code を、nginx の URL (`https://watercooler.test:<ポート>/mcp`、自己署名の証明書は `NODE_EXTRA_CA_CERTS` で信頼) に登録し、参加と送受信 | 参加し、相手役 (`curl`) との送受信ができる。確認の後、登録を消す |

### 3.3 文書への反映

- `docs/ja/user-guide.md` の「実在のリバース プロキシ (nginx など) での `X-Forwarded-For` と `--trusted-proxy`」の行を、検証済 (実機。nginx、podman の版、OS、接続元) に書き換えます。
- 同じく「リバース プロキシ (`--allowed-host`) 経由の接続と、nginx の設定の例」の行を、今回の結果 (待ち受けの受信と中断、Claude Code の版) に書き換えます。
- 想定と違う結果が出た場合は、作業を止め、直し方を利用者に確認します。

## 4. BL-067: Windows での手での確認

- 環境: Windows 11 (x64)。watercooler-sub-Win が、Windows の複製で `go build` した `windows-amd64` の実行ファイルで行います。新しい一時的なデータベースを使い、ホストの設定は変えません。
- 手順: 前の案件で WSL で行った手での確認と同じ 16 項目 (`user allow-from` の正常と誤り、予約ユーザーの `user role`、`user list` の列、管理者と member と local の `admin_user_list`、`X-Forwarded-For` の読み方の 4 通り、旧い接頭辞のトークンの 401、`admin_user_remove` の `confirm`、`admin_user_allow_from` と `admin_user_expiry`、ログにトークンが出ないこと) を、`curl.exe` で行います。
- Windows に固有の追加:
    - `--listen [::1]:<ポート>` での起動と、`::1` からの要求。許可の一覧が `127.0.0.1` だけのユーザーは 403 で、本文の接続元が `::1` であること。
    - `localhost` を名前にした要求 (`--listen 127.0.0.1:<ポート>`)。
    - `user list` の表示を、Windows PowerShell 5.1 と PowerShell 7 の両方で確かめること (列がそろい、文字化けしないこと)。
- 合格の条件: 16 項目の結果が WSL の結果と一致し、追加の 3 項目が期待どおりであること。
- 文書への反映: `docs/ja/user-guide.md` の「区分、接続元の制限、管理のツールの、Windows での手での確認」の行を検証済に書き換えます。

## 5. BL-068: 準備済みの後に出る信頼の問い

### 5.1 原因

`Agent.start` は、画面に準備済みの文字列 (`ready`) を見た時点で戻ります。Windows の Codex 0.174.0 は、信頼の指定が効かない場合、準備済みの文字列を含む画面を描いた後に「Trust this folder?」を出すため、基盤は問いに応答しないまま指示を送ります。

### 5.2 変更

- `Definition` に、準備済みと判定した後に画面が落ち着くのを待つ秒数 `ready_settle` (既定 0) を加えます。
- `Agent.start` は、準備済みの文字列を見つけたとき、`ready_settle` が 0 より大きければ、出力が `ready_settle` 秒止まるまで (上限は `ready_settle` の 4 倍) 待ってから、画面を見直します。まだ応答していない起動時の画面 (`dialogs`) が出ていれば応答し、準備済みの判定をやり直します。出ていなければ戻ります。
- Codex の定義の `ready_settle` を 3 秒にします。ほかの CLI は 0 のままで、起動の時間は変わりません。
- コメント (英語) に、Codex が準備済みの画面の後に信頼の問いを出すことがある理由を書きます。

### 5.3 自己試験

- `scripts/interactive/tests/` の偽の CLI に、準備済みの文字列を出した 1 秒後に信頼の問いを出し、応答のキーを受けてから準備済みに戻る動作を加えます。
- `ready_settle` のある定義では問いに応答して戻ること、`ready_settle` が 0 の定義では今までどおり準備済みの時点で戻ることを確かめます。
- 自己試験の全件が Linux で通ること。

### 5.4 実機の確認

- 確かめる対象として Codex を動かします (作業の担い手には使いません)。
- 信頼の指定 (`folder_args`) を外した Codex の定義で、新しい Git のリポジトリのフォルダーで起動し、問いに応答して、指示の応答が完了することを確かめます。Linux x86_64 (WSL 2) と Windows 11 で各 1 回 (応答が完了しなければ、原因を調べてから 1 回だけやり直します)。この確認は、確認用の一時的なスクリプト (セッション用の一時フォルダー) で、定義を複製して `folder_args` を外して行います。
- 信頼の指定がある通常の起動で、Windows の 6 つの CLI のシナリオ 1 が `done` になること (回帰)。agy は、モデル `claude-sonnet-5-5-medium` を指定して動かします (5.5)。
- 信頼の指定を外した実行で Codex の設定に加わる、確認用フォルダーの信頼の記録は、取り除かず、件数を記録します。

### 5.5 agy のモデルの指定

- `Definition` に、モデルを指定する起動の引数を作る `model_args` (既定なし) を加え、agy の定義は `["--model", <モデル>]` を返します。
- `verify.py run` に `--model NAME=MODEL` (繰り返し指定できる) を加えます。指定した CLI の対話の画面の起動に `model_args` を付け、結果の `selected_model` に記録します。Kiro CLI の既存のモデルの扱いは変えません。`model_args` のない CLI にモデルを指定した場合は、使い方の誤り (終了コード 2) にします。
- 自己試験に、`--model` の解釈と、起動の引数に付くことの試験を加えます。

### 5.6 文書への反映

- `docs/ja/interactive-verification.md` の制限事項から、Windows の Codex の信頼の問いに応答しない件を削り、検証済みの範囲の該当の行を更新します。
- 同じ文書の `verify.py run` の使い方に `--model` を加えます。

## 6. BL-054 の一部: 止まったときの証拠と時間の上限

### 6.1 変更

- `verify.py run` は、シナリオごとに `faulthandler.dump_traceback_later` を設定し、シナリオが上限の時間を過ぎても終わらない場合に、基盤の Python のすべてのスレッドのスタックを、そのシナリオの確認用フォルダーの `stack.txt` に書きます。上限の既定は 1800 秒とし、`--stack-after SECONDS` で変えられます。シナリオが終わったら設定を解除します。書いた後も実行は続けます (止めません)。
- シナリオ 6 の残りのトークンの走査 (`_leftovers`) に時間の上限 (既定 120 秒) を設けます。上限を過ぎたら走査をやめ、シナリオ 6 の結果を `unverified` とし、`reason` に、走査が上限を過ぎたことと、それまでに見たファイルの数を書きます。トークンは結果にも `reason` にも書きません。

### 6.2 自己試験

- 短い上限で、止まる関数を模したシナリオから `stack.txt` ができること。
- 走査の上限を短くして、`_leftovers` が上限で打ち切られ、シナリオ 6 が `unverified` と理由を記録すること。

### 6.3 文書への反映

- `docs/ja/interactive-verification.md` の `verify.py run` の使い方に `--stack-after` を、結果の説明に `stack.txt` と走査の上限を加えます。
- 原因の調査は再発を待ちます。残課題一覧に、再発したときに `stack.txt` で調べることを残します。

## 7. 未検証の行

| 行 | 確認または変更 | 環境 |
| --- | --- | --- |
| `docs/ja/cli-without-mcp.md` の「実行ファイルでの、サーバー停止中の終了コード 3、未知のツールと未知のキーの終了コード 2、`--json -` での標準入力」 | 実行ファイルで、サーバーを止めた状態の `call` の終了コード 3、未知のツールと未知のキーの終了コード 2、`--json -` で標準入力から引数を渡した `call` の成功を確かめ、検証済にします | WSL、`linux-amd64` の実行ファイル |
| `docs/ja/user-guide.md` の「実行ファイルで、終わっていない参加がなければ、停止の操作の後すぐに終了すること」 | 参加のないサーバーに `SIGINT` を送り、表示 (`shutting down ...`、`stopped`)、終了コード 0、送ってから終了までの時間 (1 秒未満) を確かめ、検証済にします。比べるため、参加のあるサーバーでは 5 秒まで待つことも確かめます | WSL、`linux-amd64` の実行ファイル |
| `docs/ja/user-guide.md` の「Linux arm64 の実行ファイル」 | 状態を - にし、理由「arm64 の実機がないため、試験の対象外です。クロスビルドだけを確かめています。」を書きます | - |
| `docs/ja/user-guide.md` の「物理的なキーボードでの Ctrl+C」 | 利用者が、Windows のコンソール (Windows Terminal の PowerShell) で起動した `windows-amd64` のサーバーに、物理的なキーボードで Ctrl+C を押します。表示と終了コード 0 を watercooler-sub-Win が記録し、検証済にします | Windows 11 (x64) |

## 8. 作業の分担と環境

- このセッション (Linux (WSL)): 管理、レビュー、WSL の確認、記録、コミット。
- Grok (推論の強さ High、`--permission-mode bypassPermissions`): 5 章と 6 章の実装と自己試験、文書の下書き。Kiro CLI も使えます。Codex と agy は作業の担い手に使いません。
- Fable: 5 章と 6 章の変更のレビュー。
- watercooler-sub-Win (Windows): 3 章の Windows からの接続、4 章、5.4 の Windows の確認と回帰、7 章の Ctrl+C の記録。
- 利用者: 7 章の物理的なキーボードでの Ctrl+C。
- Codex と agy の利用枠が足りない場合は、回復を待ちます。
- 確認の結果は、確認記録 `261208-proxy-harness-followup-validation.md` に書きます。

## 9. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 実在の nginx での接続元の判定と、待ち受けと中断の結果 | `docs/ja/user-guide.md` と `docs/en/user-guide.md` の検証済みの範囲 |
| Windows での区分、接続元の制限、管理のツールの結果 | 同上 |
| 準備済みの後に信頼の問いを出す CLI があり、`ready_settle` で待つこと | `scripts/interactive/harness/agents.py` のコメント、`docs/ja/interactive-verification.md` の CLI の定義の説明 |
| `--model`、`--stack-after`、`stack.txt`、走査の上限 | `docs/ja/interactive-verification.md` と `docs/en/interactive-verification.md` |
| 未検証の行の確認の結果と、arm64 の扱い | `docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md` と、それぞれの `docs/en/` |

## 10. 受入条件

1. 各コミットの前に、`go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む) と `go test ./...` が通ること。基盤の変更では、基盤の自己試験が Linux と Windows で通ること。
2. 各プッシュの後の CI が、3 つの OS と `build` で通ること。
3. 3.2 の P1 から P8 が期待どおりで、3.3 の文書に反映されていること。
4. 4 章の 16 項目と追加の 3 項目が期待どおりで、文書に反映されていること。
5. 5.3 の自己試験が通り、5.4 の確認 (信頼の指定を外した Codex で問いに応答して完了 (Linux と Windows)、Windows の 6 つの CLI のシナリオ 1 が `done`) がそろい、5.6 の文書に反映されていること。
6. 6.2 の自己試験が通り、6.3 の文書に反映されていること。
7. 7 章の 4 行が、表のとおりに確かめられ、または書き換えられていること。
8. 文書が `AGENTS.md` の方針 (検証済みの範囲の書き方、macOS は - と理由、`docs/ja/` と `docs/en/` を同じコミットで変える) に従うこと。
9. 確認で加えたもの (コンテナー、一時的なデータベース、CLI の登録) が片付いていること (Codex の信頼の記録は件数の記録だけ)。
