<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-02 07:51:13 JST
最終更新エージェント: kiro / セッション ID: sess_57706df5-3eb1-43b5-a30a-1f62ee962f23
稼働 OS: Linux (WSL)
上流文書: `261202-kiro-backlog-overview.md`、`261202-kiro-backlog-design.md`、`261202-kiro-backlog-validation.md`、`../past/261129-wsl-backlog-backlog.md` (対策元)
関連記録: `261202-kiro-backlog-discussion.md`、`261202-kiro-backlog-lightadr.md`
再開手順: 元課題 ID とこの記録の結果を保ち、次の作業では対象と条件を agree-before-implement で定めてください。利用者の承認なしに、外部送信・Windows 実機操作・未合意の機能実装へ進まないでください。
-->

# 261202 Kiro で進める残課題 残課題一覧

## 整理状態

案件 `kiro-backlog` で、BL-035 (1)・(7)・(17)・実機 CLI の時間切れ (WSL) を実施し、BL-040 を agy 1.5.21 で再確認しました。BL-035 の 4 件は、WSL の範囲で完了し、残る範囲を「残」の行に分けました。BL-040 は未解消です。それ以外の項目は、対策元 `../past/261129-wsl-backlog-backlog.md` から変更なく転記しました。

## 残課題一覧

| 課題 ID | 残っている作業 | 状態と完了条件 |
|---|---|---|
| BL-013 | 英語の文書の作成 (`docs/en/`、両 README、GitHub の概要) | 未着手。元 backlog の既存方針と同じ全量翻訳・同時保守を、独立案件で改めて扱う |
| BL-028 | Windows の側で起動したサーバーへ WSL から接続 | 未検証。Windows ネイティブでサーバーを起動し、ファイアウォール許可を含め実機接続を確認 |
| BL-030 | 物理的に別のマシンから接続 | 未検証。別マシンとネットワークを用意し、直接または HTTPS リバースプロキシ経由の接続を確認 |
| BL-031 | トークン運用の権限区分と接続元制限 | 一部対応。未対応の認可・制限項目と対象操作を要求整理し、利用者と脅威モデルを合意 (継続案件 `261202-kiro-backlog` で対象外と決定。未着手) |
| BL-035 (3) | 遅延折り返し、代替画面カーソル、幅の広い文字の部分上書き | 合成出力で差を確認済み、実機判定への影響は未確認。実機で誤判定につながるケースを示した場合に修正し、回帰試験を追加 |
| BL-035 (9) | WSL 以外の Linux | 未検証。実機 OS・CPU・libc・CLI・Python を記録して基盤と CLI を実行 |
| BL-035 (13) | Windows Copilot CLI のシナリオ 5 で画面の会話部分が欠けた事象 | 未解決。Windows で再発した場合は端末の生出力と再現条件を保存して原因を特定 |
| BL-036 | MCP protocol 2026-07-28 への対応 | SDK の正式対応を待つ。正式版で状態を持たない HTTP 受け口の参加識別を設計し、既存クライアントとの互換性を検証 |
| BL-040 | agy の idle 閉鎖・サーバー再起動後の最初の指示 | agy 1.5.21 の WSL 試験でも、各場面 3/3 回、最初の指示でツールを呼べず (再初期化は済み)、2 回目の指示は各 3/3 回で再参加・受信。未解消。未実施: Windows の同じ場面の再確認、必要なら利用者の承認後の開発元への報告 |
| BL-050 | Grok の Windows での日本語名正規化と PowerShell branch 申告 | Grok 1.0.92 は WSL の案内全文・shared・ルームを検証済み。Windows は未検証。Windows ネイティブで名前と branch の項目を実行 |
| BL-051 | Windows Codex の Store 版 PowerShell サンドボックス問題 | 原因と回避は文書化済み。未送信の開発元報告と、インストーラー版 PowerShell 7・System32 の hostname の追加実機確認が残る |
| BL-052 | Codex の起動時更新確認を抑制する設定 | Codex に新しい正式版があり更新案内が出る条件で、基盤が CLI の版を変えず案内を抑止するか確認 |
| Kiro CLI Windows | Windows 11 / PowerShell で K-01〜K-12 と基盤シナリオを評価 | 未検証。対応版、ログイン、Python/pywinpty、Windows 向けサーバーを確認し、WSL の記録と分けて実機評価 |
| Kiro CLI native Linux | WSL 以外の Linux で K-01〜K-12 と基盤シナリオを評価 | 未検証。ディストリビューション、CPU、glibc/musl、CLI 版、ログインを記録して実機評価 |
| BL-035 (1) 残 | Claude Code、Codex、Grok、agy の許可画面の、Windows と WSL 以外の Linux での確認 | 未検証。WSL では 4 つの CLI の画面を観測し、応答が完了することを確認済み。Windows 実機または WSL 以外の Linux で、同じ設定の画面を観測 |
| BL-035 (7) 残 | シナリオ 6 の実機でのトークン残りの確認 | 未検証。走査範囲の拡張と自己試験は完了。実機の CLI でシナリオ 6 を実行し、トークンが残るパスを確認。CLI 名を含まないフォルダーに残るトークンは、この範囲では確認できない |
| BL-035 (17) 残 | Copilot CLI の読み取りだけのコマンドの許可画面 | 未検証。連続する許可画面は、作業フォルダーの外のパスを読むコマンドで 1 回確認済み (応答した画面 2)。Copilot CLI 1.0.118 の既定の設定では `hostname`・`uname -n` の画面が出ない。画面が出る条件が見つかった場合に、連続する場面を再確認 |
| BL-035 時間切れ 残 | Windows での、実機 CLI の時間切れとプロセスツリーの終了 | 未検証。WSL では 6 つの CLI の 12 件で、残るプロセスなしを確認済み。Windows の終了処理は別扱い |
| BL-053 | Codex の起動引数で、サーバー未登録のとき `mcp_servers.agent-lounge...default_tools_approval_mode=approve` だけを渡すと起動しない (`invalid transport`) | 新規。基盤はサーバーを登録してから起動するため、通常の実行には影響しない。サーバーを登録せずに Codex を起動する用途が出た場合に、定義の引数の分離を検討 |

## 参照

- 今回の確認結果: `261202-kiro-backlog-validation.md`
- 今回の前提・決定: `261202-kiro-backlog-overview.md`、`261202-kiro-backlog-discussion.md`、`261202-kiro-backlog-lightadr.md`、`261202-kiro-backlog-design.md`
- 対策元: `../past/261129-wsl-backlog-backlog.md`
