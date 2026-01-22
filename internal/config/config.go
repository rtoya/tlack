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

	defaultConfig := `# tlack Configuration
# Run 'tlack init' to create a Slack App with pre-configured settings.

# User OAuth Token (required)
# Get this from: Slack App > OAuth & Permissions > User OAuth Token
user_token: ""

# Default channel for 'tlack post' (Claude Code integration)
# Use channel ID (e.g., C1234567890) or name (e.g., #claude-logs)
# log_channel: ""

# ============================================================
# OAuth Login (optional, for team distribution)
# ============================================================
# client_id: ""
# client_secret: ""
# redirect_uri: ""  # e.g., https://xxxx.ngrok.io/callback
`
	if err := os.WriteFile(path, []byte(defaultConfig), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
