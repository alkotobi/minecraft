// Package botclient talks to the Node mineflayer daemon over its local
// JSON-lines TCP socket. One request per line, one reply per line.
package botclient

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Client is a thin JSON-lines client for the bot daemon.
type Client struct {
	addr    string
	timeout time.Duration
}

// New returns a client for the given host:port address.
func New(addr string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	return &Client{addr: addr, timeout: timeout}
}

// Reply is the daemon answer envelope.
type Reply struct {
	ID     int             `json:"id"`
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

type request struct {
	ID   int            `json:"id"`
	Op   string         `json:"op"`
	Args map[string]any `json:"args,omitempty"`
}

// Call runs one operation and returns the decoded result.
func (c *Client) Call(op string, args map[string]any) (json.RawMessage, error) {
	conn, err := net.DialTimeout("tcp", c.addr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("bot daemon unreachable on %s: %w", c.addr, err)
	}
	defer conn.Close()

	deadline := time.Now().Add(c.timeout)
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(request{ID: 1, Op: op, Args: args})
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(append(payload, '\n')); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}

	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("read reply: %w", err)
	}

	var reply Reply
	if err := json.Unmarshal(line, &reply); err != nil {
		return nil, fmt.Errorf("decode reply: %w", err)
	}
	if !reply.OK {
		if reply.Error == "" {
			return nil, fmt.Errorf("bot daemon reported an error")
		}
		return nil, fmt.Errorf("%s", reply.Error)
	}
	return reply.Result, nil
}

// Ping checks whether the daemon answers.
func (c *Client) Ping() error {
	_, err := c.Call("ping", nil)
	return err
}
