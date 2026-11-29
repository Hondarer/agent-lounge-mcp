<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-11-29 21:24:00 JST
最終更新エージェント: codex
稼働 OS: Linux (WSL)
上流文書: `../past/261129-wsl-backlog-overview.md`、`../past/261129-wsl-backlog-validation.md`、`261125-backlog-followup-backlog.md`
関連記録: `../past/261129-wsl-backlog-discussion.md`、`../past/261129-wsl-backlog-lightadr.md`、`../past/261129-wsl-backlog-design.md`
再開手順: 元課題 ID とこの記録の結果を保ち、次の作業では対象と条件を agree-before-implement で定めてください。利用者の承認なしに、外部送信・Windows 実機操作・未合意の機能実装へ進まないでください。
-->

# 261129 WSL の残課題整理 残課題一覧

## 整理状態

今回承認された WSL 作業を実施し、未解消・未検証の残件を元の課題 ID で引き継ぎました。BL-035 (10)、BL-050 の Grok WSL 項目は検証済みです。BL-040 は確認済みですが不具合が残っています。Kiro CLI 3.7.1 は WSL で K-01〜K-12 を評価しました。Windows ネイティブと WSL 以外の Linux での Kiro 評価は未検証です。

## 残課題一覧

| 課題 ID | 残っている作業 | 状態と完了条件 |
|---|---|---|
| BL-013 | 英語の文書の作成 (`docs/en/`、両 README、GitHub の概要) | 未着手。元 backlog の既存方針と同じ全量翻訳・同時保守を、独立案件で改めて扱う |
| BL-028 | Windows の側で起動したサーバーへ WSL から接続 | 未検証。Windows ネイティブでサーバーを起動し、ファイアウォール許可を含め実機接続を確認 |
| BL-030 | 物理的に別のマシンから接続 | 未検証。別マシンとネットワークを用意し、直接または HTTPS リバースプロキシ経由の接続を確認 |
| BL-031 | トークン運用の権限区分と接続元制限 | 一部対応。未対応の認可・制限項目と対象操作を要求整理し、利用者と脅威モデルを合意 |
| BL-035 (1) | Copilot CLI 以外の許可画面 | 未検証。画面を出す設定を安全な評価環境で用意し、CLI ごとの許可画面を観測してから定義と自己試験を追加 |
| BL-035 (3) | 遅延折り返し、代替画面カーソル、幅の広い文字の部分上書き | 合成出力で差を確認済み、実機判定への影響は未確認。実機で誤判定につながるケースを示した場合に修正し、回帰試験を追加 |
| BL-035 (7) | シナリオ 6 のトークン走査先 | 未完了。走査範囲を広げる必要性と対象の保存先を決め、秘密を出力せず確認できる方法を設計 |
| BL-035 (9) | WSL 以外の Linux | 未検証。実機 OS・CPU・libc・CLI・Python を記録して基盤と CLI を実行 |
| BL-035 (13) | Windows Copilot CLI のシナリオ 5 で画面の会話部分が欠けた事象 | 未解決。Windows で再発した場合は端末の生出力と再現条件を保存して原因を特定 |
| BL-035 | 実機 CLI で時間切れ時にプロセスツリーが終了するか | 未検証。WSL の実機 CLI で時間切れを起こし、子プロセスが残らないことを確認。Windows の終了処理は別扱い |
| BL-035 (17) | 同じコマンドの許可画面が連続した場合の実機挙動 | 未検証。連続許可場面を実際に記録し、既存の再応答条件と結果を照合 |
| BL-036 | MCP protocol 2026-07-28 への対応 | SDK の正式対応を待つ。正式版で状態を持たない HTTP 受け口の参加識別を設計し、既存クライアントとの互換性を検証 |
| BL-040 | agy の idle 閉鎖・サーバー再起動後の最初の指示 | agy 1.5.19 の WSL 試験では各場面 3/3 回、最初の指示でツールを呼ばず、2 回目は各 3/3 回で再参加・受信。未解消。新しい agy 版で WSL と Windows の同じ場面を再確認し、必要なら利用者の承認後に開発元へ報告 |
| BL-050 | Grok の Windows での日本語名正規化と PowerShell branch 申告 | Grok 1.0.92 は WSL の案内全文・shared・ルームを検証済み。Windows は未検証。Windows ネイティブで名前と branch の項目を実行 |
| BL-051 | Windows Codex の Store 版 PowerShell サンドボックス問題 | 原因と回避は文書化済み。未送信の開発元報告と、インストーラー版 PowerShell 7・System32 の hostname の追加実機確認が残る |
| BL-052 | Codex の起動時更新確認を抑制する設定 | Codex に新しい正式版があり更新案内が出る条件で、基盤が CLI の版を変えず案内を抑止するか確認 |
| Kiro CLI Windows | Windows 11 / PowerShell で K-01〜K-12 と基盤シナリオを評価 | 未検証。対応版、ログイン、Python/pywinpty、Windows 向けサーバーを確認し、WSL の記録と分けて実機評価 |
| Kiro CLI native Linux | WSL 以外の Linux で K-01〜K-12 と基盤シナリオを評価 | 未検証。ディストリビューション、CPU、glibc/musl、CLI 版、ログインを記録して実機評価 |

BL-035 (10) は Claude Code 2.1.332 で、通常の一時フォルダーと `CLAUDE_CODE_TMPDIR/claude-UID` の両方に置いた `CLAUDE.md` を読んだため、この backlog の対象外です。Grok 1.0.92 の WSL 案内全文・shared・ルームも確認済みです。

Kiro WSL 評価は V3、選択モデル `auto`、実モデル名未特定、`--trust-all-tools` を用いた条件付きの結果です。K-10 では古いトークンによる参加拒否を確認しましたが、Kiro の OAuth 動的クライアント登録は HTTP 404 となりました。これは agent-lounge の OAuth 実装の評価や合格を意味しません。

## 参照

- 今回の確認結果: [validation](../past/261129-wsl-backlog-validation.md)
- 今回の前提・決定: [overview](../past/261129-wsl-backlog-overview.md)、[discussion](../past/261129-wsl-backlog-discussion.md)、[light ADR](../past/261129-wsl-backlog-lightadr.md)、[承認済み design](../past/261129-wsl-backlog-design.md)
- 元の全課題: [261125 backlog](261125-backlog-followup-backlog.md)

