# tlack

**t**racking + s**lack** = **tlack**

Slack用のCLIツール。メッセージ投稿機能を提供します。Claude Code連携に対応。

## 機能

- **post**: Slackにメッセージを投稿（Claude Code hooks対応）
- **login/logout**: OAuth認証

## インストール

### Go経由でインストール

```bash
go install github.com/ryotoya/tlack/cmd/tlack@latest
```

### ソースからビルド

```bash
# リポジトリをクローン
git clone https://github.com/ryotoya/tlack.git
cd tlack

# ビルド
go build -o tlack ./cmd/tlack

# PATHの通った場所に配置
# 例: /usr/local/bin, ~/.local/bin, ~/bin など
cp tlack ~/.local/bin/

# 確認
tlack version
```

### バイナリを直接配置

ビルド済みバイナリを受け取った場合:

```bash
# 実行権限を付与
chmod +x tlack

# PATHの通った場所に配置
cp tlack ~/.local/bin/

# または /usr/local/bin（システム全体で使用する場合）
sudo cp tlack /usr/local/bin/
```

## 初期設定

### 1. 設定ファイルの作成

```bash
tlack init
```

設定ファイルが `~/.config/tlack/config.yaml` に作成されます。

### 2. Slack Appの設定

Slack Appを作成し、認証情報を設定ファイルに記入します。

詳細は [Slack App設定ガイド](docs/slack-app-setup.md) を参照してください。

### 3. 認証

**方法A: OAuth認証（推奨）**

```bash
tlack login
```

ブラウザが開き、Slackの認証画面が表示されます。

**方法B: 手動トークン設定**

設定ファイルに直接トークンを記入:

```yaml
user_token: "xoxp-your-token-here"
```

### 4. 動作確認

```bash
tlack status
```

## 使い方

### メッセージ投稿

```bash
# シンプルなメッセージ
tlack post --channel "#general" --message "Hello!"

# チャンネルIDで指定
tlack post --channel C1234567890 --message "Hello!"
```

### Claude Code連携

Claude Codeのhooksと連携し、セッション情報をSlackに投稿できます。

詳細は [Claude Code連携ガイド](docs/claude-code-integration.md) を参照してください。

## コマンド一覧

| コマンド | 説明 |
|---------|------|
| `tlack post` | メッセージを投稿 |
| `tlack login` | OAuth認証 |
| `tlack logout` | 認証情報をクリア |
| `tlack status` | ログイン状態を表示 |
| `tlack init` | 設定ファイルを作成 |
| `tlack version` | バージョンを表示 |
| `tlack help` | ヘルプを表示 |

## 設定ファイル

場所: `~/.config/tlack/config.yaml`

```yaml
# OAuth認証用（tlack login使用時）
client_id: "your-client-id"
client_secret: "your-client-secret"

# 手動設定用（OAuth不使用時）
user_token: "xoxp-your-token"

# Claude Code連携用
log_channel: "#claude-logs"
```

## 必要な権限（Slackスコープ）

| スコープ | 用途 |
|---------|------|
| `channels:read` | チャンネル一覧取得 |
| `chat:write` | メッセージ投稿 |

## ライセンス

MIT
