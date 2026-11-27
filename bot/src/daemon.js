'use strict'

// Bot daemon: owns the single mineflayer client and exposes it on a local
// JSON-lines TCP socket (127.0.0.1:7332). The Go MCP server is a thin client
// of this socket, so every MCP transport drives the same bot session.

const net = require('net')
const mineflayer = require('mineflayer')
const { pathfinder, Movements } = require('mineflayer-pathfinder')

const cfg = require('./config')
const log = require('./log')
const input = require('./input')
const { registry } = require('./actions')
const autopilot = require('./autopilot')

let bot = null
let shuttingDown = false
let reconnectTimer = null

function setupPathfinder(b) {
  b.loadPlugin(pathfinder)
  const moves = new Movements(b)
  moves.canDig = true
  moves.allow1by1towers = true
  moves.allowParkour = false
  moves.allowSprinting = false
  b.pathfinder.setMovements(moves)
  // The path shortcut lets the bot cut corners diagonally; with a 0.6 wide
  // body it then walks into the corner of a block and gets stuck. Keep every
  // waypoint so jumps and steps are actually performed.
  b.pathfinder.enablePathShortcut = false
  log.info('pathfinder ready')
}

function senderName(msg, sender) {
  try {
    if (msg && msg.sender && msg.sender.name) return String(msg.sender.name)
    if (msg && msg.sender && msg.sender.player) return String(msg.sender.player)
    if (sender && sender.senderName) {
      const parsed = JSON.parse(sender.senderName)
      if (parsed && parsed.name) return String(parsed.name)
    }
  } catch {
    /* fall through */
  }
  return 'system'
}

function createBot() {
  log.info(`connecting ${cfg.botName} -> ${cfg.host}:${cfg.port} (version ${cfg.version})`)
  bot = mineflayer.createBot({
    host: cfg.host,
    port: cfg.port,
    username: cfg.botName,
    version: cfg.version,
    auth: 'offline',
    checkTimeoutInterval: 120000,
    respawn: true,
  })
  bot.__startedAt = Date.now()
  bot.chatLog = []
  input.install(bot)

  bot.on('spawn', () => {
    log.info('spawned', { position: bot.entity.position, gameMode: bot.game?.gameMode })
    try {
      setupPathfinder(bot)
    } catch (err) {
      log.error('pathfinder setup failed', err.message)
    }
    bot.on('path_update', (path) => log.info('path found', { length: path.length }))
    bot.on('goal_reached', () => log.info('goal reached'))
    bot.on('path_stop', () => log.info('path stopped'))
    bot.on('path_reset', (reason) => log.warn('path reset', String(reason)))
    if (cfg.autopilotAutoStart && cfg.autopilotGoal) {
      autopilot.start(bot, { goal: cfg.autopilotGoal }).catch((err) => log.error('autopilot autostart failed', err.message))
    }
  })

  bot.on('message', (msg, position, sender) => {
    const text = msg && typeof msg.toString === 'function' ? msg.toString() : String(msg)
    bot.chatLog.push({
      ts: Date.now(),
      from: senderName(msg, sender),
      position: position || 'chat',
      message: text.slice(0, 500),
    })
    if (bot.chatLog.length > 200) bot.chatLog.splice(0, bot.chatLog.length - 200)
  })

  bot.on('kicked', (reason) => log.warn('kicked', String(reason)))
  bot.on('death', () => {
    log.warn('died — respawning (the inventory was dropped where it fell)')
    try {
      bot.respawn()
    } catch (err) {
      log.error('respawn failed', err.message)
    }
  })
  bot.on('respawn', () => log.info('respawned'))
  bot.on('end', (reason) => {
    log.warn('disconnected', String(reason))
    scheduleReconnect()
  })
  bot.on('error', (err) => log.error('client error', err.message))
  bot.on('login', () => log.info('logged in'))
}

function scheduleReconnect() {
  if (shuttingDown) return
  if (reconnectTimer) return
  reconnectTimer = setTimeout(() => {
    reconnectTimer = null
    log.info('reconnecting')
    try {
      createBot()
    } catch (err) {
      log.error('reconnect failed', err.message)
      scheduleReconnect()
    }
  }, 5000)
  reconnectTimer.unref?.()
}

async function dispatch(op, args) {
  switch (op) {
    case 'ping':
      return { pong: true, connected: Boolean(bot && bot.entity) }
    case 'actions':
      return {
        actions: [...registry.values()].map((a) => ({ name: a.name, description: a.description })),
      }
    case 'autopilot_start': {
      const result = await autopilot.start(bot, args || {})
      return result
    }
    case 'autopilot_stop':
      return autopilot.stop()
    case 'autopilot_status':
      return autopilot.status()
    default:
      break
  }
  const action = registry.get(op)
  if (!action) throw new Error(`unknown op: ${op}`)
  if (!bot) throw new Error('bot is not created yet')
  return action.run(bot, args || {})
}

function handleLine(line) {
  let req
  try {
    req = JSON.parse(line)
  } catch (err) {
    return { id: null, ok: false, error: `invalid JSON: ${err.message}` }
  }
  return dispatch(req.op, req.args)
    .then((result) => ({ id: req.id ?? null, ok: true, result }))
    .catch((err) => ({ id: req.id ?? null, ok: false, error: err.message || String(err) }))
}

function startControlServer() {
  const server = net.createServer((socket) => {
    socket.setEncoding('utf8')
    let buffer = ''
    socket.on('data', (chunk) => {
      buffer += chunk
      let idx
      while ((idx = buffer.indexOf('\n')) >= 0) {
        const line = buffer.slice(0, idx).trim()
        buffer = buffer.slice(idx + 1)
        if (!line) continue
        handleLine(line).then((reply) => {
          try {
            socket.write(JSON.stringify(reply) + '\n')
          } catch (err) {
            log.error('write failed', err.message)
          }
        })
      }
    })
    socket.on('error', (err) => log.warn('socket error', err.message))
  })
  server.listen(cfg.daemonPort, cfg.daemonHost, () => {
    log.info(`control socket listening on ${cfg.daemonHost}:${cfg.daemonPort}`)
  })
  server.on('error', (err) => {
    log.error('control socket failed', err.message)
    process.exit(1)
  })
  return server
}

function shutdown(signal) {
  if (shuttingDown) return
  shuttingDown = true
  log.info(`shutting down (${signal})`)
  autopilot.stop()
  try {
    bot?.quit('daemon shutdown')
  } catch {
    /* ignore */
  }
  process.exit(0)
}

process.on('SIGTERM', () => shutdown('SIGTERM'))
process.on('SIGINT', () => shutdown('SIGINT'))

startControlServer()
createBot()
