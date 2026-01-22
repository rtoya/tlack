package manifest

import (
	"net/url"
	"strings"
)

// SlackAppManifest returns the YAML manifest for creating a tlack Slack App
const SlackAppManifest = `display_information:
  name: tlack
  description: CLI tool for posting to Slack with Claude Code integration
oauth_config:
  redirect_urls:
    - http://localhost/callback
  scopes:
    user:
      - channels:read
      - chat:write
settings:
  org_deploy_enabled: false
  socket_mode_enabled: false
  token_rotation_enabled: false`

// CreateAppURL returns the Slack App creation URL with the manifest pre-filled
func CreateAppURL() string {
	baseURL := "https://api.slack.com/apps"
	params := url.Values{}
	params.Set("new_app", "1")
	params.Set("manifest_yaml", SlackAppManifest)
	return baseURL + "?" + params.Encode()
}

// ShortCreateAppURL returns a shorter URL (manifest is still included but URL is cleaner for display)
func ShortCreateAppURL() string {
	return CreateAppURL()
}

// RequiredScopes returns the list of required OAuth scopes
func RequiredScopes() []string {
	return []string{
		"channels:read",
		"chat:write",
	}
}

// ScopesDescription returns a formatted string of required scopes with descriptions
func ScopesDescription() string {
	var sb strings.Builder
	sb.WriteString("Required scopes:\n")
	sb.WriteString("  - channels:read  : Read channel list and resolve names to IDs\n")
	sb.WriteString("  - chat:write     : Post messages to channels")
	return sb.String()
}
