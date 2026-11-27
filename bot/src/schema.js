'use strict'

// Argument metadata for the bot actions. The Go MCP server exposes the same
// contract as typed tools; this copy is what the autopilot prompt uses to tell
// the AI which arguments each action takes.

const ACTION_ARGS = {
  status: [],
  players: [],
  say: [{ name: 'message', type: 'string', required: true, description: 'chat text to send (max 256 chars)' }],
  chat_log: [{ name: 'limit', type: 'number', required: false, description: 'how many messages to return' }],
  observe: [{ name: 'radius', type: 'number', required: false, description: 'scan radius in blocks (default 12)' }],
  map: [{ name: 'radius', type: 'number', required: false, description: 'map radius in blocks (default 8, max 16)' }],
  look: [
    { name: 'yaw', type: 'number', required: false, description: 'absolute yaw in degrees' },
    { name: 'pitch', type: 'number', required: false, description: 'absolute pitch in degrees' },
    { name: 'entity', type: 'string', required: false, description: 'name of an entity to look at' },
  ],
  move_to: [
    { name: 'x', type: 'number', required: true, description: 'target x' },
    { name: 'y', type: 'number', required: true, description: 'target y' },
    { name: 'z', type: 'number', required: true, description: 'target z' },
  ],
  move_to_player: [{ name: 'username', type: 'string', required: true, description: 'player to walk to' }],
  follow: [{ name: 'username', type: 'string', required: true, description: 'player to follow' }],
  stop: [],
  mine: [
    { name: 'x', type: 'number', required: true, description: 'block x' },
    { name: 'y', type: 'number', required: true, description: 'block y' },
    { name: 'z', type: 'number', required: true, description: 'block z' },
  ],
  mine_nearest: [
    { name: 'block', type: 'string', required: true, description: 'block name, e.g. oak_log' },
    { name: 'count', type: 'number', required: false, description: 'how many blocks to mine' },
    { name: 'radius', type: 'number', required: false, description: 'search radius' },
  ],
  place: [
    { name: 'block', type: 'string', required: true, description: 'block name to place' },
    { name: 'x', type: 'number', required: true, description: 'target x' },
    { name: 'y', type: 'number', required: true, description: 'target y' },
    { name: 'z', type: 'number', required: true, description: 'target z' },
  ],
  dig_down: [{ name: 'depth', type: 'number', required: false, description: 'blocks to dig (max 10)' }],
  inventory: [],
  hold: [{ name: 'item', type: 'string', required: true, description: 'item name to hold' }],
  equip: [{ name: 'item', type: 'string', required: false, description: 'item to equip (default: best armour and shield)' }],
  use_item: [{ name: 'item', type: 'string', required: false, description: 'item to use (default: held item)' }],
  attack: [{ name: 'target', type: 'string', required: false, description: 'entity name (default: nearest mob)' }],
  craft: [
    { name: 'item', type: 'string', required: true, description: 'item to craft' },
    { name: 'count', type: 'number', required: false, description: 'how many' },
  ],
  drop: [
    { name: 'item', type: 'string', required: true, description: 'item to drop' },
    { name: 'count', type: 'number', required: false, description: 'how many' },
  ],
  teleport: [
    { name: 'x', type: 'number', required: true, description: 'target x' },
    { name: 'y', type: 'number', required: true, description: 'target y' },
    { name: 'z', type: 'number', required: true, description: 'target z' },
  ],
  give_self: [
    { name: 'item', type: 'string', required: true, description: 'item name' },
    { name: 'count', type: 'number', required: false, description: 'how many' },
  ],
  set_time: [{ name: 'time', type: 'string|number', required: true, description: 'day, night or 0-24000' }],
}

module.exports = { ACTION_ARGS }
