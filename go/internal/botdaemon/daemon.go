// Package botdaemon manages the Node mineflayer daemon process.
package botdaemon

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"minecraft/internal/botclient"
	"minecraft/internal/config"
	"minecraft/internal/runtime"
)

// Daemon supervises the mineflayer bot daemon.
type Daemon struct {
	cfg config.Config
}

// New returns a daemon manager.
func New(cfg config.Config) *Daemon {
	return &Daemon{cfg: cfg}
}

// LogPath is where the daemon writes its log.
func (d *Daemon) LogPath() string {
	return filepath.Join(d.cfg.LogsDir, "bot.log")
}

// Start launches the daemon with node.
func (d *Daemon) Start() (int, error) {
	entry := filepath.Join(d.cfg.BotDir, "src", "daemon.js")
	if _, err := os.Stat(entry); err != nil {
		return 0, fmt.Errorf("bot daemon entry not found: %s", entry)
	}
	if _, err := os.Stat(filepath.Join(d.cfg.BotDir, "node_modules")); err != nil {
		return 0, fmt.Errorf("bot dependencies missing, run `npm install` in %s", d.cfg.BotDir)
	}
	return runtime.Start(runtime.Process{
		Name:    "bot daemon",
		PIDFile: d.cfg.BotPIDFile,
		LogFile: d.LogPath(),
		Args:    []string{"node", entry},
		Dir:     d.cfg.BotDir,
		Env:     d.env(),
	})
}

// env passes the local configuration to the daemon.
func (d *Daemon) env() []string {
	env := []string{
		"MC_HOST=127.0.0.1",
		"MC_PORT=25565",
		"MC_BOT_NAME=" + d.cfg.BotName,
		"MC_VERSION=" + d.cfg.MCVersion,
		"MC_DAEMON_HOST=" + d.cfg.BotHost,
		fmt.Sprintf("MC_DAEMON_PORT=%d", d.cfg.BotPort),
		"MC_PROJECT_DIR=" + d.cfg.Root,
	}
	if v := os.Getenv("MC_LLM_BASE_URL"); v != "" {
		env = append(env, "MC_LLM_BASE_URL="+v)
	}
	if v := os.Getenv("MC_LLM_MODEL"); v != "" {
		env = append(env, "MC_LLM_MODEL="+v)
	}
	if v := os.Getenv("MC_AUTOPILOT_GOAL"); v != "" {
		env = append(env, "MC_AUTOPILOT_GOAL="+v)
	}
	return env
}

// Stop terminates the daemon.
func (d *Daemon) Stop() error {
	return runtime.Stop("bot daemon", d.cfg.BotPIDFile, 10*time.Second)
}

// Status describes the daemon process and its control socket.
func (d *Daemon) Status() map[string]any {
	pid, running := runtime.Running(d.cfg.BotPIDFile)
	out := map[string]any{
		"running": running,
		"pid":     pid,
		"socket":  d.cfg.BotSocket(),
		"log":     d.LogPath(),
	}
	client := botclient.New(d.cfg.BotSocket(), 5*time.Second)
	if err := client.Ping(); err != nil {
		out["reachable"] = false
		out["error"] = err.Error()
		return out
	}
	out["reachable"] = true
	return out
}
