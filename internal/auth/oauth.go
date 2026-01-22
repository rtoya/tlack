package auth

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	slackAuthorizeURL = "https://slack.com/oauth/v2/authorize"
	slackTokenURL     = "https://slack.com/api/oauth.v2.access"
)

// User scopes needed for the CLI client
var UserScopes = []string{
	"channels:read",
	"chat:write",
}

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type TokenResponse struct {
	OK          bool   `json:"ok"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	BotUserID   string `json:"bot_user_id"`
	AppID       string `json:"app_id"`
	Team        struct {
		Name string `json:"name"`
		ID   string `json:"id"`
	} `json:"team"`
	AuthedUser struct {
		ID          string `json:"id"`
		Scope       string `json:"scope"`
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	} `json:"authed_user"`
	Error string `json:"error"`
}

type OAuthResult struct {
	UserToken string
	UserID    string
	TeamName  string
	TeamID    string
	Scopes    string
}

func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func StartOAuthFlow(cfg OAuthConfig) (*OAuthResult, error) {
	// If redirect_uri is set, use server mode (for ngrok)
	if cfg.RedirectURI != "" {
		return startServerFlow(cfg)
	}
	// Otherwise, use manual code entry mode
	return startManualFlow(cfg)
}

// startServerFlow starts a local server to receive the OAuth callback
func startServerFlow(cfg OAuthConfig) (*OAuthResult, error) {
	state, err := generateState()
	if err != nil {
		return nil, fmt.Errorf("failed to generate state: %w", err)
	}

	// Parse redirect URI to get port
	parsedURL, err := url.Parse(cfg.RedirectURI)
	if err != nil {
		return nil, fmt.Errorf("invalid redirect_uri: %w", err)
	}

	listenPort := 8080
	if parsedURL.Port() != "" {
		fmt.Sscanf(parsedURL.Port(), "%d", &listenPort)
	}

	// Start local server
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", listenPort))
	if err != nil {
		return nil, fmt.Errorf("failed to start local server on port %d: %w", listenPort, err)
	}

	// Build authorization URL
	authURL := buildAuthURL(cfg.ClientID, cfg.RedirectURI, state)

	resultCh := make(chan *OAuthResult, 1)
	errCh := make(chan error, 1)

	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/callback" {
				http.NotFound(w, r)
				return
			}

			if r.URL.Query().Get("state") != state {
				errCh <- fmt.Errorf("invalid state parameter")
				http.Error(w, "Invalid state", http.StatusBadRequest)
				return
			}

			if errParam := r.URL.Query().Get("error"); errParam != "" {
				errCh <- fmt.Errorf("OAuth error: %s", errParam)
				http.Error(w, "OAuth error: "+errParam, http.StatusBadRequest)
				return
			}

			code := r.URL.Query().Get("code")
			if code == "" {
				errCh <- fmt.Errorf("no authorization code received")
				http.Error(w, "No code received", http.StatusBadRequest)
				return
			}

			result, err := exchangeCodeForToken(cfg, code, cfg.RedirectURI)
			if err != nil {
				errCh <- err
				http.Error(w, "Token exchange failed", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>tlack - Login Success</title></head>
<body style="font-family: sans-serif; display: flex; justify-content: center; align-items: center; height: 100vh; margin: 0; background: #1a1a1a; color: #fff;">
<div style="text-align: center;">
<h1 style="color: #2EB67D;">Login Successful!</h1>
<p>You can close this window and return to the terminal.</p>
<p style="color: #888;">Team: %s</p>
</div>
</body>
</html>`, result.TeamName)

			resultCh <- result
		}),
	}

	go func() {
		if err := server.Serve(listener); err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	fmt.Println("Opening browser for Slack authentication...")
	fmt.Printf("Local server listening on port %d\n", listenPort)
	fmt.Printf("Redirect URI: %s\n", cfg.RedirectURI)
	fmt.Println()
	fmt.Println("If the browser doesn't open, visit:")
	fmt.Println(authURL)
	openBrowser(authURL)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	var result *OAuthResult
	select {
	case result = <-resultCh:
	case err = <-errCh:
		server.Shutdown(context.Background())
		return nil, err
	case <-ctx.Done():
		server.Shutdown(context.Background())
		return nil, fmt.Errorf("authentication timeout")
	}

	server.Shutdown(context.Background())
	return result, nil
}

// startManualFlow prompts user to enter the code manually
func startManualFlow(cfg OAuthConfig) (*OAuthResult, error) {
	redirectURI := "https://localhost/callback"

	authURL := buildAuthURL(cfg.ClientID, redirectURI, "")

	fmt.Println("Opening browser for Slack authentication...")
	fmt.Println()
	fmt.Println("If the browser doesn't open, visit:")
	fmt.Println(authURL)
	fmt.Println()

	openBrowser(authURL)

	fmt.Println("After authorizing, copy the 'code' parameter from the URL.")
	fmt.Println("URL example: http://localhost/callback?code=XXXXXX")
	fmt.Println()
	fmt.Print("Enter the code: ")

	reader := bufio.NewReader(os.Stdin)
	code, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read code: %w", err)
	}
	code = strings.TrimSpace(code)

	if code == "" {
		return nil, fmt.Errorf("no code provided")
	}

	return exchangeCodeForToken(cfg, code, redirectURI)
}

func buildAuthURL(clientID, redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("user_scope", joinScopes(UserScopes))
	if state != "" {
		params.Set("state", state)
	}
	return slackAuthorizeURL + "?" + params.Encode()
}

func joinScopes(scopes []string) string {
	result := ""
	for i, s := range scopes {
		if i > 0 {
			result += ","
		}
		result += s
	}
	return result
}

func exchangeCodeForToken(cfg OAuthConfig, code, redirectURI string) (*OAuthResult, error) {
	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("client_secret", cfg.ClientSecret)
	params.Set("code", code)
	params.Set("redirect_uri", redirectURI)

	resp, err := http.PostForm(slackTokenURL, params)
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	if !tokenResp.OK {
		return nil, fmt.Errorf("token exchange failed: %s", tokenResp.Error)
	}

	return &OAuthResult{
		UserToken: tokenResp.AuthedUser.AccessToken,
		UserID:    tokenResp.AuthedUser.ID,
		TeamName:  tokenResp.Team.Name,
		TeamID:    tokenResp.Team.ID,
		Scopes:    tokenResp.AuthedUser.Scope,
	}, nil
}

func openBrowser(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		return fmt.Errorf("unsupported platform")
	}

	return exec.Command(cmd, args...).Start()
}
