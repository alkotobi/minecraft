package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesEnvironment(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"server", "bot"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	t.Setenv("MINECRAFT_HOME", dir)
	t.Setenv("MINECRAFT_BOT_PORT", "9999")
	t.Setenv("MINECRAFT_BOT_NAME", "Tester")

	cfg := Load()
	if cfg.Root != dir {
		t.Fatalf("root = %q, want %q", cfg.Root, dir)
	}
	if cfg.BotPort != 9999 {
		t.Fatalf("bot port = %d, want 9999", cfg.BotPort)
	}
	if cfg.BotName != "Tester" {
		t.Fatalf("bot name = %q, want Tester", cfg.BotName)
	}
	if cfg.BotSocket() != "127.0.0.1:9999" {
		t.Fatalf("bot socket = %q", cfg.BotSocket())
	}
	if cfg.PaperJar == "" || cfg.ServerDir == "" || cfg.BotDir == "" {
		t.Fatalf("incomplete config: %+v", cfg)
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"server", "bot"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	t.Setenv("MINECRAFT_HOME", dir)
	os.Unsetenv("MINECRAFT_BOT_PORT")
	os.Unsetenv("MINECRAFT_BOT_NAME")

	cfg := Load()
	if cfg.BotPort != 7332 {
		t.Fatalf("bot port = %d, want 7332", cfg.BotPort)
	}
	if cfg.MCPAddr != "127.0.0.1:7331" || cfg.MCPPath != "/mcp" {
		t.Fatalf("mcp endpoint = %q%s", cfg.MCPAddr, cfg.MCPPath)
	}
	if cfg.ConsoleFifo != filepath.Join(dir, "server", "console.in") {
		t.Fatalf("console fifo = %q", cfg.ConsoleFifo)
	}
}
