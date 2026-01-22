package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ryotoya/tlack/internal/config"
	"github.com/ryotoya/tlack/internal/slack"
)

// PostOptions contains options for the post command
type PostOptions struct {
	Channel string
	JSON    bool
	Event   string
	Message string
	Verbose bool // Include tool usage in output
}

// HookInput represents the JSON input from Claude Code hooks
type HookInput struct {
	SessionID      string          `json:"session_id"`
	TranscriptPath string          `json:"transcript_path"`
	Cwd            string          `json:"cwd"`
	HookEventName  string          `json:"hook_event_name"`
	ToolName       string          `json:"tool_name"`
	ToolInput      json.RawMessage `json:"tool_input"`
	ToolResponse   json.RawMessage `json:"tool_response"`
	Prompt         string          `json:"prompt"`
	Source         string          `json:"source"`
	Reason         string          `json:"reason"`
	StopReason     string          `json:"stop_reason"`
}

// TranscriptEntry represents an entry in Claude Code's transcript file
type TranscriptEntry struct {
	Type    string `json:"type"`
	Message struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"message"`
}

// BashToolInput represents Bash tool input
type BashToolInput struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// ToolResponse represents tool execution response
type ToolResponse struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// SessionThreadMap maps session IDs to Slack thread timestamps
type SessionThreadMap struct {
	Sessions map[string]ThreadInfo `json:"sessions"`
}

// ThreadInfo contains thread information for a session
type ThreadInfo struct {
	ChannelID string `json:"channel_id"`
	ThreadTS  string `json:"thread_ts"`
}

// Post sends a message to Slack based on the provided options
func Post(cfg *config.Config, opts PostOptions) error {
	// Determine channel
	channel := opts.Channel
	if channel == "" {
		channel = cfg.LogChannel
	}
	if channel == "" {
		return fmt.Errorf("no channel specified. Use --channel flag or set log_channel in config")
	}

	client := slack.NewClient(cfg.UserToken)
	ctx := context.Background()

	// Resolve channel name to ID if needed
	if strings.HasPrefix(channel, "#") || !strings.HasPrefix(channel, "C") {
		channelName := strings.TrimPrefix(channel, "#")
		resolvedID, err := resolveChannelID(ctx, client, channelName)
		if err != nil {
			return fmt.Errorf("failed to resolve channel '%s': %w", channel, err)
		}
		channel = resolvedID
	}

	// Handle non-JSON inputs (simple message posting)
	if !opts.JSON {
		var message string
		switch {
		case opts.Event != "":
			message = formatEvent(opts.Event)
		case opts.Message != "":
			message = opts.Message
		default:
			return fmt.Errorf("no input provided. Use --json, --event, or --message")
		}
		if message == "" {
			return nil
		}
		_, err := client.SendMessage(ctx, channel, message)
		return err
	}

	// Handle JSON input from Claude Code hooks
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("failed to read stdin: %w", err)
	}

	var input HookInput
	if err := json.Unmarshal(data, &input); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	return postWithThread(ctx, client, channel, input, opts.Verbose)
}

func postWithThread(ctx context.Context, client *slack.Client, channel string, input HookInput, verbose bool) error {
	sessionMap, err := loadSessionMap()
	if err != nil {
		sessionMap = &SessionThreadMap{Sessions: make(map[string]ThreadInfo)}
	}

	switch input.HookEventName {
	case "SessionStart":
		// Create a new thread (parent message)
		message, _ := formatSessionStart(input)
		ts, err := client.SendMessage(ctx, channel, message)
		if err != nil {
			return err
		}
		// Save the thread timestamp
		sessionMap.Sessions[input.SessionID] = ThreadInfo{
			ChannelID: channel,
			ThreadTS:  ts,
		}
		return saveSessionMap(sessionMap)

	case "SessionEnd":
		// Post to thread and cleanup
		threadInfo, exists := sessionMap.Sessions[input.SessionID]
		if !exists {
			// No thread exists, post as standalone message
			message, _ := formatSessionEnd(input)
			_, err := client.SendMessage(ctx, channel, message)
			return err
		}
		message, _ := formatSessionEnd(input)
		err := client.SendThreadMessage(ctx, threadInfo.ChannelID, threadInfo.ThreadTS, message)
		if err != nil {
			return err
		}
		// Remove session from map
		delete(sessionMap.Sessions, input.SessionID)
		return saveSessionMap(sessionMap)

	case "PostToolUse":
		// Skip tool usage unless verbose mode is enabled
		if !verbose {
			return nil
		}
		fallthrough

	default:
		// Post to existing thread or create new one
		threadInfo, exists := sessionMap.Sessions[input.SessionID]

		var message string
		switch input.HookEventName {
		case "PostToolUse":
			message, _ = formatToolUse(input)
		case "UserPromptSubmit":
			message, _ = formatUserPrompt(input)
		case "Stop":
			message, _ = formatStop(input)
		default:
			// Skip unknown events in non-verbose mode
			if !verbose {
				return nil
			}
			message, _ = formatGeneric(input)
		}

		if message == "" {
			return nil
		}

		if exists {
			// Post to existing thread
			return client.SendThreadMessage(ctx, threadInfo.ChannelID, threadInfo.ThreadTS, message)
		}

		// No thread exists yet, create one
		ts, err := client.SendMessage(ctx, channel, fmt.Sprintf("*Claude Code Session* `%s`", shortSessionID(input.SessionID)))
		if err != nil {
			return err
		}
		sessionMap.Sessions[input.SessionID] = ThreadInfo{
			ChannelID: channel,
			ThreadTS:  ts,
		}
		if err := saveSessionMap(sessionMap); err != nil {
			return err
		}
		// Post the actual message to the thread
		return client.SendThreadMessage(ctx, channel, ts, message)
	}
}

func getSessionMapPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "tlack", "sessions.json"), nil
}

func loadSessionMap() (*SessionThreadMap, error) {
	path, err := getSessionMapPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &SessionThreadMap{Sessions: make(map[string]ThreadInfo)}, nil
		}
		return nil, err
	}

	var sessionMap SessionThreadMap
	if err := json.Unmarshal(data, &sessionMap); err != nil {
		return nil, err
	}

	if sessionMap.Sessions == nil {
		sessionMap.Sessions = make(map[string]ThreadInfo)
	}

	return &sessionMap, nil
}

func saveSessionMap(sessionMap *SessionThreadMap) error {
	path, err := getSessionMapPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(sessionMap, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func formatToolUse(input HookInput) (string, error) {
	var sb strings.Builder

	emoji := getToolEmoji(input.ToolName)
	sb.WriteString(fmt.Sprintf("%s *%s*\n", emoji, input.ToolName))

	if input.ToolInput != nil {
		var bashInput BashToolInput
		if err := json.Unmarshal(input.ToolInput, &bashInput); err == nil && bashInput.Command != "" {
			sb.WriteString(fmt.Sprintf("> `%s`\n", truncate(bashInput.Command, 200)))
		}
	}

	if input.ToolResponse != nil {
		var resp ToolResponse
		if err := json.Unmarshal(input.ToolResponse, &resp); err == nil {
			status := "ok"
			if resp.ExitCode != 0 {
				status = fmt.Sprintf("exit %d", resp.ExitCode)
			}
			sb.WriteString(fmt.Sprintf("Status: %s\n", status))

			output := resp.Stdout
			if resp.Stderr != "" {
				output = resp.Stderr
			}
			if output != "" {
				sb.WriteString("```\n")
				sb.WriteString(truncate(output, 500))
				sb.WriteString("\n```")
			}
		}
	}

	return sb.String(), nil
}

func formatUserPrompt(input HookInput) (string, error) {
	var sb strings.Builder
	sb.WriteString("*User*\n")
	sb.WriteString(truncate(input.Prompt, 500))
	return sb.String(), nil
}

func formatSessionStart(input HookInput) (string, error) {
	source := input.Source
	if source == "" {
		source = "startup"
	}
	cwd := input.Cwd
	if cwd == "" {
		cwd = "unknown"
	}
	return fmt.Sprintf("*Claude Code Session Started*\nSession: `%s` | Source: %s\nDirectory: `%s`", shortSessionID(input.SessionID), source, cwd), nil
}

func formatSessionEnd(input HookInput) (string, error) {
	reason := input.Reason
	if reason == "" {
		reason = "exit"
	}
	return fmt.Sprintf("*Session Ended* (%s)", reason), nil
}

func formatStop(input HookInput) (string, error) {
	response := getLastAssistantResponse(input.TranscriptPath)
	if response == "" {
		return "", nil
	}

	var sb strings.Builder
	sb.WriteString("*Claude*\n")
	sb.WriteString(truncate(response, 1500))
	return sb.String(), nil
}

func getLastAssistantResponse(transcriptPath string) string {
	if transcriptPath == "" {
		return ""
	}

	data, err := os.ReadFile(transcriptPath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	var lastResponse string

	for _, line := range lines {
		if line == "" {
			continue
		}
		var entry TranscriptEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if entry.Type == "assistant" {
			for _, content := range entry.Message.Content {
				if content.Type == "text" && content.Text != "" {
					lastResponse = content.Text
				}
			}
		}
	}

	return lastResponse
}

func formatGeneric(input HookInput) (string, error) {
	return fmt.Sprintf("*%s*", input.HookEventName), nil
}

func formatEvent(event string) string {
	switch event {
	case "session_start":
		return "*Session Started*"
	case "session_end":
		return "*Session Ended*"
	default:
		return fmt.Sprintf("*Event: %s*", event)
	}
}

func getToolEmoji(toolName string) string {
	switch toolName {
	case "Bash":
		return ":terminal:"
	case "Read":
		return ":page_facing_up:"
	case "Write":
		return ":pencil2:"
	case "Edit":
		return ":pencil:"
	case "Glob":
		return ":mag:"
	case "Grep":
		return ":mag_right:"
	case "WebFetch":
		return ":globe_with_meridians:"
	case "Task":
		return ":robot_face:"
	default:
		return ":wrench:"
	}
}

func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func shortSessionID(sessionID string) string {
	if len(sessionID) <= 8 {
		return sessionID
	}
	return sessionID[:8]
}

func resolveChannelID(ctx context.Context, client *slack.Client, channelName string) (string, error) {
	channels, err := client.GetChannels(ctx)
	if err != nil {
		return "", err
	}

	for _, ch := range channels {
		if ch.Name == channelName {
			return ch.ID, nil
		}
	}

	return "", fmt.Errorf("channel '%s' not found", channelName)
}
