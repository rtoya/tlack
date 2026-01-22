# Slack App 設定ガイド

tlackを使用するためのSlack App作成手順です。

## クイックセットアップ（推奨）

`tlack init` コマンドを実行すると、ワンクリックでSlack Appを作成できるリンクが表示されます：

```bash
tlack init
```

表示されるリンクをクリックすると、必要な設定が事前入力された状態でSlack Appを作成できます。

## 手動セットアップ

### 認証方式

| 方式 | 説明 | 推奨 |
|------|------|------|
| 手動トークン | 設定ファイルにトークンを直接記入 | 個人利用向け |
| OAuth | `tlack login`でブラウザ認証 | チーム配布向け |

### Step 1: Slack Appを作成

**方法A: ワンクリック作成（推奨）**

`tlack init` で表示されるリンクをクリックしてください。必要なスコープが自動設定されます。

**方法B: 手動作成**

1. [Slack API](https://api.slack.com/apps) にアクセス
2. **「Create New App」** をクリック
3. **「From scratch」** を選択
4. 以下を入力:
   - **App Name**: `tlack`（任意の名前）
   - **Pick a workspace**: 使用するワークスペースを選択
5. **「Create App」** をクリック

### Step 2: OAuth スコープを設定（手動作成の場合のみ）

ワンクリック作成を使用した場合、この手順はスキップできます。

1. 左メニューから **「OAuth & Permissions」** を選択
2. **「Scopes」** セクションまでスクロール
3. **「User Token Scopes」** の **「Add an OAuth Scope」** をクリック
4. 以下のスコープを追加:

| スコープ | 用途 | 必須 |
|---------|------|------|
| `channels:read` | チャンネル一覧の取得、チャンネル名からIDへの解決 | Yes |
| `chat:write` | メッセージの投稿 | Yes |

### Step 3: Redirect URLを設定（OAuth認証を使用する場合）

1. **「OAuth & Permissions」** ページの上部にある **「Redirect URLs」** セクション
2. **「Add New Redirect URL」** をクリック
3. 以下を入力:
   ```
   http://localhost/callback
   ```
4. **「Add」** → **「Save URLs」** をクリック

### Step 4: ワークスペースにインストール

1. **「OAuth & Permissions」** ページの上部にある **「Install to Workspace」** をクリック
2. 権限を確認し、**「許可する」** をクリック
3. インストール完了後、**「User OAuth Token」** が表示されます（`xoxp-`で始まる文字列）

### Step 5: 認証情報を取得

#### 手動トークンを使用する場合（推奨）

1. **「OAuth & Permissions」** ページから **「User OAuth Token」** をコピー

#### OAuth認証を使用する場合

1. 左メニューから **「Basic Information」** を選択
2. **「App Credentials」** セクションから以下を取得:
   - **Client ID**
   - **Client Secret**

## tlackの設定

### 設定ファイルの作成

```bash
tlack init
```

### 設定ファイルの編集

`~/.config/tlack/config.yaml` を編集:

#### OAuth認証を使用する場合

```yaml
# Slack App認証情報
client_id: "1234567890.1234567890123"
client_secret: "abcdef1234567890abcdef1234567890"

# Claude Code連携用（オプション）
log_channel: "#claude-logs"
```

設定後、ログインを実行:

```bash
tlack login
```

ブラウザでSlack認証後、リダイレクト先のURLに含まれる `code` パラメータをコピーし、ターミナルに入力してください。

#### 手動トークンを使用する場合

```yaml
# User OAuth Token
user_token: "xoxp-1234567890-1234567890-1234567890-abcdef1234567890abcdef1234567890"

# Claude Code連携用（オプション）
log_channel: "#claude-logs"
```

## チーム配布の場合

### 管理者の作業

1. 上記手順でSlack Appを作成
2. 以下の情報をチームメンバーに共有:
   - Client ID
   - Client Secret
   - 設定手順

### メンバーの作業

1. tlackバイナリをインストール
2. `tlack init` で設定ファイルを作成
3. 共有された認証情報を設定ファイルに記入
4. `tlack login` で認証

## トラブルシューティング

### 「missing_scope」エラー

必要なスコープが不足しています。Slack Appの設定で該当スコープを追加し、ワークスペースに再インストールしてください。

### 「invalid_redirect_uri」エラー

Redirect URLが設定と一致していません。Slack Appの **「OAuth & Permissions」** で `http://localhost/callback` が登録されているか確認してください。

### 「channel_not_found」エラー

- チャンネル名が正しいか確認
- Botがチャンネルに参加しているか確認
- プライベートチャンネルの場合、`groups:read` スコープが必要

### トークンの再取得

トークンが無効になった場合:

1. Slack Appの **「OAuth & Permissions」** ページへ
2. **「Reinstall to Workspace」** をクリック
3. 新しいトークンを設定ファイルに反映（または `tlack login` を再実行）

## セキュリティ上の注意

- **Client Secret** と **User OAuth Token** は機密情報です
- これらをGitリポジトリにコミットしないでください
- 設定ファイルのパーミッションを適切に設定してください:
  ```bash
  chmod 600 ~/.config/tlack/config.yaml
  ```
