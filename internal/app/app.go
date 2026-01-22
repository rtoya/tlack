package app

import (
	"fmt"

	"github.com/ryotoya/tlack/internal/auth"
	"github.com/ryotoya/tlack/internal/config"
)

// Login performs OAuth login flow
func Login(cfg *config.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	oauthCfg := auth.OAuthConfig{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURI:  cfg.RedirectURI, // Can be empty, oauth.go uses default
	}

	result, err := auth.StartOAuthFlow(oauthCfg)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	// Save tokens to config
	cfg.UserToken = result.UserToken
	cfg.UserID = result.UserID
	cfg.TeamName = result.TeamName
	cfg.TeamID = result.TeamID

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\nLogin successful!\n")
	fmt.Printf("Team: %s\n", result.TeamName)
	fmt.Printf("User ID: %s\n", result.UserID)

	return nil
}

// Logout clears user credentials
func Logout(cfg *config.Config) error {
	cfg.UserToken = ""
	cfg.UserID = ""
	cfg.TeamName = ""
	cfg.TeamID = ""

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("Logged out successfully.")
	return nil
}

// Status shows current login status
func Status(cfg *config.Config) {
	if cfg.IsLoggedIn() {
		if cfg.TeamName != "" {
			fmt.Printf("Logged in to: %s\n", cfg.TeamName)
		} else {
			fmt.Println("Logged in (manual token)")
		}
		if cfg.UserID != "" {
			fmt.Printf("User ID: %s\n", cfg.UserID)
		}
		if cfg.TeamID != "" {
			fmt.Printf("Team ID: %s\n", cfg.TeamID)
		}
	} else {
		fmt.Println("Not logged in.")
		fmt.Println("Set user_token in config or run 'tlack login'")
	}
}
