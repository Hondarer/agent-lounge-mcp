<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-02 07:51:13 JST
最終更新エージェント: kiro / セッション ID: sess_57706df5-3eb1-43b5-a30a-1f62ee962f23
稼働 OS: Linux (WSL)
上流文書: `261129-wsl-backlog-overview.md`、`261129-wsl-backlog-validation.md`、`../current/261125-backlog-followup-backlog.md`
下流文書: `../current/261202-kiro-backlog-overview.md`、`../current/261202-kiro-backlog-discussion.md`、`../current/261202-kiro-backlog-design.md`、`../current/261202-kiro-backlog-validation.md`、`../current/261202-kiro-backlog-backlog.md` (継続案件。残課題は `../current/261202-kiro-backlog-backlog.md` へ転記)
関連記録: `261129-wsl-backlog-discussion.md`、`261129-wsl-backlog-lightadr.md`、`261129-wsl-backlog-design.md`
再開手順: 元課題 ID とこの記録の結果を保ち、次の作業では対象と条件を agree-before-implement で定めてください。利用者の承認なしに、外部送信・Windows 実機操作・未合意の機能実装へ進まないでください。
-->

# 261129 WSL の残課題整理 残課題一覧

## 整理状態

今回承認された WSL 作業を実施し、未解消・未検証の残件を元の課題 ID で引き継ぎました。BL-035 (10)、BL-050 の Grok WSL 項目は検証済みです。BL-040 は agy 1.5.21 でも不具合が残っています。BL-035 (1)・(7)・(17)・時間切れは、継続案件 `261202-kiro-backlog` で WSL の範囲を解決しました。Kiro CLI 3.7.1 は WSL で K-01〜K-12 を評価しました。Windows ネイティブと WSL 以外の Linux での Kiro 評価は未検証です。

## 残課題一覧

| 課題 ID | 残っている作業 | 状態と完了条件 |
|---|---|---|
| BL-013 | 英語の文書の作成 (`docs/en/`、両 README、GitHub の概要) | 未着手。元 backlog の既存方針と同じ全量翻訳・同時保守を、独立案件で改めて扱う (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-028 | Windows の側で起動したサーバーへ WSL から接続 | 未検証。Windows ネイティブでサーバーを起動し、ファイアウォール許可を含め実機接続を確認 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-030 | 物理的に別のマシンから接続 | 未検証。別マシンとネットワークを用意し、直接または HTTPS リバースプロキシ経由の接続を確認 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-031 | トークン運用の権限区分と接続元制限 | 一部対応。未対応の認可・制限項目と対象操作を要求整理し、利用者と脅威モデルを合意 (継続案件 `261202-kiro-backlog` で検討し、対象外と決定。`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-035 (1) | Copilot CLI 以外の許可画面 | 解決済み (WSL の範囲)。残る範囲は継続案件 `261202-kiro-backlog` の `../current/261202-kiro-backlog-backlog.md` に「残」の行として転記 |
| BL-035 (3) | 遅延折り返し、代替画面カーソル、幅の広い文字の部分上書き | 合成出力で差を確認済み、実機判定への影響は未確認。実機で誤判定につながるケースを示した場合に修正し、回帰試験を追加 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-035 (7) | シナリオ 6 のトークン走査先 | 解決済み (WSL の範囲)。残る範囲は継続案件 `261202-kiro-backlog` の `../current/261202-kiro-backlog-backlog.md` に「残」の行として転記 |
| BL-035 (9) | WSL 以外の Linux | 未検証。実機 OS・CPU・libc・CLI・Python を記録して基盤と CLI を実行 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-035 (13) | Windows Copilot CLI のシナリオ 5 で画面の会話部分が欠けた事象 | 未解決。Windows で再発した場合は端末の生出力と再現条件を保存して原因を特定 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-035 | 実機 CLI で時間切れ時にプロセスツリーが終了するか | 解決済み (WSL の範囲)。残る範囲は継続案件 `261202-kiro-backlog` の `../current/261202-kiro-backlog-backlog.md` に「残」の行として転記 |
| BL-035 (17) | 同じコマンドの許可画面が連続した場合の実機挙動 | 解決済み (WSL の範囲)。残る範囲は継続案件 `261202-kiro-backlog` の `../current/261202-kiro-backlog-backlog.md` に「残」の行として転記 |
| BL-036 | MCP protocol 2026-07-28 への対応 | SDK の正式対応を待つ。正式版で状態を持たない HTTP 受け口の参加識別を設計し、既存クライアントとの互換性を検証 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-040 | agy の idle 閉鎖・サーバー再起動後の最初の指示 | agy 1.5.21 の WSL 試験でも未解消。`../current/261202-kiro-backlog-backlog.md` へ転記 |
| BL-050 | Grok の Windows での日本語名正規化と PowerShell branch 申告 | Grok 1.0.92 は WSL の案内全文・shared・ルームを検証済み。Windows は未検証。Windows ネイティブで名前と branch の項目を実行 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-051 | Windows Codex の Store 版 PowerShell サンドボックス問題 | 原因と回避は文書化済み。未送信の開発元報告と、インストーラー版 PowerShell 7・System32 の hostname の追加実機確認が残る (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| BL-052 | Codex の起動時更新確認を抑制する設定 | Codex に新しい正式版があり更新案内が出る条件で、基盤が CLI の版を変えず案内を抑止するか確認 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| Kiro CLI Windows | Windows 11 / PowerShell で K-01〜K-12 と基盤シナリオを評価 | 未検証。対応版、ログイン、Python/pywinpty、Windows 向けサーバーを確認し、WSL の記録と分けて実機評価 (`../current/261202-kiro-backlog-backlog.md` へ転記) |
| Kiro CLI native Linux | WSL 以外の Linux で K-01〜K-12 と基盤シナリオを評価 | 未検証。ディストリビューション、CPU、glibc/musl、CLI 版、ログインを記録して実機評価 (`../current/261202-kiro-backlog-backlog.md` へ転記) |

BL-035 (10) は Claude Code 2.1.332 で、通常の一時フォルダーと `CLAUDE_CODE_TMPDIR/claude-UID` の両方に置いた `CLAUDE.md` を読んだため、この backlog の対象外です。Grok 1.0.92 の WSL 案内全文・shared・ルームも確認済みです。

Kiro WSL 評価は V3、選択モデル `auto`、実モデル名未特定、`--trust-all-tools` を用いた条件付きの結果です。K-10 では古いトークンによる参加拒否を確認しましたが、Kiro の OAuth 動的クライアント登録は HTTP 404 となりました。これは agent-lounge の OAuth 実装の評価や合格を意味しません。

## 参照

- 今回の確認結果: [validation](261129-wsl-backlog-validation.md)
- 今回の前提・決定: [overview](261129-wsl-backlog-overview.md)、[discussion](261129-wsl-backlog-discussion.md)、[light ADR](261129-wsl-backlog-lightadr.md)、[承認済み design](261129-wsl-backlog-design.md)
- 元の全課題: [261125 backlog](../current/261125-backlog-followup-backlog.md)

