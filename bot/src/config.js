'use strict'

// Configuration for the bot daemon. Everything is env-driven so the Go side can
// start the daemon with the exact same values it uses for the MCP tools.

const path = require('path')

function str(name, def) {
  const v = process.env[name]
  return v === undefined || v === '' ? def : v
}

function int(name, def) {
  const v = process.env[name]
  if (v === undefined || v === '') return def
  const n = Number.parseInt(v, 10)
  return Number.isFinite(n) ? n : def
}

function bool(name, def) {
  const v = process.env[name]
  if (v === undefined || v === '') return def
  return v === '1' || v.toLowerCase() === 'true' || v.toLowerCase() === 'yes'
}

module.exports = {
  host: str('MC_HOST', '127.0.0.1'),
  port: int('MC_PORT', 25565),
  botName: str('MC_BOT_NAME', 'AIBot'),
  version: str('MC_VERSION', '26.1'),

  daemonHost: str('MC_DAEMON_HOST', '127.0.0.1'),
  daemonPort: int('MC_DAEMON_PORT', 7332),

  // Project root (…/minecraft) — used as the opencode workspace for autopilot.
  projectDir: str('MC_PROJECT_DIR', path.resolve(__dirname, '..', '..')),

  // The AI brain: a local opencode server (opencode serve).
  opencodeBase: str('MC_LLM_BASE_URL', 'http://127.0.0.1:4096'),
  opencodeModel: str('MC_LLM_MODEL', ''),
  opencodePassword: str('OPENCODE_SERVER_PASSWORD', ''),

  autopilotGoal: str('MC_AUTOPILOT_GOAL', ''),
  autopilotIntervalMs: int('MC_AUTOPILOT_INTERVAL_MS', 8000),
  autopilotAutoStart: bool('MC_AUTOPILOT_AUTOSTART', false),
}
