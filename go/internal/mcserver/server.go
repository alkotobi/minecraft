// Package mcserver manages the local Paper server: starting it with a FIFO
// console so commands can be piped in, stopping it, reading its log and
// running console commands.
package mcserver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"minecraft/internal/config"
	"minecraft/internal/runtime"
)

// Server wraps the lifecycle of the Paper process.
type Server struct {
	cfg config.Config
	// SelfPath is the executable used to spawn the FIFO holder helper.
	SelfPath string
}

// New returns a server manager for the given configuration.
func New(cfg config.Config, selfPath string) *Server {
	return &Server{cfg: cfg, SelfPath: selfPath}
}

func (s *Server) logPath() string {
	return filepath.Join(s.cfg.ServerDir, "logs", "latest.log")
}

func (s *Server) holderPIDFile() string {
	return filepath.Join(s.cfg.LogsDir, "fifo-holder.pid")
}

// EnsureFifo creates the console FIFO when it is missing.
func (s *Server) EnsureFifo() error {
	if _, err := os.Stat(s.cfg.ConsoleFifo); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.cfg.ConsoleFifo), 0o755); err != nil {
		return err
	}
	if err := syscall.Mkfifo(s.cfg.ConsoleFifo, 0o644); err != nil {
		return fmt.Errorf("create console fifo: %w", err)
	}
	return nil
}

// Start boots the Paper server (and the FIFO holder that keeps its stdin open).
func (s *Server) Start() (int, error) {
	if _, running := runtime.Running(s.cfg.ServerPID); running {
		return 0, fmt.Errorf("paper server already running")
	}
	if _, err := os.Stat(s.cfg.PaperJar); err != nil {
		return 0, fmt.Errorf("paper jar not found at %s", s.cfg.PaperJar)
	}
	if err := s.EnsureFifo(); err != nil {
		return 0, err
	}
	if err := s.startHolder(); err != nil {
		return 0, err
	}
	args := []string{
		s.cfg.JavaBin,
		"-Xms1G", "-Xmx3G",
		"-jar", s.cfg.PaperJar,
		"nogui",
	}
	pid, err := runtime.Start(runtime.Process{
		Name:      "paper server",
		PIDFile:   s.cfg.ServerPID,
		LogFile:   s.logPath(),
		Args:      args,
		Dir:       s.cfg.ServerDir,
		StdinFile: s.cfg.ConsoleFifo,
	})
	if err != nil {
		return 0, err
	}
	return pid, nil
}

// startHolder keeps a writer attached to the FIFO so the server never sees EOF.
func (s *Server) startHolder() error {
	if pid, running := runtime.Running(s.holderPIDFile()); running {
		_ = pid
		return nil
	}
	if s.SelfPath == "" {
		return fmt.Errorf("cannot start fifo holder without the tool path")
	}
	_, err := runtime.Start(runtime.Process{
		Name:    "fifo holder",
		PIDFile: s.holderPIDFile(),
		LogFile: filepath.Join(s.cfg.LogsDir, "fifo-holder.log"),
		Args:    []string{s.SelfPath, "fifo-holder", s.cfg.ConsoleFifo},
	})
	return err
}

// Stop shuts the server (and the holder) down.
func (s *Server) Stop() error {
	var firstErr error
	if err := runtime.Stop("paper server", s.cfg.ServerPID, 20*time.Second); err != nil && !strings.Contains(err.Error(), "not running") {
		firstErr = err
	}
	_ = runtime.Stop("fifo holder", s.holderPIDFile(), 5*time.Second)
	return firstErr
}

// Status describes the server process and its port.
func (s *Server) Status() map[string]any {
	pid, running := runtime.Running(s.cfg.ServerPID)
	out := map[string]any{
		"running": running,
		"pid":     pid,
		"jar":     s.cfg.PaperJar,
		"log":     s.logPath(),
	}
	if running {
		if age, ok := processAge(pid); ok {
			out["uptimeSeconds"] = int(age.Seconds())
		}
	}
	out["portOpen"] = portOpen("127.0.0.1:25565")
	return out
}

// Logs returns the last n lines of the server log.
func (s *Server) Logs(lines int) (string, error) {
	if lines <= 0 {
		lines = 40
	}
	raw, err := os.ReadFile(s.logPath())
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	all := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(all) > lines {
		all = all[len(all)-lines:]
	}
	return strings.Join(all, "\n"), nil
}

// Console runs a server console command and returns the log output it produced.
func (s *Server) Console(command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("empty console command")
	}
	before := int64(0)
	if st, err := os.Stat(s.logPath()); err == nil {
		before = st.Size()
	}
	f, err := os.OpenFile(s.cfg.ConsoleFifo, os.O_WRONLY|syscall.O_NONBLOCK, 0o644)
	if err != nil {
		return "", fmt.Errorf("console not available (is the server running?): %w", err)
	}
	defer f.Close()
	if _, err := f.WriteString(command + "\n"); err != nil {
		return "", fmt.Errorf("write console command: %w", err)
	}
	time.Sleep(400 * time.Millisecond)
	raw, err := os.ReadFile(s.logPath())
	if err != nil {
		return "", nil
	}
	if before <= int64(len(raw)) {
		return strings.TrimRight(string(raw[before:]), "\n"), nil
	}
	return "", nil
}

// HoldFifo keeps the console FIFO open until the process is terminated.
func HoldFifo(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		time.Sleep(time.Hour)
	}
}
