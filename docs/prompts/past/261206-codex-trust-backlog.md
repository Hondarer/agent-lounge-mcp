<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-08 13:15:54 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53SFtsDSvJhYc36ibNF
稼働 OS: Linux (WSL)
上流文書: `261206-codex-trust-overview.md` (全体管理文書)、`261206-codex-trust-design.md` (最終仕様)、`261206-codex-trust-discussion.md` (検討用 Markdown)、`261206-codex-trust-lightadr.md` (簡易 ADR)、`261206-agent-backlog-backlog.md` (対策元の残課題一覧。BL-061 を対策)。いずれも削除されている場合があります。
下流文書: この残課題一覧を対策する継続作業が開始された場合は、その全体管理文書・検討用 Markdown・最終仕様・残課題一覧のパスを追記します。未作成の場合や、削除されている場合があります。
継続作業 (BL-064、BL-051、BL-031、BL-013): `../current/261208-remaining-backlog-overview.md` (全体管理文書)、`../current/261208-remaining-backlog-discussion.md` (検討用 Markdown)、`../current/261208-remaining-backlog-lightadr.md` (簡易 ADR)、`../current/261208-remaining-backlog-design.md` (最終仕様)。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時から各段階で、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新してください。フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記してください。
-->

# 261206 Codex の信頼の画面 残課題一覧

ファイル名: `261206-codex-trust-backlog.md`

## 案件の識別

案件名: `codex-trust` (Codex の信頼の画面)  
作成日: `2026-12-06`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に判明したが今回は対策しなかった最終的な残渣 (残課題) を記録したものです。作業の完了後に再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は除外しています。

対策元 `261206-agent-backlog-backlog.md` の BL-061 は、Codex と agy は記録を書かない起動の指定で、Claude Code は今のまま画面に応答することで、この案件で対応します (Claude Code の記録が残ることは、試験機だけの内容で製品の問題ではないため、残課題にしません)。Windows の実機の確認は対象外で、次の項目に転記しました。対策元の他の未対処の 10 件 (BL-055、BL-013、BL-030、BL-031、BL-035、BL-040、BL-051、Kiro CLI native Linux、BL-054、BL-060) は、この案件の対象外で、対策元の記載のまま残っています。BL-062 は対策元で解消済みです。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-064 | Windows での、信頼の画面の起動の指定 (Codex、agy) と、名前を変えたサーバーの登録とシナリオの確認 | 検討時見送り | 低 (基盤だけ) | 解消 (2026-12-08。継続案件 `261208-remaining-backlog`。指定が効かない場合の Windows での応答は、同案件の残課題 BL-068 へ転記) |
| BL-065 | この案件の変更の、GitHub Actions の CI の結果の未確認 | 作業中摘出 | 低 | 解消 (2026-12-06。案件のコミットの CI が 3 つの OS で成功) |

## BL-064 Windows での、信頼の画面の起動の指定 (Codex、agy) と、名前を変えたサーバーの登録とシナリオの確認

### 概要と問題点

- **現状の事象**: 起動の指定は、Linux x86_64 (WSL 2) だけで観測しました。Codex の `-c 'projects={"<作業フォルダー>"={trust_level="trusted"}}'` (Codex 0.174.0) と、agy の `--settings` の `trustedWorkspaces` (agy 1.5.25) です。Windows の Codex は、起動の経路 (`.cmd` の起動の仕組みで、引用符が残らない場合がある。`agents.py` の既存の注記) と、パスの区切り (`\`) の TOML での扱いが異なり、指定が効くかを確かめていません。Windows の agy は、パスの区切りの扱いと、信頼の記録の保存場所が WSL と同じかを確かめていません。また、名前を `agents-watercooler-mcp` に変えたサーバーでの、6 つの CLI の登録と基盤のシナリオ、保存場所 (`%LOCALAPPDATA%\agents-watercooler-mcp\connections`) も、Windows の実機では確かめていません (案件 `261206-rename-watercooler` から引き継ぎ)。
- **本来あるべき姿**: Windows の Codex と agy でも、指定が効くか、効かない場合の扱い (画面への応答) が確かめてあります。名前を変えたサーバーで、6 つの CLI の登録と基盤のシナリオ 1 から 6 が、Windows の実機で通ります。

### 経緯と見送り理由

- **摘出契機**: 案件 `codex-trust` の確認の範囲の決定 (簡易 ADR の LADR-004)。
- **今回の見送り理由**: 利用者の判断で、確認は自己試験と WSL の実機までです (簡易 ADR の LADR-004)。名前の変更の案件 `261206-rename-watercooler` も、同じ判断で、Windows の実機の確認をこの項目へ引き継ぎました。
- **継続作業での経緯と対処**: 継続案件 `261208-remaining-backlog` (全体管理文書 `../current/261208-remaining-backlog-overview.md`、検討 ID `remaining-backlog`) で、2026-12-08 に検討を開始しました。状態は「検討中」です。 Windows の側の作業は、Windows の側のエージェント (watercooler-sub-Win) が行います。 合意した方針 (2026-12-08、継続案件の簡易 ADR の LADR-004): 信頼の画面の起動の指定、名前を変えたサーバーの 6 つの CLI への登録とシナリオ 1 から 6 と CLI の方式、自己試験の全件を、Windows の実機で確かめます。空の旧名の保存場所は取り除き、確認で CLI の設定に加わる記録は許容します。 最終仕様 `../current/261208-remaining-backlog-design.md` を作成し、承認を受けました (2026-12-08)。状態は「対応中」です。
- **対処の結果 (2026-12-08)**: Windows 11 (x64) の実機で、自己試験 (84 件中 82 件が通過し、2 件は省略)、agy の信頼の指定、6 つの CLI の登録とシナリオ 1 から 6、CLI の方式の保存場所を確かめ、すべて合格しました。Codex の信頼の指定は、パスを JSON の基本文字列で書いた形が `codex.cmd` を通る間に崩れ、Codex が起動しませんでした。継続案件の Q-035 の A で、TOML のリテラル文字列に直し (コミット c06ac5d)、Windows と WSL の実機で効くことを確かめました。指定がない場合に、Windows の Codex 0.174.0 で基盤が「Trust this folder?」に応答しない件は、継続案件の残課題一覧 `../current/261208-remaining-backlog-backlog.md` の BL-068 へ転記しました。記録は `../current/261208-remaining-backlog-validation.md` の 3 章です。状態は「解消」です。

### 影響範囲とリスク

- **影響対象**: Windows で基盤を動かす場合の、Codex (Git のリポジトリを作業フォルダーにする場合) と agy の対話の画面。
- **放置した場合のリスク**: 指定が効かない場合は、信頼の画面に基盤が応答し、利用者の設定に記録が残ります (許容)。画面に応答できない場合は、準備済みと判定できず、時間切れになります。

### 推奨される対応策

- **恒久対応案**: Windows 11 で、Codex を Git のリポジトリで、agy を信頼されていないフォルダーで起動し、画面の有無と、各 CLI の設定ファイルの差分を確認します。あわせて、`go build` した Windows 向けの実行ファイルで、6 つの CLI の登録と基盤のシナリオ 1 から 6、CLI の方式 (`connection add`) を確かめます。効かない場合は、引用符とパスの書き方を調べます。
- **参考情報**: 最終仕様 `261206-codex-trust-design.md`。

## BL-065 この案件の変更の、GitHub Actions の CI の結果の未確認

### 概要と問題点

- **現状の事象**: この案件の変更 (`scripts/interactive/` の定義と自己試験、`docs/ja/interactive-verification.md`) は、WSL の自己試験 (84 件) と Go の `go vet`、`go test` で通りましたが、コミットとプッシュをしていないため、GitHub Actions の CI (`ubuntu-latest`、`windows-latest`、`macos-latest`) の結果を確かめていません。`docs/ja/interactive-verification.md` の自己試験の行は、CI の結果を書いていません。
- **本来あるべき姿**: プッシュの後の CI が 3 つの OS で通り、文書の自己試験の行に結果が反映されています。

### 経緯と見送り理由

- **摘出契機**: 最終仕様の 6 章 (受入条件) の確認で、CI を方法に含めないことを決めた際。
- **今回の見送り理由**: コミットとプッシュは、利用者の指示があった場合だけ行います。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の自己試験を実行するジョブ。
- **放置した場合のリスク**: Windows や macOS だけで起きる自己試験の失敗 (パスの書き方の試験など) に気付けません。

### 推奨される対応策

- **恒久対応案**: 利用者の指示でコミットとプッシュをした後、`gh run list` と `gh run view` で CI の結果を確かめ、通った場合は、文書の検証済みの範囲に CI の結果を反映します。
- **参考情報**: 最終仕様 `261206-codex-trust-design.md` の 6 章。
- **対処の結果**: `main` へのプッシュ (コミット `a88b88c`) の後の CI で、`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`build` がすべて成功しました。`docs/ja/interactive-verification.md` の自己試験の行に、CI の通過を書きました。
