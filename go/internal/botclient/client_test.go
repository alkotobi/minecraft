package botclient

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// fakeDaemon answers one request per connection.
func fakeDaemon(t *testing.T, reply func(op string) (any, string)) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				reader := bufio.NewReader(conn)
				line, err := reader.ReadBytes('\n')
				if err != nil {
					return
				}
				var req request
				if err := json.Unmarshal(line, &req); err != nil {
					return
				}
				result, failure := reply(req.Op)
				envelope := map[string]any{"id": req.ID, "ok": failure == ""}
				if failure == "" {
					envelope["result"] = result
				} else {
					envelope["error"] = failure
				}
				payload, _ := json.Marshal(envelope)
				conn.Write(append(payload, '\n'))
			}(conn)
		}
	}()
	return listener.Addr().String()
}

func TestCallReturnsResult(t *testing.T) {
	addr := fakeDaemon(t, func(op string) (any, string) {
		return map[string]any{"op": op, "ok": true}, ""
	})
	client := New(addr, 5*time.Second)
	raw, err := client.Call("status", map[string]any{"x": 1})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["op"] != "status" {
		t.Fatalf("unexpected result: %v", out)
	}
}

func TestCallReportsDaemonError(t *testing.T) {
	addr := fakeDaemon(t, func(op string) (any, string) {
		return nil, "no such player"
	})
	client := New(addr, 5*time.Second)
	if _, err := client.Call("move_to_player", nil); err == nil {
		t.Fatal("expected an error")
	} else if err.Error() != "no such player" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCallUnreachable(t *testing.T) {
	client := New("127.0.0.1:1", time.Second)
	if _, err := client.Call("status", nil); err == nil {
		t.Fatal("expected a connection error")
	}
}

func TestPing(t *testing.T) {
	addr := fakeDaemon(t, func(op string) (any, string) {
		return "pong", ""
	})
	client := New(addr, 5*time.Second)
	if err := client.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
