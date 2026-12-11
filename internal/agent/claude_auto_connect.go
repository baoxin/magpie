package agent

import (
	"fmt"
	"strings"

	"github.com/yetone/magpie/internal/edit"
)

// Claude Code's automatic IDE connection is the environment variable
// CLAUDE_CODE_AUTO_CONNECT_IDE in its settings.json's env (the autoConnectIde
// key belongs to ~/.claude.json, and Claude Code ignores it in
// settings.json). Claude Code reads it before the key: "true" forces an
// attempt, even from an outside terminal or through tmux; "false" keeps it
// from connecting, even inside an IDE's terminal; unset, or a value that is
// neither, leaves Claude Code's own default (it connects from an IDE's
// integrated terminal and not from an outside one). These are the three
// states the switch offers, and the one unknown a settings.json that can't be
// read gives.
const (
	AutoConnectDefault = "default"
	AutoConnectOn      = "on"
	AutoConnectOff     = "off"
	AutoConnectUnknown = "unknown"
)

const claudeAutoConnectIDEEnv = "CLAUDE_CODE_AUTO_CONNECT_IDE"

// ClaudeAutoConnectIDE reads whether this computer's Claude Code connects to
// an IDE by itself.
func ClaudeAutoConnectIDE(home string) string {
	return localClaudeSettings(home).AutoConnectIDE()
}

func (settings ClaudeSettings) AutoConnectIDE() string {
	// a file that can't be read, or one that isn't JSON/JSONC, is unknown,
	// not default (code standards)
	raw, err := edit.Read(settings.path)
	if err != nil || (len(raw) > 0 && !edit.ValidJSONC(raw)) {
		return AutoConnectUnknown
	}
	v, ok := edit.GetJSON(settings.path, "env."+claudeAutoConnectIDEEnv)
	if !ok {
		return AutoConnectDefault
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes", "on":
		return AutoConnectOn
	case "false", "0", "no", "off":
		return AutoConnectOff
	}
	// neither true nor false: Claude Code reads it as leaving its own default
	return AutoConnectDefault
}

// ClaudeAutoConnectIDESet turns Claude Code's IDE auto-connect to one of the
// three states: on writes "true", off writes "false", default takes the
// variable out (back to Claude Code's own default). A value already saying the
// same is left as the user wrote it ("1", "no"), never rewritten just because
// the switch was drawn.
func ClaudeAutoConnectIDESet(home, state string) error {
	return localClaudeSettings(home).SetAutoConnectIDE(state)
}

func (settings ClaudeSettings) SetAutoConnectIDE(state string) error {
	if state != AutoConnectDefault && state != AutoConnectOn && state != AutoConnectOff {
		return fmt.Errorf("Claude Code's IDE auto-connect is default, on or off, not %q", state)
	}
	cur := settings.AutoConnectIDE()
	if cur == AutoConnectUnknown {
		return fmt.Errorf("Claude Code's settings.json can't be read")
	}
	if cur == state {
		return nil
	}
	if state == AutoConnectDefault {
		if _, ok := edit.GetJSON(settings.path, "env."+claudeAutoConnectIDEEnv); !ok {
			return nil
		}
		return edit.DelJSON(settings.path, "env."+claudeAutoConnectIDEEnv)
	}
	value := "false"
	if state == AutoConnectOn {
		value = "true"
	}
	return edit.SetJSON(settings.path, edit.KV{Path: "env." + claudeAutoConnectIDEEnv, Value: value})
}
