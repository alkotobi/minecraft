package mcpserver

import (
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"time"
)

// httpClient is a tiny helper for local health checks.
type httpClient struct {
	timeout time.Duration
}

func (c *httpClient) get(url string) (string, error) {
	client := &http.Client{Timeout: c.timeout}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("GET %s -> %d", url, resp.StatusCode)
	}
	return string(body), nil
}

// lookPath resolves a binary in PATH.
func lookPath(bin string) (string, error) {
	return exec.LookPath(bin)
}
