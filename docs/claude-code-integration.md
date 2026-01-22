# Claude Code 連携ガイド

tlackとClaude Codeを連携し、セッション情報をSlackに自動投稿する方法を説明します。

## 概要

Claude Codeの**hooks機能**を使用して、以下のイベントをSlackに投稿できます:

| イベント | 説明 | デフォルト |
|---------|------|-----------|
| `SessionStart` | セッション開始 | 投稿する |
| `SessionEnd` | セッション終了 | 投稿する |
| `UserPromptSubmit` | ユーザーの入力 | 投稿する |
| `Stop` | Claudeの応答完了 | 投稿する |
| `PostToolUse` | ツール使用（Bash, Read等） | 投稿しない |

## 前提条件

1. tlackがインストール済み
2. Slack認証が完了している（`tlack status`で確認）
3. 投稿先チャンネルが設定されている

## 設定手順

### Step 1: tlackの設定

`~/.config/tlack/config.yaml` に投稿先チャンネルを設定:

```yaml
user_token: "xoxp-..."
log_channel: "#claude-logs"  # 投稿先チャンネル
```

### Step 2: Claude Code hooksの設定

`~/.claude/settings.json` を編集（または作成）:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

### Step 3: 動作確認

Claude Codeを起動し、何か質問してみてください。設定したSlackチャンネルにメッセージが投稿されれば成功です。

## 投稿内容のカスタマイズ

### ツール使用も投稿する場合

`PostToolUse`イベントを追加し、`--verbose`フラグを付けます:

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json --verbose",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

### 特定のツールのみ投稿する場合

`matcher`でツール名を指定:

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json --verbose",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

## Slack投稿の形式

### スレッド構造

セッションごとにSlackスレッドが作成されます:

```
[親メッセージ] Claude Code Session Started
              Session: abc12345 | Source: startup
              Directory: /path/to/project
  └─ [返信] User
            コードをリファクタリングしてください
  └─ [返信] Claude
            リファクタリングを行いました。主な変更点は...
  └─ [返信] Session Ended (exit)
```

### 投稿例

**セッション開始:**
```
*Claude Code Session Started*
Session: `abc12345` | Source: startup
Directory: `/Users/you/project`
```

**ユーザー入力:**
```
*User*
このファイルのバグを修正してください
```

**Claude応答:**
```
*Claude*
バグを修正しました。問題は〇〇でした...
```

**ツール使用（--verbose時）:**
```
:terminal: *Bash*
> `npm test`
Status: ok
```

## 設定オプション

### postコマンドのフラグ

| フラグ | 説明 |
|-------|------|
| `--json` | Claude Code hookからのJSON入力を処理 |
| `--verbose` | ツール使用（PostToolUse）も投稿 |
| `--channel` | 投稿先チャンネルを指定（config.yamlの`log_channel`より優先） |

### 完全な設定例

```json
{
  "$schema": "https://json.schemastore.org/claude-code-settings.json",
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "tlack post --json",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

## トラブルシューティング

### 投稿されない

1. **tlackの認証確認**
   ```bash
   tlack status
   ```

2. **チャンネル設定確認**
   ```bash
   cat ~/.config/tlack/config.yaml | grep log_channel
   ```

3. **手動テスト**
   ```bash
   tlack post --channel "#your-channel" --message "test"
   ```

### エラーが発生する

1. **hookのログを確認**
   Claude Codeのターミナル出力にエラーが表示されます

2. **タイムアウト**
   `timeout`の値を増やしてみてください（デフォルト: 10秒）

### 投稿が重複する

設定ファイルに同じhookが複数登録されていないか確認してください。

## セッション管理

tlackはセッションIDとSlackスレッドの対応を `~/.config/tlack/sessions.json` に保存します。

セッションがクリーンに終了しなかった場合、このファイルを削除してリセットできます:

```bash
rm ~/.config/tlack/sessions.json
```

## プライバシーに関する注意

- ユーザーの入力内容がSlackに投稿されます
- 機密情報を含む作業時は、一時的にhooksを無効化することを検討してください
- `~/.claude/settings.json`のhooksセクションをコメントアウトまたは削除で無効化できます
