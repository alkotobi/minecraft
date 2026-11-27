# minecraft — local Paper server + mineflayer AI co-op player

A completely local Minecraft 26.1.2 Paper server (offline mode, `127.0.0.1`)
and a mineflayer bot that plays on it. The Go binary speaks MCP so an AI
client (opencode, Claude, …) can play co-op, and it manages both the server
and the bot.

```
┌──────────────┐   MCP (stdio / http://127.0.0.1:7331/mcp)   ┌────────────────┐
│  AI client   │ ───────────────────────────────────────────▶ │ minecraft-tool │
└──────────────┘                                              │    (Go)        │
                                                               └───────┬────────┘
                                                        JSON lines        │
                                                               ┌───────▼────────┐
                                                               │  bot daemon    │
                                                               │  (Node.js)     │
                                                               └───────┬────────┘
                                                            Minecraft      │
                                                               ┌───────▼────────┐
                                                               │ Paper 26.1.2   │
                                                               │ 127.0.0.1:25565│
                                                               └────────────────┘
```

## Layout

| Path | What |
|---|---|
| `server/` | Paper jar, `server.properties`, `eula.txt`, world, `logs/latest.log`, `console.in` (FIFO) |
| `bot/` | Node mineflayer daemon, control socket on `127.0.0.1:7332` |
| `go/` | Go source (module `minecraft`) |
| `bin/minecraft-tool` | the built binary |
| `logs/` | pid files and daemon logs |

## Quick start

```bash
make build          # -> bin/minecraft-tool
make doctor         # check java, node, the jar, the server, the bot, opencode
bin/minecraft-tool server start     # start Paper (127.0.0.1:25565)
bin/minecraft-tool bot start        # start the mineflayer bot ("AIBot")
bin/minecraft-tool mcp              # MCP server on stdio
bin/minecraft-tool mcp-http         # MCP server on http://127.0.0.1:7331/mcp
```

The server is offline mode: join with any name from a **26.1.x** client
(TLauncher). The bot is an operator, so `minecraft_teleport` and
`minecraft_give_self` work.

## The MCP tools

All tools are prefixed `minecraft_`:

- **World**: `status`, `players`, `say`, `chat_log`, `observe`, `map`
- **Moving**: `look`, `move_to`, `move_to_player`, `follow`, `stop`
- **Building**: `mine`, `mine_nearest`, `place`, `dig_down`, `craft`, `drop`
- **Items**: `inventory`, `hold`, `use_item`, `attack`
- **Ops**: `teleport`, `give_self`, `set_time`
- **Autopilot**: `autopilot_start`, `autopilot_stop`, `autopilot_status`
- **Services**: `server_start`, `server_stop`, `server_status`, `server_logs`,
  `server_console`, `bot_start`, `bot_stop`, `bot_status`, `doctor`

## Three ways to play

1. **Co-pilot** — an AI client drives the bot through the MCP tools while a
   human plays in the same world.
2. **Autopilot** — the bot plays alone: `minecraft_autopilot_start` makes it
   observe the world and pick the next action with a local opencode session
   (`MC_LLM_BASE_URL`, default `http://127.0.0.1:4096`).
3. **`opencode run`** — an opencode agent with the `minecraft` MCP server
   attached plays on its own.

## Manual operation

```bash
cd bot && node src/cli.js status '{}'
cd bot && node src/cli.js observe '{"radius":8}'
cd bot && node src/cli.js move_to '{"x":120,"y":70,"z":120,"timeout":30000}'
```

Console commands for the server:

```bash
echo "say hello" > server/console.in
bin/minecraft-tool server console "op AIBot"
```

## Notes

- Movement needs the `player_input` bridge in `bot/src/input.js`: since
  protocol 775 the server validates movement against those flags, and
  mineflayer only sends the packet for sneak.
- The world is the user's world. `give_self` and `teleport` are operator
  powers — use them sparingly and never wipe anything.
