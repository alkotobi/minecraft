'use strict'

// Autopilot: the bot plays by itself, driven by a local opencode server.
//
// Loop: build an observation -> ask the model for one action -> execute it ->
// repeat. The opencode session keeps the history, so the AI remembers what it
// already did. The brain is a plain HTTP call to `opencode serve`, which means
// it uses whatever provider/model opencode is already logged into.

const { spawn } = require('child_process')
const path = require('path')

const cfg = require('./config')
const log = require('./log')
const { registry } = require('./actions')
const { ACTION_ARGS } = require('./schema')
const observe = require('./observe')

const state = {
  running: false,
  goal: '',
  sessionId: null,
  model: null,
  steps: 0,
  lastAction: null,
  lastError: null,
  startedAt: null,
}

let timer = null
let botRef = null

async function httpJson(method, path_, body) {
  const url = cfg.opencodeBase.replace(/\/$/, '') + path_
  const headers = { 'Content-Type': 'application/json' }
  if (cfg.opencodePassword) {
    const token = Buffer.from(`opencode:${cfg.opencodePassword}`).toString('base64')
    headers.Authorization = `Basic ${token}`
  }
  const res = await fetch(url, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const text = await res.text()
  if (!res.ok) throw new Error(`opencode server ${method} ${path_} -> ${res.status}: ${text.slice(0, 200)}`)
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return text
  }
}

async function serverHealthy() {
  try {
    const h = await httpJson('GET', '/global/health')
    return Boolean(h && h.healthy)
  } catch {
    return false
  }
}

// The opencode server is a separate process; start it on demand so the
// autopilot works even when no opencode TUI is running.
async function ensureServer() {
  if (await serverHealthy()) return true
  const port = Number(new URL(cfg.opencodeBase).port || 4096)
  log.info(`starting opencode server on port ${port}`)
  const out = path.join(cfg.projectDir, 'bot', 'logs')
  const child = spawn('opencode', ['serve', '--port', String(port), '--hostname', '127.0.0.1'], {
    cwd: cfg.projectDir,
    detached: true,
    stdio: ['ignore', 'ignore', 'ignore'],
  })
  child.unref()
  for (let i = 0; i < 30; i++) {
    await sleep(1000)
    if (await serverHealthy()) return true
  }
  throw new Error('opencode server did not become healthy')
}

async function pickModel(requested) {
  if (requested) {
    const [providerID, ...rest] = String(requested).split('/')
    if (providerID && rest.length) {
      return { providerID, modelID: rest.join('/') }
    }
  }
  if (cfg.opencodeModel) {
    const [providerID, ...rest] = cfg.opencodeModel.split('/')
    return { providerID, modelID: rest.join('/') }
  }
  const providers = await httpJson('GET', '/provider')
  const connected = providers?.connected || []
  const defaults = providers?.default || {}
  const preferred =
    connected.find((p) => p === 'lmstudio') || connected.find((p) => p === 'opencode') || connected[0]
  if (!preferred) throw new Error('no provider connected in opencode')
  return { providerID: preferred, modelID: defaults[preferred] }
}

function actionCatalogue() {
  return [...registry.values()].map((a) => {
    const args = (ACTION_ARGS[a.name] || []).map(
      (x) => `    - ${x.name} (${x.type}${x.required ? ', required' : ''}): ${x.description}`,
    )
    return [`  ${a.name}: ${a.description}`, ...args].join('\n')
  }).join('\n')
}

function systemPrompt() {
  return [
    'You are the AI player in a local Minecraft survival world, playing alongside a human player.',
    'You receive an observation of the world and must choose the single next action.',
    'Reply with ONE JSON object and nothing else. No markdown, no commentary, no code fences.',
    'Format: {"op": "<action name>", "args": { ... }}',
    'Rules:',
    '  - Only use the actions listed below.',
    '  - Use the exact action names and argument names.',
    '  - Keep the goal in mind, and talk to the human with the "say" action when it helps.',
    '  - Prefer small, safe steps (walk before mining, mine before building).',
    '  - Stay alive: wear armour with "equip", eat with "use_item", and fight back with',
    '    "attack" when a hostile mob is close. Never walk around at night without armour.',
    'Available actions:',
    actionCatalogue(),
  ].join('\n')
}

function parseAction(text) {
  if (!text) throw new Error('empty response')
  const cleaned = text.replace(/```json/gi, '').replace(/```/g, '').trim()
  const start = cleaned.indexOf('{')
  const end = cleaned.lastIndexOf('}')
  if (start < 0 || end <= start) throw new Error('no JSON object in response')
  const obj = JSON.parse(cleaned.slice(start, end + 1))
  const op = obj.op || obj.action || obj.name
  const args = obj.args || obj.arguments || {}
  if (!op) throw new Error('response has no action name')
  return { op: String(op), args: args && typeof args === 'object' ? args : {} }
}

function extractText(reply) {
  const payload = Array.isArray(reply) ? reply[0] : reply
  const parts = payload?.parts || []
  return parts
    .filter((p) => p.type === 'text' && typeof p.text === 'string')
    .map((p) => p.text)
    .join('\n')
    .trim()
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

async function step() {
  if (!state.running) return
  try {
    const snapshot = observe.snapshot(botRef, { radius: 12 })
    const userMessage = [
      `GOAL: ${state.goal || 'play nicely with the human player'}`,
      `STEP: ${state.steps + 1}`,
      state.lastAction ? `PREVIOUS ACTION: ${JSON.stringify(state.lastAction)}` : '',
      `OBSERVATION: ${JSON.stringify(snapshot)}`,
      'Reply with the next action as a single JSON object.',
    ].filter(Boolean).join('\n')

    const reply = await httpJson('POST', `/session/${state.sessionId}/message`, {
      model: state.model,
      system: systemPrompt(),
      parts: [{ type: 'text', text: userMessage }],
    })
    const text = extractText(reply)
    const action = parseAction(text)
    if (!registry.has(action.op)) throw new Error(`unknown action ${action.op}`)
    const result = await registry.get(action.op).run(botRef, action.args)
    state.steps += 1
    state.lastAction = { op: action.op, args: action.args, result }
    state.lastError = null
    log.info('action', { op: action.op, args: action.args })
  } catch (err) {
    state.lastError = err.message || String(err)
    state.steps += 1
    log.error('autopilot step failed', state.lastError)
  }
  if (state.running) {
    timer = setTimeout(step, cfg.autopilotIntervalMs)
    timer.unref?.()
  }
}

async function start(bot, args = {}) {
  if (state.running) return status()
  botRef = bot
  state.goal = args.goal || cfg.autopilotGoal || ''
  state.startedAt = Date.now()
  state.steps = 0
  state.lastAction = null
  state.lastError = null

  await ensureServer()
  state.model = await pickModel(args.model)
  const session = await httpJson('POST', '/session', { title: `minecraft autopilot ${new Date().toISOString()}` })
  state.sessionId = session.id
  state.running = true
  log.info('autopilot started', { goal: state.goal, model: state.model, session: state.sessionId })
  timer = setTimeout(step, 500)
  timer.unref?.()
  return status()
}

function stop() {
  if (timer) clearTimeout(timer)
  timer = null
  const wasRunning = state.running
  state.running = false
  log.info('autopilot stopped')
  return { stopped: wasRunning, ...status() }
}

function status() {
  return {
    running: state.running,
    goal: state.goal,
    sessionId: state.sessionId,
    model: state.model,
    steps: state.steps,
    lastAction: state.lastAction,
    lastError: state.lastError,
    opencodeBase: cfg.opencodeBase,
    uptimeSeconds: state.startedAt ? Math.round((Date.now() - state.startedAt) / 1000) : 0,
  }
}

module.exports = { start, stop, status }
