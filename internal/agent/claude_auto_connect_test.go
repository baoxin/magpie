package agent

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// TestClaudeAutoConnectIDE: Claude Code's IDE auto-connect in its
// settings.json's env, its three states written as "true", "false" and a
// removed key, the user's other keys kept, and a value already meaning the
// state left as the user wrote it.
func TestClaudeAutoConnectIDE(t *testing.T) {
	home, path := claudeSettings(t, `{
  "theme": "dark",
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:1"
  }
}`)
	flat := func() string { return strings.Join(strings.Fields(tuneFile(t, path)), "") }
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectDefault {
		t.Fatalf("unset: %q, want %q", got, AutoConnectDefault)
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectOn); err != nil {
		t.Fatal(err)
	}
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectOn {
		t.Fatalf("on: %q", got)
	}
	if got := flat(); !strings.Contains(got, `"CLAUDE_CODE_AUTO_CONNECT_IDE":"true"`) ||
		!strings.Contains(got, `"ANTHROPIC_BASE_URL":"http://127.0.0.1:1"`) || !strings.Contains(got, `"theme":"dark"`) {
		t.Fatalf("on wrote %s", flat())
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectOff); err != nil {
		t.Fatal(err)
	}
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectOff {
		t.Fatalf("off: %q", got)
	}
	if got := flat(); !strings.Contains(got, `"CLAUDE_CODE_AUTO_CONNECT_IDE":"false"`) {
		t.Fatalf("off wrote %s", got)
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectDefault); err != nil {
		t.Fatal(err)
	}
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectDefault {
		t.Fatalf("default: %q", got)
	}
	if got := flat(); strings.Contains(got, "CLAUDE_CODE_AUTO_CONNECT_IDE") {
		t.Fatalf("default left %s", got)
	}
	if err := ClaudeAutoConnectIDESet(home, "true"); err == nil {
		t.Fatal("a state other than default, on or off was taken")
	}
}

// TestClaudeAutoConnectIDEAsWritten: a value that already means the state is
// not rewritten, and one that means neither leaves Claude Code its own.
func TestClaudeAutoConnectIDEAsWritten(t *testing.T) {
	home, path := claudeSettings(t, `{"env":{"CLAUDE_CODE_AUTO_CONNECT_IDE":"yes","KEEP":"1"}}`)
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectOn {
		t.Fatalf("yes: %q", got)
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectOn); err != nil {
		t.Fatal(err)
	}
	if got := tuneFile(t, path); got != `{"env":{"CLAUDE_CODE_AUTO_CONNECT_IDE":"yes","KEEP":"1"}}` {
		t.Fatalf("on rewrote the user's yes: %s", got)
	}

	home, path = claudeSettings(t, `{"env":{"CLAUDE_CODE_AUTO_CONNECT_IDE":"maybe"}}`)
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectDefault {
		t.Fatalf("maybe: %q, want %q", got, AutoConnectDefault)
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectDefault); err != nil {
		t.Fatal(err)
	}
	if got := tuneFile(t, path); got != `{"env":{"CLAUDE_CODE_AUTO_CONNECT_IDE":"maybe"}}` {
		t.Fatalf("default rewrote the user's text: %s", got)
	}
}

// TestClaudeAutoConnectIDEUnknown: a settings.json that can't be read is
// unknown, not the default, and writing to it fails rather than replacing it.
func TestClaudeAutoConnectIDEUnknown(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not make a file unreadable on Windows")
	}
	home, path := claudeSettings(t, `{"env":{"CLAUDE_CODE_AUTO_CONNECT_IDE":"false"}}`)
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o644) })
	if got := ClaudeAutoConnectIDE(home); got != AutoConnectUnknown {
		t.Skipf("the file is still readable (%q), likely root", got)
	}
	if err := ClaudeAutoConnectIDESet(home, AutoConnectOn); err == nil {
		t.Fatal("set on a settings.json that can't be read")
	}
}
