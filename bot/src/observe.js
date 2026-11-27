'use strict'

// Observation helpers: a compact JSON snapshot of what the bot can perceive,
// plus a top-down ASCII map. These are what the AI brain reads to decide what
// to do next, so they are intentionally small and token-cheap.

const { Vec3 } = require('vec3')

const AIR = new Set(['air', 'cave_air', 'void_air'])

function round(n, digits = 2) {
  const f = 10 ** digits
  return Math.round(n * f) / f
}

function vec(v) {
  if (!v) return null
  return { x: round(v.x), y: round(v.y), z: round(v.z) }
}

function distance(a, b) {
  return Math.sqrt((a.x - b.x) ** 2 + (a.y - b.y) ** 2 + (a.z - b.z) ** 2)
}

// Nearest solid blocks grouped by block name, so the AI knows what it can mine
// and build with without getting a wall of raw coordinates.
function nearbyBlocks(bot, radius, limit) {
  const pos = bot.entity.position
  const matches = bot.findBlocks({
    matching: (b) => !AIR.has(b.name) && b.boundingBox === 'block',
    maxDistance: radius,
    count: 4000,
  })
  const groups = new Map()
  for (const p of matches) {
    const block = bot.blockAt(p)
    if (!block || AIR.has(block.name)) continue
    const d = distance(pos, p)
    const g = groups.get(block.name)
    if (g) {
      g.count += 1
      if (d < g.nearest) {
        g.nearest = round(d)
        g.at = vec(p)
      }
    } else {
      groups.set(block.name, { name: block.name, count: 1, nearest: round(d), at: vec(p) })
    }
  }
  return [...groups.values()]
    .sort((a, b) => a.nearest - b.nearest)
    .slice(0, limit)
}

function nearbyEntities(bot, radius, limit) {
  const pos = bot.entity.position
  const out = []
  for (const e of Object.values(bot.entities)) {
    if (!e || !e.position || e.id === bot.entity?.id) continue
    const d = distance(pos, e.position)
    if (d > radius) continue
    if (e.type === 'item' || e.type === 'xp_orb' || e.type === 'xp_bottle' || e.type === 'thrown_item') continue
    out.push({
      type: e.type,
      name: e.name || e.displayName || e.type,
      distance: round(d),
      at: vec(e.position),
      health: typeof e.health === 'number' ? round(e.health, 1) : undefined,
    })
  }
  return out.sort((a, b) => a.distance - b.distance).slice(0, limit)
}

function otherPlayers(bot) {
  const pos = bot.entity.position
  const out = []
  for (const p of Object.values(bot.players)) {
    if (!p || !p.entity || p.username === bot.username) continue
    out.push({
      username: p.username,
      displayName: p.displayName || p.username,
      distance: round(distance(pos, p.entity.position)),
      at: vec(p.entity.position),
    })
  }
  return out.sort((a, b) => a.distance - b.distance)
}

function inventory(bot) {
  return bot.inventory.slots.map((item, slot) => {
    if (!item) return null
    return { slot, name: item.name, count: item.count, displayName: item.displayName }
  }).filter(Boolean)
}

function snapshot(bot, opts = {}) {
  const radius = opts.radius || 12
  const entityLimit = opts.entityLimit || 25
  const blockLimit = opts.blockLimit || 20
  const pos = bot.entity.position
  let gameMode
  try {
    gameMode = bot.game?.gameMode
  } catch {
    gameMode = undefined
  }
  return {
    me: {
      username: bot.username,
      position: vec(pos),
      yaw: round(bot.entity.yaw, 1),
      pitch: round(bot.entity.pitch, 1),
      health: bot.health,
      food: bot.food,
      gameMode,
      dimension: bot.game?.dimension,
    },
    world: {
      timeOfDay: bot.time?.timeOfDay,
      isDay: bot.time?.timeOfDay < 12300 || bot.time?.timeOfDay > 23850,
      raining: bot.isRaining,
    },
    players: otherPlayers(bot),
    entities: nearbyEntities(bot, radius, entityLimit),
    blocks: nearbyBlocks(bot, radius, blockLimit),
    inventory: inventory(bot),
    held: bot.heldItem ? { name: bot.heldItem.name, count: bot.heldItem.count } : null,
    chat: (bot.chatLog || []).slice(-12),
  }
}

const CHARS = {
  grass_block: '"', dirt: 'd', farmland: 'd', coarse_dirt: 'd', podzol: 'd', mud: 'd',
  sand: ':', red_sand: ':', sandstone: ':', gravel: 'g', clay: 'g',
  stone: '#', cobblestone: '#', deepslate: '#', andesite: '#', diorite: '#', granite: '#', tuff: '#', calcite: '#', blackstone: '#',
  water: '~', flowing_water: '~', lava: 'L', flowing_lava: 'L',
  oak_log: 'T', birch_log: 'T', spruce_log: 'T', jungle_log: 'T', acacia_log: 'T', dark_oak_log: 'T', cherry_log: 'T', mangrove_log: 'T',
  oak_leaves: 't', birch_leaves: 't', spruce_leaves: 't', jungle_leaves: 't', acacia_leaves: 't', dark_oak_leaves: 't', cherry_leaves: 't', mangrove_leaves: 't',
  oak_planks: '=', spruce_planks: '=', birch_planks: '=',
  crafting_table: 'C', chest: 'H', trapped_chest: 'H', furnace: 'F', blast_furnace: 'F', smoker: 'F', enchanting_table: 'E',
  coal_ore: 'O', iron_ore: 'O', copper_ore: 'O', gold_ore: 'O', redstone_ore: 'O', lapis_ore: 'O', emerald_ore: 'O', diamond_ore: 'O',
  bedrock: 'B', obsidian: 'B', spawner: 'B',
  snow: '*', snow_block: '*', ice: 'i', packed_ice: 'i', blue_ice: 'i',
  tall_grass: ',', grass: ',', fern: ',', dead_bush: ',', poppy: ',', dandelion: ',', short_grass: ',',
  torch: 'i', lantern: 'i',
}

function blockChar(name) {
  if (!name) return '.'
  if (CHARS[name]) return CHARS[name]
  if (name.includes('leaves')) return 't'
  if (name.includes('log') || name.includes('wood')) return 'T'
  if (name.includes('ore')) return 'O'
  if (name.includes('planks')) return '='
  return '+'
}

// Top-down ASCII map centred on the bot. North (-z) is up.
function asciiMap(bot, radius) {
  const r = Math.max(2, Math.min(16, radius || 8))
  const pos = bot.entity.position
  const bx = Math.floor(pos.x)
  const by = Math.floor(pos.y)
  const bz = Math.floor(pos.z)
  const rows = []
  for (let dz = -r; dz <= r; dz++) {
    let row = ''
    for (let dx = -r; dx <= r; dx++) {
      const x = bx + dx
      const z = bz + dz
      let ch = '.'
      for (let dy = 3; dy >= -4; dy--) {
        const b = bot.blockAt(new Vec3(x, by + dy, z))
        if (!b || AIR.has(b.name)) continue
        if (b.boundingBox !== 'block') continue
        ch = blockChar(b.name)
        break
      }
      if (dx === 0 && dz === 0) ch = '@'
      row += ch
    }
    rows.push(row)
  }
  const header = `map ${r} blocks, centre ${bx},${by},${bz} (@ = bot, + = other block)`
  return [header, ...rows].join('\n')
}

module.exports = { snapshot, asciiMap, vec, round, distance, inventory }
