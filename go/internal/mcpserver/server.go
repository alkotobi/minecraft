// Package mcpserver exposes the local Minecraft world to AI clients through
// MCP tools. Bot verbs are forwarded to the Node mineflayer daemon over its
// local control socket; server and daemon lifecycle tools are handled locally.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"minecraft/internal/botclient"
	"minecraft/internal/botdaemon"
	"minecraft/internal/config"
	"minecraft/internal/mcserver"
)

// Server owns the MCP server and everything it talks to.
type Server struct {
	srv    *server.MCPServer
	cfg    config.Config
	bot    *botclient.Client
	paper  *mcserver.Server
	daemon *botdaemon.Daemon
}

// New builds the MCP server and registers every tool.
func New(cfg config.Config, selfPath string) *Server {
	s := &Server{
		cfg:    cfg,
		bot:    botclient.New(cfg.BotSocket(), 120*time.Second),
		paper:  mcserver.New(cfg, selfPath),
		daemon: botdaemon.New(cfg),
	}
	s.srv = server.NewMCPServer("minecraft-tool", "0.1.0")
	s.register()
	return s
}

// MCPServer exposes the underlying server for the transports.
func (s *Server) MCPServer() *server.MCPServer { return s.srv }

func replyText(payload string) *mcp.CallToolResult {
	return mcp.NewToolResultText(payload)
}

func replyErr(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError("Error: " + err.Error())
}

func compact(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"could not encode result"}`
	}
	return string(b)
}

// argSpec describes one tool argument.
type argSpec struct {
	name     string
	kind     string // string | number | boolean
	desc     string
	required bool
}

// toolSpec describes one MCP tool.
type toolSpec struct {
	name    string
	title   string
	desc    string
	op      string                                     // daemon op that handles the call
	args    []argSpec                                  // argument schema
	handler func(*Server, map[string]any) (any, error) // optional custom handler
}

func (s *Server) register() {
	for _, spec := range toolSpecs() {
		spec := spec
		opts := []mcp.ToolOption{
			mcp.WithToolTitle(spec.title),
			mcp.WithDescription(spec.desc),
		}
		for _, a := range spec.args {
			switch a.kind {
			case "number":
				opts = append(opts, mcp.WithNumber(a.name, propOptions(a)...))
			case "boolean":
				opts = append(opts, mcp.WithBoolean(a.name, propOptions(a)...))
			default:
				opts = append(opts, mcp.WithString(a.name, propOptions(a)...))
			}
		}
		s.srv.AddTool(mcp.NewTool(spec.name, opts...), func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args := req.GetArguments()
			if args == nil {
				args = map[string]any{}
			}
			var (
				out any
				err error
			)
			if spec.handler != nil {
				out, err = spec.handler(s, args)
			} else {
				out, err = s.botOp(spec.op, args)
			}
			if err != nil {
				return replyErr(err), nil
			}
			return replyText(compact(out)), nil
		})
	}
}

func propOptions(a argSpec) []mcp.PropertyOption {
	opts := []mcp.PropertyOption{mcp.Description(a.desc)}
	if a.required {
		opts = append(opts, mcp.Required())
	}
	return opts
}

// botOp forwards a call to the bot daemon and decodes the JSON result.
func (s *Server) botOp(op string, args map[string]any) (any, error) {
	raw, err := s.bot.Call(op, args)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("bad result from bot daemon: %w", err)
	}
	return out, nil
}
