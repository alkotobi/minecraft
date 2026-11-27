# AGENTS.md — minecraft (read before editing this folder)

A **local** Minecraft 26.1.2 Paper server plus an AI co-op player. Two parts:

- `server/` — the Paper server (jar, `server.properties`, `eula.txt`, world, logs)
- `bot/` — a Node.js [mineflayer](https://github.com/PrismarineJS/mineflayer) bot
  that plays on that server, driven by a JSON-lines control socket
- `go/` — the Go toolbox: `bin/minecraft-tool` speaks MCP (`minecraft_*` tools)
  and manages the server and the bot daemon

## Hard rules

1. **Localhost only.** The server binds `127.0.0.1`, `online-mode=false`,
   `spawn-protection=0`. Never expose it to the LAN or the internet.
2. **Do not touch the user's other Minecraft install.** The user also runs
   "All of Create Aeronautics" (MC 1.21.1, NeoForge) locally — that is a
   separate client and a separate world. This folder only ever manages the
   Paper server in `server/`.
3. **stdout is payload, stderr is diagnostics.** The MCP server speaks JSON-RPC
   on stdout; every log line goes to stderr or a log file. Never print to
   stdout from the Go code except the JSON-RPC frames themselves.
4. **Business errors are not transport errors.** In `mcpserver`, a tool that
   fails for a normal reason (server down, no such player) must return
   `replyErr(err), nil` so the text becomes `Error: <message>` instead of a
   JSON-RPC error object.
5. **Files stay under 800 lines** (`make check-lines` enforces it). Split into
   a new package before exceeding.
6. **The movement fix lives in `bot/src/input.js`.** Since protocol 775 the
   server validates movement against the `player_input` flags, and mineflayer
   only sends that packet for sneak. The bot therefore writes a complete
   `player_input` every `physicsTick`. Never remove `input.install(bot)` from
   `bot/src/daemon.js` — without it the bot freezes in place while the server
   rejects every position packet.
7. **Flag order for `player_input` is fixed:** forward, backward, left, right,
   jump, shift, sprint. mineflayer names `back`/`sneak` map to
   `backward`/`shift`.
8. **The world is the user's world.** `minecraft_give_self` and
   `minecraft_teleport` are operator powers on the local server. Use them
   sparingly and never wipe the world or reset the spawn area.

## Verification

```bash
make check      # gofmt + go vet + go test ./... + line cap
make build      # bin/minecraft-tool
make doctor     # java, node, paper jar, eula, server, bot, opencode
```

The Node side has no test runner; verify bot behaviour through the CLI:

```bash
cd bot && node src/cli.js status '{}'
cd bot && node src/cli.js observe '{"radius":6}'
```

## Layout

- `go/cmd/minecraft-tool/` — CLI dispatch (`mcp`, `mcp-http`, `server`, `bot`, `doctor`, `call`)
- `go/internal/config/` — env-driven configuration + paths
- `go/internal/mcpserver/` — mcp-go tools (`tools.go` = the tool table, `server.go` = wiring)
- `go/internal/botclient/` — JSON-lines client for the bot daemon
- `go/internal/mcserver/` — Paper process management, FIFO console, logs
- `go/internal/botdaemon/` — mineflayer daemon process management
- `go/internal/runtime/` — process start/stop with pid files
- `bot/src/daemon.js` — mineflayer client + control server on 127.0.0.1:7332
- `bot/src/input.js` — the `player_input` bridge (movement fix)
- `bot/src/actions.js` — the action registry the MCP tools map onto
- `bot/src/observe.js` — perception snapshots, ASCII map, inventory
- `bot/src/autopilot.js` — opencode-server backed self-play loop
- `bot/src/cli.js` — manual operation from the shell
- `server/start.sh` — legacy launcher (the Go tool now owns the server)

## Ports and files

| Thing | Where |
|---|---|
| Paper server | `127.0.0.1:25565` |
| Bot control socket | `127.0.0.1:7332` (JSON lines) |
| MCP over HTTP | `127.0.0.1:7331/mcp` |
| Paper jar | `server/paper-26.1.2-74.jar` |
| Paper log | `server/logs/latest.log` |
| Console FIFO | `server/console.in` |
| Bot log | `logs/bot.log` |
| FIFO holder log | `logs/fifo-holder.log` |
| pid files | `logs/server.pid`, `logs/fifo-holder.pid`, `logs/bot.pid` |

## Env overrides

| Variable | Default | Meaning |
|---|---|---|
| `MINECRAFT_HOME` | repo root | project root |
| `MINECRAFT_PAPER_JAR` | `server/paper-26.1.2-74.jar` | Paper jar |
| `MINECRAFT_BOT_HOST` / `MINECRAFT_BOT_PORT` | `127.0.0.1` / `7332` | bot control socket |
| `MINECRAFT_MCP_ADDR` / `MINECRAFT_MCP_PATH` | `127.0.0.1:7331` / `/mcp` | HTTP MCP |
| `MINECRAFT_BOT_NAME` | `AIBot` | in-game name |
| `MINECRAFT_VERSION` | `26.1` | protocol version |
| `MINECRAFT_JAVA` | `java` | java binary |
| `MC_LLM_BASE_URL` | `http://127.0.0.1:4096` | opencode server for the autopilot |
| `MC_LLM_MODEL` | auto | `provider/model` the autopilot thinks with |
