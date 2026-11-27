package mcpserver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func toolSpecs() []toolSpec {
	return []toolSpec{
		{
			name:  "minecraft_status",
			title: "Minecraft world status",
			desc:  "State of the AI player and the local server: position, health, food, game mode, players online, and whether the server process is up.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				out := map[string]any{"server": s.paper.Status()}
				bot, err := s.botOp("status", nil)
				if err != nil {
					out["botError"] = err.Error()
					out["daemon"] = s.daemon.Status()
					return out, nil
				}
				out["bot"] = bot
				return out, nil
			},
		},
		{
			name:  "minecraft_players",
			title: "List players",
			desc:  "Players currently on the server, with distance and position.",
			op:    "players",
		},
		{
			name:  "minecraft_say",
			title: "Say something in chat",
			desc:  "Send a chat message to the server as the AI player.",
			op:    "say",
			args: []argSpec{
				{name: "message", kind: "string", desc: "The chat message to send (max 256 chars)", required: true},
			},
		},
		{
			name:  "minecraft_chat_log",
			title: "Read the chat log",
			desc:  "Recent in-game chat messages, oldest first. Use it to hear what the human player said.",
			op:    "chat_log",
			args: []argSpec{
				{name: "limit", kind: "number", desc: "How many messages to return (default 30)"},
			},
		},
		{
			name:  "minecraft_observe",
			title: "Observe the surroundings",
			desc:  "Perception snapshot: nearby blocks, entities, other players, inventory, held item and recent chat.",
			op:    "observe",
			args: []argSpec{
				{name: "radius", kind: "number", desc: "Scan radius in blocks (default 12)"},
			},
		},
		{
			name:  "minecraft_map",
			title: "Show a map",
			desc:  "Top-down ASCII map of the area around the AI player. @ is the bot, + marks other blocks.",
			op:    "map",
			args: []argSpec{
				{name: "radius", kind: "number", desc: "Map radius in blocks (default 8)"},
			},
		},
		{
			name:  "minecraft_look",
			title: "Look somewhere",
			desc:  "Turn the AI player's view. Give yaw and pitch, or an entity/player name to look at.",
			op:    "look",
			args: []argSpec{
				{name: "yaw", kind: "number", desc: "Yaw in radians (0 = north, PI = south)"},
				{name: "pitch", kind: "number", desc: "Pitch in radians (positive looks down)"},
				{name: "entity", kind: "string", desc: "Name of an entity or player to look at"},
				{name: "player", kind: "string", desc: "Name of a player to look at"},
			},
		},
		{
			name:  "minecraft_move_to",
			title: "Walk to a position",
			desc:  "Walk to a block position using pathfinding. Returns the position reached.",
			op:    "move_to",
			args: []argSpec{
				{name: "x", kind: "number", desc: "Target block X", required: true},
				{name: "y", kind: "number", desc: "Target block Y", required: true},
				{name: "z", kind: "number", desc: "Target block Z", required: true},
				{name: "range", kind: "number", desc: "How close to get, in blocks (default 1)"},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 45000)"},
			},
		},
		{
			name:  "minecraft_move_to_player",
			title: "Walk to a player",
			desc:  "Walk to a named player using pathfinding.",
			op:    "move_to_player",
			args: []argSpec{
				{name: "username", kind: "string", desc: "Player name to walk to", required: true},
				{name: "range", kind: "number", desc: "How close to get, in blocks (default 2)"},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 45000)"},
			},
		},
		{
			name:  "minecraft_follow",
			title: "Follow a player",
			desc:  "Keep following a player until minecraft_stop is called.",
			op:    "follow",
			args: []argSpec{
				{name: "username", kind: "string", desc: "Player name to follow", required: true},
				{name: "distance", kind: "number", desc: "Distance to keep, in blocks (default 2)"},
			},
		},
		{
			name:  "minecraft_stop",
			title: "Stop moving",
			desc:  "Stop any walking, pathfinding or following.",
			op:    "stop",
		},
		{
			name:  "minecraft_path_status",
			title: "Check a path",
			desc:  "Check whether the AI player can reach a position, without moving. Use it when a walk times out.",
			op:    "path_status",
			args: []argSpec{
				{name: "x", kind: "number", desc: "Target X", required: true},
				{name: "y", kind: "number", desc: "Target Y", required: true},
				{name: "z", kind: "number", desc: "Target Z", required: true},
			},
		},
		{
			name:  "minecraft_mine",
			title: "Mine a block",
			desc:  "Mine the block at the given coordinates.",
			op:    "mine",
			args: []argSpec{
				{name: "x", kind: "number", desc: "Block X", required: true},
				{name: "y", kind: "number", desc: "Block Y", required: true},
				{name: "z", kind: "number", desc: "Block Z", required: true},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 15000)"},
			},
		},
		{
			name:  "minecraft_mine_nearest",
			title: "Mine the nearest block of a kind",
			desc:  "Mine the nearest block of the given type (for example coal_ore or oak_log).",
			op:    "mine_nearest",
			args: []argSpec{
				{name: "block", kind: "string", desc: "Block type to mine", required: true},
				{name: "radius", kind: "number", desc: "Search radius in blocks (default 12)"},
				{name: "count", kind: "number", desc: "How many blocks to mine (default 1, max 16)"},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 15000)"},
			},
		},
		{
			name:  "minecraft_place",
			title: "Place a block",
			desc:  "Place a held block at the given position, against one of its neighbours.",
			op:    "place",
			args: []argSpec{
				{name: "block", kind: "string", desc: "Block type to place (must be in the inventory)", required: true},
				{name: "x", kind: "number", desc: "Block X", required: true},
				{name: "y", kind: "number", desc: "Block Y", required: true},
				{name: "z", kind: "number", desc: "Block Z", required: true},
			},
		},
		{
			name:  "minecraft_dig_down",
			title: "Dig straight down",
			desc:  "Dig straight down, for example to reach ores or to escape a hole.",
			op:    "dig_down",
			args: []argSpec{
				{name: "depth", kind: "number", desc: "How many blocks deep (default 1, max 10)"},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 15000)"},
			},
		},
		{
			name:  "minecraft_inventory",
			title: "Show the inventory",
			desc:  "List the items the AI player carries and which one is in hand.",
			op:    "inventory",
		},
		{
			name:  "minecraft_hold",
			title: "Hold an item",
			desc:  "Equip an item from the inventory into the main hand.",
			op:    "hold",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item name to hold", required: true},
			},
		},
		{
			name:  "minecraft_equip",
			title: "Put on armour",
			desc:  "Equip the best armour and the shield from the inventory. The AI player dies at night without armour.",
			op:    "equip",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item to equip (default: the best armour and shield)"},
			},
		},
		{
			name:  "minecraft_use_item",
			title: "Use the held item",
			desc:  "Use the held item: eat food, place a block or draw a bow.",
			op:    "use_item",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item to use (optional, defaults to the held item)"},
				{name: "eat", kind: "boolean", desc: "Eat the item instead of using it"},
			},
		},
		{
			name:  "minecraft_attack",
			title: "Attack a mob",
			desc:  "Attack the nearest mob, or the named target if given.",
			op:    "attack",
			args: []argSpec{
				{name: "target", kind: "string", desc: "Name of the entity to attack"},
			},
		},
		{
			name:  "minecraft_craft",
			title: "Craft an item",
			desc:  "Craft an item from the inventory. Stand on a crafting table for 3x3 recipes.",
			op:    "craft",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item to craft", required: true},
				{name: "count", kind: "number", desc: "How many to craft (default 1, max 64)"},
				{name: "timeout", kind: "number", desc: "Give up after this many milliseconds (default 20000)"},
			},
		},
		{
			name:  "minecraft_drop",
			title: "Drop an item",
			desc:  "Drop items from the AI player's inventory on the ground.",
			op:    "drop",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item to drop", required: true},
				{name: "count", kind: "number", desc: "How many to drop (default 1)"},
			},
		},
		{
			name:  "minecraft_teleport",
			title: "Teleport the AI player",
			desc:  "Teleport the AI player to a position. The bot is an operator on the local server.",
			op:    "teleport",
			args: []argSpec{
				{name: "x", kind: "number", desc: "Target X", required: true},
				{name: "y", kind: "number", desc: "Target Y", required: true},
				{name: "z", kind: "number", desc: "Target Z", required: true},
			},
		},
		{
			name:  "minecraft_give_self",
			title: "Give the AI player an item",
			desc:  "Give items to the AI player. The bot is an operator on the local server.",
			op:    "give_self",
			args: []argSpec{
				{name: "item", kind: "string", desc: "Item name or minecraft id", required: true},
				{name: "count", kind: "number", desc: "How many (default 1)"},
			},
		},
		{
			name:  "minecraft_set_time",
			title: "Set the world time",
			desc:  "Set the world time to day, night or a numeric tick value.",
			op:    "set_time",
			args: []argSpec{
				{name: "time", kind: "string", desc: "day, night or a number of ticks"},
			},
		},
		{
			name:  "minecraft_autopilot_start",
			title: "Start the autopilot",
			desc:  "Let the AI player play by itself: it observes the world and picks the next action with a local opencode session.",
			op:    "autopilot_start",
			args: []argSpec{
				{name: "goal", kind: "string", desc: "What the bot should try to achieve, for example 'collect 20 wood'"},
				{name: "model", kind: "string", desc: "Model to think with, as provider/model (for example lmstudio/qwen3-coder-30b)"},
			},
		},
		{
			name:  "minecraft_autopilot_stop",
			title: "Stop the autopilot",
			desc:  "Stop the self-playing loop.",
			op:    "autopilot_stop",
		},
		{
			name:  "minecraft_autopilot_status",
			title: "Autopilot status",
			desc:  "Whether the autopilot runs, which model it uses, how many steps it took and the last action.",
			op:    "autopilot_status",
		},
		{
			name:  "minecraft_server_start",
			title: "Start the Minecraft server",
			desc:  "Start the local Paper server (127.0.0.1:25565) with its console FIFO.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				pid, err := s.paper.Start()
				if err != nil {
					return nil, err
				}
				return map[string]any{"started": true, "pid": pid}, nil
			},
		},
		{
			name:  "minecraft_server_stop",
			title: "Stop the Minecraft server",
			desc:  "Stop the local Paper server.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				if err := s.paper.Stop(); err != nil {
					return nil, err
				}
				return map[string]any{"stopped": true}, nil
			},
		},
		{
			name:  "minecraft_server_status",
			title: "Minecraft server status",
			desc:  "Whether the Paper server process runs, its pid, uptime and whether the port answers.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				return s.paper.Status(), nil
			},
		},
		{
			name:  "minecraft_server_logs",
			title: "Read the server log",
			desc:  "Last lines of the Paper server log.",
			handler: func(s *Server, args map[string]any) (any, error) {
				lines := intArg(args, "lines", 40)
				out, err := s.paper.Logs(lines)
				if err != nil {
					return nil, err
				}
				return map[string]any{"lines": out}, nil
			},
			args: []argSpec{
				{name: "lines", kind: "number", desc: "How many lines to return (default 40)"},
			},
		},
		{
			name:  "minecraft_server_console",
			title: "Run a server console command",
			desc:  "Run a command in the Paper server console, for example 'op AIBot' or 'time set day'. Returns the console output.",
			handler: func(s *Server, args map[string]any) (any, error) {
				command := strings.TrimSpace(strArg(args, "command", ""))
				if command == "" {
					return nil, fmt.Errorf("command is required")
				}
				out, err := s.paper.Console(command)
				if err != nil {
					return nil, err
				}
				return map[string]any{"command": command, "output": out}, nil
			},
			args: []argSpec{
				{name: "command", kind: "string", desc: "Console command without the leading slash", required: true},
			},
		},
		{
			name:  "minecraft_bot_start",
			title: "Start the AI player",
			desc:  "Start the mineflayer bot daemon that plays on the server.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				pid, err := s.daemon.Start()
				if err != nil {
					return nil, err
				}
				return map[string]any{"started": true, "pid": pid}, nil
			},
		},
		{
			name:  "minecraft_bot_stop",
			title: "Stop the AI player",
			desc:  "Stop the mineflayer bot daemon.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				if err := s.daemon.Stop(); err != nil {
					return nil, err
				}
				return map[string]any{"stopped": true}, nil
			},
		},
		{
			name:  "minecraft_bot_status",
			title: "AI player status",
			desc:  "Whether the bot daemon runs and whether its control socket answers.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				return s.daemon.Status(), nil
			},
		},
		{
			name:  "minecraft_doctor",
			title: "Diagnose the setup",
			desc:  "Check the whole local setup: java, node, paper jar, server process, bot daemon, port and opencode server.",
			handler: func(s *Server, _ map[string]any) (any, error) {
				return s.Doctor(), nil
			},
		},
	}
}

// Doctor inspects every moving part of the local setup.
func (s *Server) Doctor() map[string]any {
	out := map[string]any{}
	checks := []struct {
		name string
		run  func() (bool, string)
	}{
		{"java", func() (bool, string) {
			out, err := execLookPath(s.cfg.JavaBin)
			return err == nil, out
		}},
		{"node", func() (bool, string) {
			out, err := execLookPath("node")
			return err == nil, out
		}},
		{"paperJar", func() (bool, string) {
			st, err := os.Stat(s.cfg.PaperJar)
			if err != nil {
				return false, err.Error()
			}
			return true, fmt.Sprintf("%s (%d bytes)", s.cfg.PaperJar, st.Size())
		}},
		{"eula", func() (bool, string) {
			raw, err := os.ReadFile(filepath.Join(s.cfg.ServerDir, "eula.txt"))
			if err != nil {
				return false, err.Error()
			}
			return strings.Contains(string(raw), "eula=true"), strings.TrimSpace(string(raw))
		}},
	}
	results := map[string]any{}
	for _, c := range checks {
		ok, detail := c.run()
		results[c.name] = map[string]any{"ok": ok, "detail": detail}
	}
	out["checks"] = results
	out["server"] = s.paper.Status()
	out["daemon"] = s.daemon.Status()
	out["opencode"] = map[string]any{
		"base":  opencodeBase(),
		"alive": opencodeAlive(),
	}
	return out
}

func opencodeBase() string {
	if v := os.Getenv("MC_LLM_BASE_URL"); v != "" {
		return v
	}
	return "http://127.0.0.1:4096"
}

func opencodeAlive() bool {
	base := strings.TrimSuffix(opencodeBase(), "/")
	client := &httpClient{timeout: 2 * time.Second}
	resp, err := client.get(base + "/global/health")
	if err != nil {
		return false
	}
	return strings.Contains(resp, "healthy")
}

func execLookPath(bin string) (string, error) {
	if bin == "" {
		return "", fmt.Errorf("empty binary name")
	}
	if !strings.ContainsRune(bin, os.PathSeparator) {
		found, err := lookPath(bin)
		if err != nil {
			return "", err
		}
		return found, nil
	}
	return bin, nil
}
