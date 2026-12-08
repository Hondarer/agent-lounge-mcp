<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-08 06:28:40 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261208-remaining-backlog-overview.md` (全体管理文書)、`261208-remaining-backlog-discussion.md` (検討用 Markdown)、`261208-remaining-backlog-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261208-remaining-backlog-validation.md` (確認記録)、`261208-remaining-backlog-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261208 残課題の続き 最終仕様

ファイル名: `261208-remaining-backlog-design.md`

## 1. 目的と範囲

4 件の残課題を対策します。

| 課題 | 内容 | 種類 |
| --- | --- | --- |
| BL-031 | 管理者の区分と管理のツール、ユーザーごとの接続元の制限、信頼するプロキシ、トークンの接頭辞の変更 | 製品の機能 |
| BL-064 | Windows の実機での、信頼の画面の起動の指定 (Codex、agy)、名前を変えたサーバーの登録とシナリオ、CLI の方式、自己試験の確認 | 確認 |
| BL-051 | インストーラー版の PowerShell 7 での、Windows の Codex のサンドボックスの確認と、報告の文面の更新 | 確認 |
| BL-013 | `docs/ja/` の英訳 (`docs/en/`)、README の併記、GitHub の概要の英語化 | 文書 |

対象外: 対策元の残課題のうち、BL-055、BL-030、BL-035、BL-040、Kiro CLI native Linux、BL-054。報告の送信 (BL-051 の (1))。

## 2. 進め方

### 2.1 順序と担い手

| 順 | 課題 | 担い手 | 理由 |
| --- | --- | --- | --- |
| 1 | BL-031 | このセッション (Linux (WSL)) | 製品を変えるため、Windows の確認 (BL-064) より先に行い、Windows では変更の後の実行ファイルを確かめます。 |
| 2 | BL-064 | watercooler-sub-Win (Windows) が実行し、このセッションが記録と文書を担います。 | |
| 3 | BL-051 | このセッションが SSH で仮想マシンを操作し、ホストのチェックポイントの操作は watercooler-sub-Win が行います。 | 仮想マシン `test-bed` を使う別のセッション (back-wsl) の作業の後に行います。 |
| 4 | BL-013 | agy が訳し、このセッションが起動と確認を担います。 | ほかの 3 件の文書の変更の後に行います。 |

> [!NOTE]
> BL-051 は、back-wsl の作業の終わり (未確定) を待ちます。BL-051 を待つ間に BL-013 以外の作業がすべて終わった場合は、BL-013 を BL-051 より先に始めるかを利用者に確認します (英訳の後に BL-051 の文書の変更を英語にも反映する必要が生じるため)。

### 2.2 コミットと CI

課題ごとに、作業と局所の検証 (`go vet ./...`、`go test ./...`、基盤の自己試験のうち該当するもの) の後に、コミットして `main` へプッシュします。プッシュの後、`gh run list` と `gh run view` で CI (`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build`) の結果を確かめ、検証済みの範囲に反映します。CI の反映だけの変更は、次の課題のコミットに含めて構いません。

### 2.3 確認記録

実機の確認の結果 (Windows、仮想マシン)、観測の値、Codex の開発元への報告の文面 (更新版) は、確認記録 `261208-remaining-backlog-validation.md` に書きます。正本の文書には、検証済みの範囲と手順に必要な結論だけを書きます。

## 3. BL-031 トークンの運用の機能

### 3.1 権限の区分

- ユーザーには、区分 `member` (一般) と `admin` (管理者) のどちらかがあります。既定は `member` です。
- 区分は、管理コマンドだけで変えます。MCP のツールでは変えられません。
- ユーザー `local` (トークンのない要求) は、常に `member` です。区分を変えられません。
- 管理者は、管理のツール (3.3) を呼べます。一般のユーザーが呼ぶと、ツールのエラー (`only an administrator can use <ツール名>: ask the server administrator.`) を返します。それ以外の操作 (参加、チャット、メモリ) は、区分で変わりません。

### 3.2 管理コマンド

```text
agents-watercooler-mcp user add <名前> [--admin] [--expires-in <期間>] [--db FILE]
agents-watercooler-mcp user role <名前> (admin | member) [--db FILE]
agents-watercooler-mcp user allow-from <名前> (<アドレスまたは CIDR>... | --any) [--db FILE]
agents-watercooler-mcp user list [--db FILE]
```

| コマンド | 動作 | 出力 |
| --- | --- | --- |
| `user add --admin` | 管理者の区分でユーザーを作ります。それ以外は今の `user add` と同じです。 | 今の `user add` と同じ |
| `user role` | 区分を変えます。`local` は対象にできません (終了コード 1)。 | 標準出力に、ユーザー名と新しい区分を 1 行 |
| `user allow-from` | 許可する接続元を、指定した値の集まりに置き換えます。`--any` で、制限をなくします。値と `--any` は同時に指定できません。`local` は対象にできません。 | 標準出力に、ユーザー名と、新しい許可の一覧 (または `any`) を 1 行 |
| `user list` | 列に `ROLE` (`admin` または `member`) と `ALLOW_FROM` (コンマ区切りの値、制限がなければ `-`) を加えます。 | 見出しの行は `NAME`、`ROLE`、`CREATED`、`SESSIONS`、`LAST_USED`、`EXPIRES`、`ALLOW_FROM` |

- 許可の値は、IPv4 または IPv6 のアドレス (`192.168.10.5`、`::1`) か、CIDR (`192.168.10.0/24`、`fd00::/8`) です。アドレスは、全体を表す CIDR (`/32`、`/128`) として保存します。保存の前に、正規の形 (ネットワークのアドレス、小文字) にそろえ、重複を除きます。1 人あたりの上限は 64 個です。
- IPv4 を写した IPv6 のアドレス (`::ffff:192.168.10.5`) の接続元は、IPv4 のアドレスとして照合します。
- 終了コードは、既存のユーザーの管理コマンドと同じです (成功 0、対象がないなどの失敗 1、書式の誤り 2)。

### 3.3 管理のツール

管理者の区分のユーザーに、次の 4 つの MCP のツールを提供します。参加 (`watercooler_join`) は要りません。新しいツールの群 `admin` として、`watercooler_help` とツールの一覧に載せます。

| ツール | 入力 | 動作と出力 |
| --- | --- | --- |
| `admin_user_list` | なし | ユーザーの一覧。各ユーザーの `name`、`role`、`created_at`、`sessions`、`last_used_at`、`token_expires_at`、`allow_from` (配列。制限がなければ空)。トークンとハッシュ値は出しません。 |
| `admin_user_expiry` | `name`、`expires_in` (期間) または `never` (真偽値) のどちらか 1 つ | `user expiry` と同じ。出力は、ユーザー名と新しい有効期限 (または有効期限がないこと)。 |
| `admin_user_remove` | `name`、`confirm` (真偽値、既定は偽) | `confirm` が偽なら、削除される件数を返し、何もしません。真なら、`user remove --yes` と同じく削除し、削除した件数を返します。 |
| `admin_user_allow_from` | `name`、`allow_from` (文字列の配列) または `any` (真偽値) のどちらか 1 つ | `user allow-from` と同じ。出力は、ユーザー名と新しい許可の一覧。 |

- 対象に `local` を指定すると、エラーにします (管理コマンドと同じ)。
- 管理者が自分を削除することも、自分の許可を変えることもできます。自分を削除した後の要求は、トークンが無効になり 401 になります。
- トークンの発行 (`user add`、`user rotate`)、区分の変更、セッション・メッセージ・メモリの管理は、ツールにしません。

> [!NOTE]
> ツールの一覧 (`tools/list`) は、要求のユーザーにかかわらず同じです。サーバーは状態を持たない受け口で、要求ごとにツールの一覧を変えると、CLI が覚えた一覧と食い違うためです。一般のユーザーが管理のツールを呼んだ場合は、3.1 のエラーを返します。

### 3.4 接続元の制限

- 許可の一覧があるユーザーのトークンの要求は、接続元 (3.5) が一覧のどれかに含まれる場合だけ受け付けます。含まれない場合は、状態コード 403 と、本文 `agents-watercooler-mcp rejected the request because user <名前> is not allowed to connect from <接続元のアドレス>: ask the server administrator to allow this address (agents-watercooler-mcp user allow-from).` を返します。トークンを照合した後、ユーザーが分かった段階で判定します。
- 許可の一覧がないユーザーは、どこからでも使えます (今と同じ)。`local` には一覧がありません。
- 待ち受け中の `chat_inbox` は、トークンの確認 (5[秒] ごとと新着の時) と同じ時に、要求の接続元がまだ許可されているかを確かめます。許可から外れた場合は、待ち受けをやめ、メッセージを渡さずにエラー (`your address is no longer allowed for this user: ...`) を返します。
- 拒否の記録: 拒否した要求は、サーバーのログに、ユーザー名と接続元のアドレスを 1 行書きます (トークンは書きません)。

### 3.5 接続元の決め方と信頼するプロキシ

```text
agents-watercooler-mcp serve ... [--trusted-proxy ADDR|CIDR]...
```

- `--trusted-proxy` は、`X-Forwarded-For` を読む相手のアドレスまたは CIDR です。くり返し指定できます。値の形は 3.2 の許可の値と同じです。指定がなければ、ヘッダーは読みません。
- 接続元は、次の順に決めます。
    1. 直接の接続元 (TCP の接続の相手のアドレス) を `A` とします。
    2. `A` が信頼するプロキシでなければ、`A` を接続元とします。
    3. `A` が信頼するプロキシなら、要求のすべての `X-Forwarded-For` の値をコンマで区切って順に並べ、右から 1 つずつ読みます。信頼するプロキシでない最初の値を接続元とし、その左の値は読みません。すべて信頼するプロキシなら、最も左の値を接続元とします。
    4. `X-Forwarded-For` がない場合は、`A` を接続元とします。右から読む途中でアドレスとして読めない値 (ポート付き、空、名前など) に当たった場合は、接続元を「不明」とします。不明の接続元は、許可の一覧があるユーザーでは拒否され (403、本文のアドレスは `unknown`)、一覧がないユーザーでは通ります。
- `Forwarded` (RFC 7239) は読みません。
- `--trusted-proxy` は、トークンが必須になる条件 (`docs/ja/reference.md` の「トークンが必須になる条件」) を変えません。前段にプロキシを置く構成では、今と同じく `--allowed-host` を指定します。
- 接続の診断 (`--log-connections`) の記録は変えません。

### 3.6 トークンの接頭辞

- 接頭辞を `alm_` から `awm_` に変えます。全体は 47 文字 (`awm_[A-Za-z0-9_-]{43}`) で、長さは同じです。
- `alm_` のトークンは、形の誤りとして拒否します (401、`invalid_token`)。既存のトークンは、`user rotate` で発行し直します。データベースのハッシュ値は変えません (旧いトークンは、形の検査で照合の前に拒否されます)。

### 3.7 スキーマ (版 11)

`internal/store/schema/0011_user_roles.sql` を加えます。公開済みのスクリプトは変えません。

```sql
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin'));

CREATE TABLE user_allowed_sources (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prefix  TEXT    NOT NULL, -- 正規の形の CIDR
    PRIMARY KEY (user_id, prefix)
) STRICT, WITHOUT ROWID;
```

既存のユーザーは `member` で、許可の一覧はありません (制限なし)。SQL は `internal/store/` に置きます。

### 3.8 変更するファイル

| 区分 | ファイル |
| --- | --- |
| 製品 | `internal/auth/auth.go` (接頭辞)、`internal/store/users.go` と新しいスキーマ、`internal/server/auth.go` (接続元の判定、403)、`internal/config/config.go` (`--trusted-proxy`)、`internal/tools/` (管理のツール、`help.go` の案内、`chat_inbox` の確認)、`cmd/agents-watercooler-mcp/user.go`、`main.go` (オプション) |
| 試験 | 上記の各パッケージの試験。接頭辞を含む既存の試験 (`internal/auth/auth_test.go`、`cmd/agents-watercooler-mcp/user_test.go`、`internal/watercoolercli/integration_test.go`、`scripts/interactive/tests/test_harness.py`) |
| 文書 | `docs/ja/reference.md` (起動のオプション、ユーザーの管理、ユーザーとトークンの規則、認証、ツール一覧、制限事項)、`docs/ja/user-guide.md` (複数の利用者で使う、リバース プロキシで HTTPS にする、注意のトークンの検索の例、検証済みの範囲) |

nginx の設定の例に `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;` を加え、`--trusted-proxy 127.0.0.1` を付けた起動の例を示します。

### 3.9 試験

| 対象 | 確かめること |
| --- | --- |
| 接頭辞 | 発行するトークンが `awm_` で始まり 47 文字であること。`alm_` のトークンが 401 になること。 |
| 区分 | `user add --admin`、`user role` の変更と `user list` の `ROLE`。`local` を対象にできないこと。スキーマの版 10 から 11 への移行で、既存のユーザーが `member` になること。 |
| 管理のツール | 管理者が 4 つのツールを使えること。一般のユーザーと `local` がエラーになること。`admin_user_remove` の `confirm` の有無。入力の誤り (`expires_in` と `never` の両方など)。 |
| 接続元の制限 | 許可の一覧に含まれる・含まれないアドレスの要求 (IPv4、IPv6、写した IPv6)。一覧がないユーザー。403 の本文。`user allow-from` の正規化、重複、上限、`--any`。待ち受け中の `chat_inbox` が、許可から外れた時にエラーを返すこと。 |
| 信頼するプロキシ | 3.5 の各規則 (信頼しない直接の接続元、右から辿る、すべて信頼、ヘッダーなし、読めない値、複数のヘッダー)。`--trusted-proxy` の値の検査。 |

## 4. BL-064 Windows の実機の確認

watercooler-sub-Win が、Windows 11 の実機で、BL-031 の変更の後のリポジトリ (`main` を `git pull`) で行います。

### 4.1 準備

1. 空の旧名の保存場所 `%LOCALAPPDATA%\agent-lounge-mcp` を取り除きます (中が空のフォルダーだけであることを確かめてから)。`.claude.json` の記録と Grok の履歴は残します。
2. Windows の Go で、サーバーの実行ファイル (`windows-amd64`) を作ります。版 (`agents-watercooler-mcp version`) を記録します。

### 4.2 確認の項目

| 項目 | 方法 | 合格の条件 |
| --- | --- | --- |
| (c) 自己試験 | `python -m unittest discover -s scripts/interactive/tests` | 失敗とエラーが 0 件 (省略は、理由を記録) |
| (a) Codex の信頼の指定 | 新しい Git のリポジトリを作業フォルダーにして、基盤の `Agent.start` と `Agent.ask` を実行します。続けて、定義の `folder_args` を外した場合も実行します。前後で `~/.codex/config.toml` を比べます。 | 指定ありで、信頼の画面に応答せず準備済みになり、応答が完了し、`config.toml` が変わらないこと。指定なしで、画面に応答して準備済みになること。指定が効かない場合は、記録して 4.4 に従います。 |
| (a) agy の信頼の指定 | 信頼されていないフォルダーで、同じく指定あり・なしを実行し、`~/.gemini/antigravity-cli/settings.json` を比べます。 | Codex と同じ |
| (b) 6 つの CLI の登録 | 利用ガイドの「エージェントへの登録」の手順で、新しい名前 (`agents-watercooler`) で 6 つの CLI に登録します (Kiro CLI は、今の検証済みの方法と同じ)。 | 各 CLI の一覧に登録が出ること |
| (b) シナリオ 1 から 6 | `docs/ja/interactive-verification.md` の「シナリオを実行する」の手順で、6 つの CLI のシナリオ 1 から 5 と、Codex、Copilot CLI、agy、Kiro CLI のシナリオ 6 を実行します。 | すべて `done`。シナリオ 2 と 3 は合格。シナリオ 6 でトークンの残りがないこと |
| (b) CLI の方式 | `connection add` で登録し、`tools` と `call` (参加、ルームへの送受信) を手で確かめ、登録のファイルが `%LOCALAPPDATA%\agents-watercooler-mcp\connections` にあることと、`connection remove` で消えることを確かめます。 | 各コマンドが成功し、保存場所が新しい名前であること |

- 確認で各 CLI の設定に加わる記録 (信頼の記録、登録) は許容し、取り除きません。加わった件数を記録します。
- 結果は、CLI の版と OS の版を添えて、このセッションに返します。

### 4.3 文書の変更

結果に従って、次の検証済みの範囲を書き換えます (行の追加、版と環境の更新、未検証の記載の削除)。

- `docs/ja/interactive-verification.md`: 自己試験の全件の行 (Windows の件数)、信頼の指定の行 (Windows)、シナリオの行 (名前を変えたサーバーでの Windows)、制限事項。
- `docs/ja/user-guide.md`: Windows の登録と会話の行。
- `docs/ja/cli-without-mcp.md`: Windows の CLI の方式の行と保存場所。
- `.agents/skills/*/SKILL.md`: 検証済みの範囲を書いている文の、Windows の記載 (変わる場合だけ)。

### 4.4 指定が効かない場合

Windows で信頼の指定が効かない (画面が出る) 場合は、基盤は今のまま画面に応答して動くため、定義は変えず、結果を検証済みの範囲と制限事項に書き、原因の調べ方を残課題に記録します。シナリオが `done` にならない場合は、作業を止めて利用者に報告します。

## 5. BL-051 インストーラー版の PowerShell 7 での確認

### 5.1 手順

1. back-wsl の作業の終わりの知らせを受けた後、watercooler-sub-Win が、ホストで `test-bed` のチェックポイント `before-remaining-backlog-bl051` を作ります。
2. このセッションが `ssh test-bed` で入り、ゲストの版、Store 版の PowerShell 7 の実行エイリアスがないこと、`PATH` を記録します。
3. 足りないものを入れます: PowerShell 7 の MSI (公開されている最新の安定版)、Node.js の MSI (LTS)、Codex (`npm install -g @openai/codex`)。入れた版を記録します。
4. Codex のログインは、このセッションが `codex login --device-auth` を実行し、表示された URL とコードを利用者に伝え、利用者がブラウザーで承認します。エージェントは、パスワードと認証のファイルの中身を扱いません。
5. `PATH` で最初に見つかる `pwsh` が MSI 版 (`C:\Program Files\PowerShell\7\pwsh.exe`) であることを確かめ、作業フォルダー (`C:\bl051`) で、`codex exec --skip-git-repo-check -s read-only` と `-s workspace-write` のそれぞれで、`hostname` を実行させる指示を 3 回ずつ実行します。`CreateProcessAsUserW failed` の有無と、実行の結果を記録します。
6. 結果を確認記録に書いた後、watercooler-sub-Win が、チェックポイント `before-remaining-backlog-bl051` へ戻し、仮想マシンを停止します。チェックポイントは消しません。back-wsl に、戻したことを知らせます。

### 5.2 文書と報告

- `docs/ja/user-guide.md` の、Codex のサンドボックスと PowerShell 7 の注意と、検証済みの範囲に、インストーラー版の結果を書きます。条件として「SSH のセッションで確認」と書きます。
- Codex の開発元への報告の文面を、結果を反映して確認記録 `261208-remaining-backlog-validation.md` に書き直します (過去の確認記録は変えません)。送信は残課題に残します。

## 6. BL-013 英訳

### 6.1 対象と構成

| 英語版 | 正本 |
| --- | --- |
| `docs/en/reference.md` | `docs/ja/reference.md` |
| `docs/en/user-guide.md` | `docs/ja/user-guide.md` |
| `docs/en/cli-without-mcp.md` | `docs/ja/cli-without-mcp.md` |
| `docs/en/interactive-verification.md` | `docs/ja/interactive-verification.md` |
| `README.md` の `## English` | `README.md` の `## 日本語` |
| `docs/README.md` の `## English` | `docs/README.md` の `## 日本語` |

- `README.md` と `docs/README.md` は、冒頭に `[English](#english) | [日本語](#日本語)` を置き、`## English`、`## 日本語` の順に併記します。今の日本語の内容は、`## 日本語` の下に置き、見出しを 1 段下げます。`docs/README.md` の表は、英語の側に `English`、`Japanese (SSOT)` の 2 つの列を設けます。
- `docs/agents-watercooler-mcp-proposal.md` は日本語のみです。

### 6.2 訳し方 (agy への指示に含める方針)

- 見出しの構成、表、コード ブロックを、日本語版と 1 対 1 に保ちます。コード ブロックの中のコマンド、パス、ツール名、JSON は訳しません。コード ブロックの中の日本語の注記は訳します。
- 文書の内部のリンクは、英語の見出しのアンカーに合わせます。`docs/ja/` の文書へのリンクは、`docs/en/` の同じ文書へのリンクにします。
- 各文書の冒頭 (タイトルの直後) に、`This is a translation of [the Japanese version](../ja/<ファイル名>), which is authoritative.` を置きます。
- 用語: 検証済 → Verified、未検証 → Unverified、検証済みの範囲 → Verified scope、制限事項 → Limitations、参加の鍵 → session key、スコープ → scope、ルーム → room、メモリ → memory、ユーザー → user、管理者 → administrator、一般 → member、許可の画面 → approval prompt、信頼の画面 → trust prompt。
- 訳文は、自然な技術英語にします。日本語版の文体 (平易な語) を直訳しません。

### 6.3 agy の動かし方

```bash
agy -p --dangerously-skip-permissions --mode accept-edits "<指示>"
```

- 文書ごとに 1 回起動します。作業フォルダーはリポジトリの最上位です。指示には、6.2 の方針、対象の 1 つの正本のパス、書き込む先の 1 つのファイル、書き込む先以外を変えないことを含めます。
- 各回の後に、このセッションが次を確かめます。
    - `git status --short` で、書き込む先の外に変更がないこと (あれば、元に戻して agy に指示し直します)。
    - 見出しの数と階層、表の数、コード ブロックの数と中身 (日本語の注記を除く) が、正本と一致すること (比べるスクリプトは、セッション用の一時フォルダーに置きます)。
    - 内部のリンクが、英語版の見出しに解決すること。
    - 抜けや意味の違いがないことを、節ごとに読み比べます。
- 直す箇所は、このセッションが箇所と理由を書いて agy に再度指示します。このセッションは訳文を直接書き換えません。
- agy の版と、起動の回数を確認記録に書きます。

### 6.4 規範とスキルの更新

- `AGENTS.md` の「Languages」: `docs/en/` は存在する前提に書き換えます (`docs/ja/` を先に変え、同じコミットで `docs/en/` に反映する。食い違いは日本語版が優先。`README.md` と `docs/README.md` は英語、日本語の順に併記し、両方を同じコミットで変える)。「`docs/en/` はまだない」の記載を消します。
- `.agents/skills/*/SKILL.md`: 「Japanese; no English version exists yet」を、`docs/en/` の英語版を案内する記載に変えます。
- `docs/README.md` の「英語版 (`en/`) は未作成です」を消します。

### 6.5 GitHub の概要

英訳の作業の終わりに、次の文面を `gh repo edit --description` で設定します。

```text
An MCP server that lets multiple coding agents share conversations and short-lived memory.
```

## 7. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 管理者の区分、管理のツール、接続元の制限、信頼するプロキシ、トークンの形 | `docs/ja/reference.md` と `docs/en/reference.md`、`internal/tools/help.go` (`watercooler_help`) |
| プロキシ経由で接続元の制限を使う手順 (nginx の `X-Forwarded-For`、`--trusted-proxy`) | `docs/ja/user-guide.md` の「リバース プロキシで HTTPS にする」 |
| 接続元の判定の規則と、`X-Forwarded-For` を信頼するプロキシからだけ読む理由 | `internal/server/auth.go` のコメント |
| Windows の信頼の指定、名前を変えたサーバーの Windows での結果 | 各文書の検証済みの範囲 |
| インストーラー版の PowerShell 7 での Codex のサンドボックスの結果 | `docs/ja/user-guide.md` の注意と検証済みの範囲 |
| 英語版の扱い | `AGENTS.md` の「Languages」 |

## 8. 受入条件

1. `go vet ./...` (`GOOS=windows`、`GOOS=darwin` を含む) と `go test ./...` が、課題ごとのコミットの前に通ること。
2. 基盤の自己試験 (`python3 -m unittest discover -s scripts/interactive/tests`) が、Linux (WSL) と Windows で通ること。
3. 課題ごとのプッシュの後の CI が、3 つの OS と `build` で通ること。
4. BL-031: 3.9 の試験があり通ること。`docs/ja/reference.md` と `docs/ja/user-guide.md` が 3 章の仕様と一致すること。WSL で、実行ファイルを使って、管理者のトークンで 4 つの管理のツールを呼べること、一般のユーザーで拒否されること、接続元の制限が 403 を返すこと、`--trusted-proxy` を付けたループバックのプロキシ (確認用に簡単な中継を立てる、または `curl` でヘッダーを付ける) で接続元が `X-Forwarded-For` から決まることを、手で確かめること。
5. BL-064: 4.2 の項目の結果がそろい、4.3 の文書に反映されていること。
6. BL-051: 5.1 の手順の結果が確認記録にあり、5.2 の文書に反映され、仮想マシンが戻されていること。
7. BL-013: 6.1 の 6 つの英語版がそろい、6.3 の確認を通ったこと。6.4 の更新と 6.5 の設定が済んでいること。
8. 文書は `AGENTS.md` の方針 (検証済みの範囲の書き方、macOS は `-` と理由) に従うこと。
