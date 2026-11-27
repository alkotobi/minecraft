// Package runtime manages local helper processes (the Paper server and the
// Node bot daemon): start them detached, keep a pid file and stop them again.
package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Process describes a managed background process.
type Process struct {
	Name    string
	PIDFile string
	LogFile string
	// Args are the command line, argv[0] included.
	Args []string
	// Dir is the working directory of the process.
	Dir string
	// Env adds environment variables on top of the current environment.
	Env []string
	// StdinFile, when set, is opened and wired to the process stdin.
	StdinFile string
}

// Running reports the pid of a managed process and whether it is alive.
func Running(pidFile string) (int, bool) {
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	if !alive(pid) {
		return pid, false
	}
	return pid, true
}

func alive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return proc.Signal(syscall.Signal(0)) == nil
}

// Start launches the process detached and stores its pid.
func Start(p Process) (int, error) {
	if pid, running := Running(p.PIDFile); running {
		return pid, fmt.Errorf("%s is already running (pid %d)", p.Name, pid)
	}
	if len(p.Args) == 0 {
		return 0, fmt.Errorf("%s: no command given", p.Name)
	}
	_ = os.Remove(p.PIDFile)
	if err := os.MkdirAll(dir(p.PIDFile), 0o755); err != nil {
		return 0, err
	}

	cmd := exec.Command(p.Args[0], p.Args[1:]...)
	cmd.Dir = p.Dir
	if len(p.Env) > 0 {
		cmd.Env = append(os.Environ(), p.Env...)
	}
	if p.StdinFile != "" {
		f, err := os.OpenFile(p.StdinFile, os.O_RDWR, 0o644)
		if err != nil {
			return 0, fmt.Errorf("open stdin %s: %w", p.StdinFile, err)
		}
		defer f.Close()
		cmd.Stdin = f
	}
	if p.LogFile != "" {
		if err := os.MkdirAll(dir(p.LogFile), 0o755); err != nil {
			return 0, err
		}
		logFile, err := os.OpenFile(p.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return 0, err
		}
		defer logFile.Close()
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start %s: %w", p.Name, err)
	}
	pid := cmd.Process.Pid
	if err := os.WriteFile(p.PIDFile, []byte(strconv.Itoa(pid)+"\n"), 0o644); err != nil {
		return pid, err
	}
	// The child is re-parented to init, so releasing it here is enough.
	go func() { _ = cmd.Wait() }()
	return pid, nil
}

// Stop terminates a managed process politely and then forcefully.
func Stop(name, pidFile string, grace time.Duration) error {
	pid, running := Running(pidFile)
	if !running {
		_ = os.Remove(pidFile)
		return fmt.Errorf("%s is not running", name)
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("stop %s: %w", name, err)
	}
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if !alive(pid) {
			_ = os.Remove(pidFile)
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	_ = proc.Signal(syscall.SIGKILL)
	_ = os.Remove(pidFile)
	return nil
}

func dir(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx <= 0 {
		return "."
	}
	return path[:idx]
}
