package mcserver

import (
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func portOpen(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 800*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// processAge returns how long the process has been running.
func processAge(pid int) (time.Duration, bool) {
	out, err := exec.Command("ps", "-o", "etime=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, false
	}
	return parseElapsed(strings.TrimSpace(string(out)))
}

// parseElapsed parses the `ps -o etime=` format: [[dd-]hh:]mm:ss.
func parseElapsed(value string) (time.Duration, bool) {
	if value == "" {
		return 0, false
	}
	days := 0
	if idx := strings.Index(value, "-"); idx >= 0 {
		days, _ = strconv.Atoi(value[:idx])
		value = value[idx+1:]
	}
	parts := strings.Split(value, ":")
	var hours, minutes, seconds int
	var err error
	switch len(parts) {
	case 3:
		hours, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, false
		}
		minutes, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, false
		}
		seconds, err = strconv.Atoi(parts[2])
		if err != nil {
			return 0, false
		}
	case 2:
		minutes, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, false
		}
		seconds, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	total := time.Duration(days)*24*time.Hour +
		time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second
	return total, true
}

// ensureDirs creates the folders the server writes into.
func ensureDirs(paths ...string) error {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if err := exec.Command("/bin/mkdir", "-p", p).Run(); err != nil {
			return fmt.Errorf("create %s: %w", p, err)
		}
	}
	return nil
}
