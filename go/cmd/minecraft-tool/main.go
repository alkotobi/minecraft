// Command minecraft-tool is the local Minecraft co-op toolbox: it speaks MCP
// so AI clients can play on the local Paper server, and it manages the server
// and the mineflayer bot daemon.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/server"

	"minecraft/internal/botclient"
	"minecraft/internal/botdaemon"
	"minecraft/internal/config"
	"minecraft/internal/mcpserver"
	"minecraft/internal/mcserver"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "mcp":
		err = runStdio()
	case "mcp-http":
		err = runHTTP()
	case "server":
		err = runServer(args)
	case "bot":
		err = runBot(args)
	case "doctor":
		err = runDoctor()
	case "call":
		err = runCall(args)
	case "fifo-holder":
		err = mcserver.HoldFifo(args[0])
	case "help", "-h", "--help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `minecraft-tool — local Minecraft co-op server

Usage:
  minecraft-tool mcp                    run the MCP server on stdio
  minecraft-tool mcp-http               run the MCP server on http://127.0.0.1:7331/mcp
  minecraft-tool server start|stop      control the local Paper server
  minecraft-tool server status          show the server process state
  minecraft-tool server logs [n]        show the last n server log lines
  minecraft-tool server console <cmd>   run a console command
  minecraft-tool bot start|stop|status  control the mineflayer bot daemon
  minecraft-tool doctor                 check the whole local setup
  minecraft-tool call <op> [json]       call a bot operation directly
`)
}

func selfPath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}

func runStdio() error {
	cfg := config.Load()
	mcp := mcpserver.New(cfg, selfPath())
	stdio := server.NewStdioServer(mcp.MCPServer())
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := stdio.Listen(ctx, os.Stdin, os.Stdout); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

func runHTTP() error {
	cfg := config.Load()
	mcp := mcpserver.New(cfg, selfPath())
	http := server.NewStreamableHTTPServer(mcp.MCPServer(), server.WithEndpointPath(cfg.MCPPath))
	fmt.Fprintf(os.Stderr, "minecraft MCP listening on http://%s%s\n", cfg.MCPAddr, cfg.MCPPath)
	if err := http.Start(cfg.MCPAddr); err != nil {
		return err
	}
	return nil
}

func runServer(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: minecraft-tool server start|stop|status|logs|console")
	}
	cfg := config.Load()
	paper := mcserver.New(cfg, selfPath())
	switch args[0] {
	case "start":
		pid, err := paper.Start()
		if err != nil {
			return err
		}
		fmt.Printf("paper server started (pid %d)\n", pid)
		return nil
	case "stop":
		if err := paper.Stop(); err != nil {
			return err
		}
		fmt.Println("paper server stopped")
		return nil
	case "status":
		return printJSON(paper.Status())
	case "logs":
		lines := 40
		if len(args) > 1 {
			lines = intArg(args[1], lines)
		}
		out, err := paper.Logs(lines)
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	case "console":
		if len(args) < 2 {
			return fmt.Errorf("usage: minecraft-tool server console <command>")
		}
		out, err := paper.Console(args[1])
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	default:
		return fmt.Errorf("unknown server command: %s", args[0])
	}
}

func runBot(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: minecraft-tool bot start|stop|status")
	}
	cfg := config.Load()
	daemon := botdaemon.New(cfg)
	switch args[0] {
	case "start":
		pid, err := daemon.Start()
		if err != nil {
			return err
		}
		fmt.Printf("bot daemon started (pid %d)\n", pid)
		return nil
	case "stop":
		if err := daemon.Stop(); err != nil {
			return err
		}
		fmt.Println("bot daemon stopped")
		return nil
	case "status":
		return printJSON(daemon.Status())
	default:
		return fmt.Errorf("unknown bot command: %s", args[0])
	}
}

func runDoctor() error {
	cfg := config.Load()
	mcp := mcpserver.New(cfg, selfPath())
	return printJSON(mcp.Doctor())
}

func runCall(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: minecraft-tool call <op> [json-args]")
	}
	cfg := config.Load()
	payload := map[string]any{}
	if len(args) > 1 && args[1] != "" {
		if err := json.Unmarshal([]byte(args[1]), &payload); err != nil {
			return fmt.Errorf("bad json args: %w", err)
		}
	}
	client := botclient.New(cfg.BotSocket(), 120*time.Second)
	raw, err := client.Call(args[0], payload)
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func intArg(value string, fallback int) int {
	n := 0
	if _, err := fmt.Sscanf(value, "%d", &n); err != nil || n <= 0 {
		return fallback
	}
	return n
}
