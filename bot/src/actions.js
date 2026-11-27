'use strict'

// The bot's verbs. Every action is a pure-ish function of (bot, args) that
// returns a JSON-serialisable result; the daemon dispatches them over the local
// control socket and the MCP server exposes them as minecraft_* tools.

const { Vec3 } = require('vec3')
const observe = require('./observe')

const registry = new Map()

function define(name, description, run) {
  registry.set(name, { name, description, run })
}

function withTimeout(promise, ms, label) {
  let timer
  const timeout = new Promise((_, reject) => {
    timer = setTimeout(() => reject(new Error(`${label} timed out after ${ms}ms`)), ms)
  })
  return Promise.race([promise, timeout]).finally(() => clearTimeout(timer))
}

function assertReady(bot) {
  if (!bot.entity) throw new Error('bot is not spawned yet')
}

// Pathfinding helper: cancels any navigation that is still running (a timed out
// goto keeps the pathfinder walking towards the old goal otherwise), then
// navigates and always leaves the bot in a clean state.
async function navigate(bot, goal, timeoutMs, label) {
  if (bot.pathfinder) bot.pathfinder.setGoal(null)
  await new Promise((resolve) => setTimeout(resolve, 50))
  try {
    await withTimeout(bot.pathfinder.goto(goal), timeoutMs, label)
  } catch (err) {
    if (bot.pathfinder) bot.pathfinder.setGoal(null)
    bot.clearControlStates()
    // A cancelled goal is a normal race (the pathfinder swaps goals when the
    // player moves), not a failure worth reporting.
    if (String(err && err.message).includes('goal was changed')) {
      return { arrived: false, cancelled: true }
    }
    throw err
  }
}

// 6-neighbour offsets used to find a block we can place against.
const FACES = [
  { dir: new Vec3(0, -1, 0), name: 'down' },
  { dir: new Vec3(0, 1, 0), name: 'up' },
  { dir: new Vec3(0, 0, -1), name: 'north' },
  { dir: new Vec3(0, 0, 1), name: 'south' },
  { dir: new Vec3(-1, 0, 0), name: 'west' },
  { dir: new Vec3(1, 0, 0), name: 'east' },
]

define('status', 'Current bot state: position, health, food, game mode, time, players online.', (bot) => {
  return {
    connected: Boolean(bot.entity),
    username: bot.username,
    server: `${bot.registry?.version?.minecraftVersion || 'unknown'} @ ${bot.game?.serverBrand || 'paper'}`,
    position: bot.entity ? observe.vec(bot.entity.position) : null,
    yaw: bot.entity ? observe.round(bot.entity.yaw, 1) : null,
    pitch: bot.entity ? observe.round(bot.entity.pitch, 1) : null,
    health: bot.health,
    food: bot.food,
    gameMode: bot.game?.gameMode,
    dimension: bot.game?.dimension,
    timeOfDay: bot.time?.timeOfDay,
    raining: bot.isRaining,
    playersOnline: Object.keys(bot.players || {}).length,
    uptimeSeconds: Math.round((Date.now() - bot.__startedAt) / 1000),
  }
})

define('players', 'Other players currently on the server, with distance.', (bot) => {
  assertReady(bot)
  return { players: observe.snapshot(bot, { radius: 1, entityLimit: 0 }).players }
})

define('say', 'Send a chat message to the server.', (bot, args) => {
  const message = String(args.message ?? '').slice(0, 256)
  if (!message) throw new Error('message is required')
  bot.chat(message)
  return { sent: message }
})

define('chat_log', 'Recent in-game chat, oldest first.', (bot, args) => {
  const limit = Number(args.limit) || 30
  const log = bot.chatLog || []
  return { messages: log.slice(-limit) }
})

define('observe', 'Perception snapshot: surroundings, entities, blocks, inventory, recent chat.', (bot, args) => {
  assertReady(bot)
  return observe.snapshot(bot, { radius: Number(args.radius) || 12 })
})

define('map', 'Top-down ASCII map of the area around the bot.', (bot, args) => {
  assertReady(bot)
  return { map: observe.asciiMap(bot, Number(args.radius) || 8) }
})

define('look', 'Turn the bot view: give yaw/pitch, or an entity/block name to look at.', (bot, args) => {
  assertReady(bot)
  if (args.entity || args.player) {
    const target = findEntity(bot, args.entity || args.player)
    if (!target) throw new Error(`no entity named ${args.entity || args.player}`)
    bot.lookAt(target.position.offset(0, target.height ? target.height * 0.6 : 0, 0), true)
    return { lookingAt: target.name || args.entity }
  }
  if (typeof args.yaw !== 'number' || typeof args.pitch !== 'number') {
    throw new Error('look needs yaw and pitch, or an entity name')
  }
  bot.look(args.yaw, args.pitch, true)
  return { yaw: args.yaw, pitch: args.pitch }
})

define('move_to', 'Walk to a block position using pathfinding.', async (bot, args) => {
  assertReady(bot)
  const { x, y, z } = args
  if ([x, y, z].some((v) => typeof v !== 'number')) throw new Error('x, y and z are required')
  stopFollowing(bot)
  const goal = new (require('mineflayer-pathfinder').goals).GoalNear(x, y, z, Number(args.range) || 1)
  await navigate(bot, goal, Number(args.timeout) || 20000, 'move_to')
  return { moved: observe.vec(bot.entity.position), target: { x, y, z } }
})

define('move_to_player', 'Walk to a named player.', async (bot, args) => {
  assertReady(bot)
  const player = findPlayer(bot, args.username)
  if (!player) throw new Error(`player ${args.username} is not online`)
  stopFollowing(bot)
  const goal = new (require('mineflayer-pathfinder').goals).GoalNear(
    player.entity.position.x,
    player.entity.position.y,
    player.entity.position.z,
    Number(args.range) || 2,
  )
  await navigate(bot, goal, Number(args.timeout) || 20000, 'move_to_player')
  return { moved: observe.vec(bot.entity.position), player: args.username }
})

define('follow', 'Continuously follow a player until stopped.', (bot, args) => {
  assertReady(bot)
  const player = findPlayer(bot, args.username)
  if (!player) throw new Error(`player ${args.username} is not online`)
  const goals = require('mineflayer-pathfinder').goals
  bot.__followTarget = player.entity
  bot.pathfinder.setGoal(new goals.GoalFollow(player.entity, Number(args.distance) || 2))
  return { following: args.username }
})

define('stop', 'Stop any movement or following.', (bot) => {
  stopFollowing(bot)
  if (bot.pathfinder) bot.pathfinder.setGoal(null)
  bot.clearControlStates()
  return { stopped: true }
})

define('diagnostics', 'Show movement internals: control state, ground flag, velocity and the surrounding blocks.', (bot) => {
  assertReady(bot)
  const pos = bot.entity.position
  const around = []
  for (const [dx, dz] of [[0, 0], [1, 0], [-1, 0], [0, 1], [0, -1], [1, 1], [-1, -1]]) {
    const p = pos.offset(dx, 0, dz)
    const block = bot.blockAt(p)
    around.push({ at: observe.vec(p), name: block ? block.name : 'unknown' })
  }
  const below = bot.blockAt(pos.offset(0, -1, 0))
  const above = bot.blockAt(pos.offset(0, 1, 0))
  const control = {}
  for (const key of ['forward', 'back', 'left', 'right', 'jump', 'sprint', 'sneak']) {
    control[key] = Boolean(bot.controlState[key])
  }
  return {
    position: observe.vec(pos),
    yaw: observe.round(bot.entity.yaw, 2),
    pitch: observe.round(bot.entity.pitch, 2),
    onGround: Boolean(bot.entity.onGround),
    controlState: control,
    lastInput: bot.__lastInputs || null,
    physicsEnabled: bot.physicsEnabled,
    ticks: bot.__tickCount || 0,
    jumpQueued: Boolean(bot.jumpQueued),
    jumpTicks: bot.jumpTicks,
    collidedH: Boolean(bot.entity.isCollidedHorizontally),
    collidedV: Boolean(bot.entity.isCollidedVertically),
    blockLoaded: Boolean(bot.blockAt(pos)),
    velocity: bot.entity.velocity ? observe.vec(bot.entity.velocity) : null,
    inside: bot.blockAt(pos) ? bot.blockAt(pos).name : 'unknown',
    below: below ? below.name : 'unknown',
    above: above ? above.name : 'unknown',
    neighbours: around,
  }
})

define('jump', 'Jump once.', (bot, args) => {
  assertReady(bot)
  const ms = Math.max(50, Math.min(2000, Number(args.ms) || 150))
  bot.setControlState('jump', true)
  setTimeout(() => bot.setControlState('jump', false), ms)
  return { jumped: true, ms }
})

define('walk', 'Walk in one direction for a moment, without pathfinding.', async (bot, args) => {
  assertReady(bot)
  const yaw = typeof args.yaw === 'number' ? args.yaw : bot.entity.yaw
  const ms = Math.max(100, Math.min(10000, Number(args.ms) || 1000))
  bot.look(yaw, Number(args.pitch) || 0)
  bot.setControlState('forward', true)
  if (args.jump) bot.setControlState('jump', true)
  await new Promise((resolve) => setTimeout(resolve, ms))
  bot.setControlState('forward', false)
  bot.setControlState('jump', false)
  return { walked: observe.vec(bot.entity.position) }
})

define('path_status', 'Check whether a path exists to a position, without moving.', async (bot, args) => {
  assertReady(bot)
  const { x, y, z } = args
  if ([x, y, z].some((v) => typeof v !== 'number')) throw new Error('x, y and z are required')
  const goal = new Vec3(x, y, z)
  const goals = require('mineflayer-pathfinder').goals
  const result = await bot.pathfinder.getPathTo(bot.pathfinder.movements, new goals.GoalBlock(x, y, z), 5000)
  const path = (result && result.path) || []
  if (path.length === 0) {
    return { reachable: false, status: (result && result.status) || 'no_path' }
  }
  return {
    reachable: true,
    status: result.status,
    length: path.length,
    from: observe.vec(bot.entity.position),
    to: observe.vec(path[path.length - 1]),
    steps: path.slice(0, 4).map((m) => ({
      at: observe.vec(m),
      breakBlocks: (m.toBreak || []).map((b) => observe.vec(b)),
      placeBlocks: (m.toPlace || []).map((b) => observe.vec(b)),
    })),
  }
})

function stopFollowing(bot) {
  bot.__followTarget = null
}

define('mine', 'Mine the block at the given coordinates.', async (bot, args) => {
  assertReady(bot)
  const { x, y, z } = args
  if ([x, y, z].some((v) => typeof v !== 'number')) throw new Error('x, y and z are required')
  const pos = new Vec3(x, y, z)
  const block = bot.blockAt(pos)
  if (!block || block.name === 'air') throw new Error(`no block at ${x},${y},${z}`)
  if (!bot.canDigBlock(block)) throw new Error(`cannot reach ${block.name} at ${x},${y},${z}`)
  await withTimeout(bot.dig(block), Number(args.timeout) || 15000, 'mine')
  return { mined: block.name, at: { x, y, z } }
})

define('mine_nearest', 'Mine the nearest block of a given type.', async (bot, args) => {
  assertReady(bot)
  const blockName = String(args.block || '')
  if (!blockName) throw new Error('block name is required')
  const radius = Number(args.radius) || 12
  const count = Math.max(1, Math.min(16, Number(args.count) || 1))
  const mined = []
  for (let i = 0; i < count; i++) {
    const pos = bot.findBlock({ matching: (b) => b.name === blockName, maxDistance: radius })
    if (!pos) break
    const block = bot.blockAt(pos)
    if (!block || !bot.canDigBlock(block)) break
    await withTimeout(bot.dig(block), Number(args.timeout) || 15000, 'mine_nearest')
    mined.push({ name: block.name, at: observe.vec(pos) })
  }
  if (mined.length === 0) throw new Error(`no reachable ${blockName} within ${radius} blocks`)
  return { mined }
})

define('place', 'Place a held block at the given position.', async (bot, args) => {
  assertReady(bot)
  const blockName = String(args.block || '')
  const { x, y, z } = args
  if (!blockName || [x, y, z].some((v) => typeof v !== 'number')) {
    throw new Error('block, x, y and z are required')
  }
  const item = bot.inventory.items().find((i) => i.name === blockName)
  if (!item) throw new Error(`no ${blockName} in inventory`)
  await bot.equip(item, 'hand')
  const target = new Vec3(x, y, z)
  const existing = bot.blockAt(target)
  if (existing && existing.name !== 'air') throw new Error(`${existing.name} already at ${x},${y},${z}`)
  let ref = null
  let face = null
  for (const f of FACES) {
    const candidate = bot.blockAt(target.plus(f.dir))
    if (candidate && candidate.name !== 'air' && candidate.boundingBox === 'block') {
      ref = candidate
      face = f.dir.negate()
      break
    }
  }
  if (!ref) throw new Error(`no solid neighbour to place against at ${x},${y},${z}`)
  await withTimeout(bot.placeBlock(ref, face), Number(args.timeout) || 10000, 'place')
  return { placed: blockName, at: { x, y, z } }
})

define('dig_down', 'Dig straight down (useful to get out of a hole or reach ores).', async (bot, args) => {
  assertReady(bot)
  const depth = Math.max(1, Math.min(10, Number(args.depth) || 1))
  const dug = []
  for (let i = 0; i < depth; i++) {
    const below = bot.blockAt(bot.entity.position.offset(0, -1, 0))
    if (!below || below.name === 'air' || below.name === 'water') break
    if (!bot.canDigBlock(below)) break
    await withTimeout(bot.dig(below), Number(args.timeout) || 15000, 'dig_down')
    dug.push({ name: below.name, at: observe.vec(below.position) })
  }
  return { dug, position: observe.vec(bot.entity.position) }
})

define('inventory', 'List the items the bot is carrying.', (bot) => {
  return { inventory: observe.inventory(bot), held: bot.heldItem ? bot.heldItem.name : null }
})

define('hold', 'Select (equip) an item in the bot hand.', async (bot, args) => {
  assertReady(bot)
  const itemName = String(args.item || '')
  if (!itemName) throw new Error('item name is required')
  const item = bot.inventory.items().find((i) => i.name === itemName)
  if (!item) throw new Error(`no ${itemName} in inventory`)
  await bot.equip(item, 'hand')
  return { holding: item.name }
})

// Armour pieces the bot can wear, mapped to their equipment slot.
const ARMOUR_SLOTS = {
  helmet: 'head',
  chestplate: 'torso',
  leggings: 'legs',
  boots: 'feet',
  turtle_helmet: 'head',
}

define('equip', 'Put on the best armour and shield in the inventory.', async (bot, args) => {
  assertReady(bot)
  const items = bot.inventory.items()
  const equipped = []
  const wanted = args.item ? String(args.item) : null
  if (wanted) {
    const item = items.find((i) => i.name === wanted)
    if (!item) throw new Error(`no ${wanted} in inventory`)
    const slot = ARMOUR_SLOTS[armourKind(wanted)] || 'hand'
    await bot.equip(item, slot)
    return { equipped: [item.name], slot }
  }
  for (const item of items) {
    const slot = ARMOUR_SLOTS[armourKind(item.name)]
    if (!slot) continue
    await bot.equip(item, slot)
    equipped.push(item.name)
  }
  const shield = items.find((i) => i.name === 'shield')
  if (shield && !bot.inventory.slots[45]) {
    await bot.equip(shield, 'off-hand')
    equipped.push('shield')
  }
  return { equipped }
})

// armourKind maps an item name to its armour kind ("helmet", "chestplate", …).
function armourKind(name) {
  for (const kind of Object.keys(ARMOUR_SLOTS)) {
    if (name.endsWith(`_${kind}`)) return kind
  }
  return ''
}

define('use_item', 'Use the held item (eat, place, draw a bow).', async (bot, args) => {
  assertReady(bot)
  if (args.item) {
    const item = bot.inventory.items().find((i) => i.name === String(args.item))
    if (!item) throw new Error(`no ${args.item} in inventory`)
    await bot.equip(item, 'hand')
  }
  if (args.eat) await bot.consume()
  else await bot.activateItem()
  return { used: bot.heldItem ? bot.heldItem.name : null }
})

define('attack', 'Attack the nearest mob, or a named target.', (bot, args) => {
  assertReady(bot)
  const target = args.target ? findEntity(bot, args.target) : nearestMob(bot)
  if (!target) throw new Error('no mob in reach')
  bot.attack(target)
  return { attacked: target.name || target.type }
})

define('craft', 'Craft an item from the bot inventory.', async (bot, args) => {
  assertReady(bot)
  const itemName = String(args.item || '')
  const count = Math.max(1, Math.min(64, Number(args.count) || 1))
  if (!itemName) throw new Error('item name is required')
  const tableBlock = bot.blockAt(bot.entity.position.offset(0, -1, 0))
  const table = tableBlock && tableBlock.name === 'crafting_table' ? tableBlock : null
  const recipes = bot.recipesFor(itemName, null, 1, table)
  if (!recipes || recipes.length === 0) {
    const known = bot.recipesAll(itemName, null, table)
    if (known.length > 0) {
      throw new Error(`cannot craft ${itemName}: the bot is missing the ingredients`)
    }
    throw new Error(`no recipe for ${itemName}${table ? '' : ' (stand on a crafting table for 3x3 recipes)'}`)
  }
  await withTimeout(bot.craft(recipes[0], count, table), Number(args.timeout) || 20000, 'craft')
  return { crafted: itemName, count }
})

define('drop', 'Drop items from the bot inventory.', (bot, args) => {
  const itemName = String(args.item || '')
  const count = Number(args.count) || 1
  const item = bot.inventory.items().find((i) => i.name === itemName)
  if (!item) throw new Error(`no ${itemName} in inventory`)
  bot.toss(item.type, item.metadata, Math.min(count, item.count))
  return { dropped: itemName, count }
})

define('teleport', 'Teleport the bot (needs operator rights on the server).', (bot, args) => {
  const { x, y, z } = args
  if ([x, y, z].some((v) => typeof v !== 'number')) throw new Error('x, y and z are required')
  bot.chat(`/tp @s ${Math.floor(x)} ${Math.floor(y)} ${Math.floor(z)}`)
  return { teleported: { x, y, z } }
})

define('give_self', 'Give the bot an item (needs operator rights).', (bot, args) => {
  const item = String(args.item || '')
  const count = Number(args.count) || 1
  if (!item) throw new Error('item name is required')
  bot.chat(`/give @s ${item} ${count}`)
  return { gave: item, count }
})

define('set_time', 'Set the world time (needs operator rights).', (bot, args) => {
  const time = args.time === 'day' ? 'day' : args.time === 'night' ? 'night' : Math.floor(Number(args.time) || 0)
  bot.chat(`/time set ${time}`)
  return { time }
})

function findPlayer(bot, username) {
  if (!username) return null
  const wanted = String(username).toLowerCase()
  for (const p of Object.values(bot.players || {})) {
    if (!p || !p.entity) continue
    if (p.username.toLowerCase() === wanted) return p
  }
  return null
}

function findEntity(bot, name) {
  const wanted = String(name).toLowerCase()
  for (const e of Object.values(bot.entities || {})) {
    if (!e) continue
    if ((e.name || '').toLowerCase() === wanted || (e.displayName || '').toLowerCase() === wanted) return e
    if (e.username && e.username.toLowerCase() === wanted) return e
  }
  return findPlayer(bot, name)?.entity || null
}

function nearestMob(bot) {
  const pos = bot.entity.position
  let best = null
  let bestDist = 4.5
  for (const e of Object.values(bot.entities || {})) {
    if (!e || !e.position || e.id === bot.entity?.id) continue
    if (e.type === 'player' || e.type === 'item') continue
    const d = observe.distance(pos, e.position)
    if (d < bestDist) {
      bestDist = d
      best = e
    }
  }
  return best
}

module.exports = { registry, define, withTimeout, findPlayer, findEntity }
