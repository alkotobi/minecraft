// Package config resolves the local layout of the Minecraft co-op project:
// where the Paper server lives, where the Node bot daemon lives and which
// ports the two local services talk over.
package config

import (
	"os"
	"path/filepath"
	"strconv"
)

// Config holds every path and port the tool needs.
type Config struct {
	Root        string
	ServerDir   string
	BotDir      string
	LogsDir     string
	PaperJar    string
	ConsoleFifo string
	ServerProps string
	BotPIDFile  string
	ServerPID   string
	BotHost     string
	BotPort     int
	MCPAddr     string
	MCPPath     string
	BotName     string
	MCVersion   string
	JavaBin     string
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Root is the project directory that holds server/ and bot/.
func Root() string {
	if v := os.Getenv("MINECRAFT_HOME"); v != "" {
		return v
	}
	exe, err := os.Executable()
	if err == nil {
		// bin/minecraft-tool -> project root
		root := filepath.Dir(filepath.Dir(exe))
		if looksLikeRoot(root) {
			return root
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	for dir := wd; dir != "/" && dir != "."; dir = filepath.Dir(dir) {
		if looksLikeRoot(dir) {
			return dir
		}
	}
	return wd
}

func looksLikeRoot(dir string) bool {
	for _, sub := range []string{"server", "bot"} {
		if st, err := os.Stat(filepath.Join(dir, sub)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

// Load builds the configuration from the environment.
func Load() Config {
	root := Root()
	cfg := Config{
		Root:        root,
		ServerDir:   filepath.Join(root, "server"),
		BotDir:      filepath.Join(root, "bot"),
		LogsDir:     filepath.Join(root, "logs"),
		PaperJar:    envOr("MINECRAFT_PAPER_JAR", filepath.Join(root, "server", "paper-26.1.2-74.jar")),
		ConsoleFifo: filepath.Join(root, "server", "console.in"),
		ServerProps: filepath.Join(root, "server", "server.properties"),
		BotPIDFile:  filepath.Join(root, "logs", "bot.pid"),
		ServerPID:   filepath.Join(root, "logs", "server.pid"),
		BotHost:     envOr("MINECRAFT_BOT_HOST", "127.0.0.1"),
		BotPort:     envInt("MINECRAFT_BOT_PORT", 7332),
		MCPAddr:     envOr("MINECRAFT_MCP_ADDR", "127.0.0.1:7331"),
		MCPPath:     envOr("MINECRAFT_MCP_PATH", "/mcp"),
		BotName:     envOr("MINECRAFT_BOT_NAME", "AIBot"),
		MCVersion:   envOr("MINECRAFT_VERSION", "26.1"),
		JavaBin:     envOr("MINECRAFT_JAVA", "java"),
	}
	return cfg
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// BotSocket is the address of the Node bot daemon control socket.
func (c Config) BotSocket() string {
	return c.BotHost + ":" + strconv.Itoa(c.BotPort)
}
