package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	// OAuth App credentials (for 'tlack login' command)
	ClientID     string `yaml:"client_id,omitempty"`
	ClientSecret string `yaml:"client_secret,omitempty"`
	RedirectURI  string `yaml:"redirect_uri,omitempty"`

	// User token - can be set manually or via 'tlack login'
	UserToken string `yaml:"user_token"`
	UserID    string `yaml:"user_id,omitempty"`
	TeamName  string `yaml:"team_name,omitempty"`
	TeamID    string `yaml:"team_id,omitempty"`

	// Optional: App-Level Token for Socket Mode (real-time updates)
	AppLevelToken string `yaml:"app_level_token,omitempty"`

	// Optional: Default channel for log posting (used by 'tlack post')
	LogChannel string `yaml:"log_channel,omitempty"`
}

func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".config", "tlack", "config.yaml"), nil
}

func Load() (*Config, error) {
	path, err := DefaultConfigPath()
	if err != nil {
		return nil, err
	}
	return LoadFromPath(path)
}

func LoadFromPath(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file not found at %s. Run 'tlack --init' to create it", path)
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Save() error {
	path, err := DefaultConfigPath()
	if err != nil {
		return err
	}
	return c.SaveToPath(path)
}

func (c *Config) SaveToPath(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (c *Config) IsLoggedIn() bool {
	return c.UserToken != ""
}

func (c *Config) HasOAuthCredentials() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

func (c *Config) Validate() error {
	if !c.HasOAuthCredentials() {
		return fmt.Errorf("client_id and client_secret are required. Please edit your config file")
	}
	return nil
}

func CreateDefaultConfig() error {
	path, err := DefaultConfigPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("config file already exists at %s", path)
	}

	defaultConfig := `# tlack Configuration
# Create a Slack App at https://api.slack.com/apps

# ============================================================
# OPTION 1: Manual Token Setup (Recommended - Simpler)
# ============================================================
# 1. Create a Slack App at https://api.slack.com/apps
# 2. Go to "OAuth & Permissions" and add User Token Scopes:
#    channels:history, channels:read, chat:write,
#    groups:history, groups:read, im:history, im:read, im:write,
#    mpim:history, mpim:read, users:read, search:read
# 3. Click "Install to Workspace"
# 4. Copy the "User OAuth Token" (xoxp-...) and paste below:

user_token: ""

# ============================================================
# OPTION 2: OAuth Login (requires HTTPS callback)
# ============================================================
# If you want to use 'tlack login' command:
# 1. Set up ngrok: ngrok http 8080
# 2. Add the ngrok HTTPS URL to Slack App's Redirect URLs
# 3. Fill in the credentials below:

# client_id: ""
# client_secret: ""
# redirect_uri: ""  # e.g., https://xxxx.ngrok.io/callback

# ============================================================
# Optional Settings
# ============================================================

# App-Level Token for real-time updates via Socket Mode
# Create at: Your App > Basic Information > App-Level Tokens
# Requires 'connections:write' scope
# app_level_token: ""

# Default channel for 'tlack post' command (Claude Code Hooks integration)
# Use channel ID (e.g., C1234567890) for best reliability
# log_channel: ""
`
	if err := os.WriteFile(path, []byte(defaultConfig), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
