'use strict'

// Movement input bridge.
//
// Since 1.21.6 (MC 26.1 = protocol 775) the server validates every movement
// packet against the input flags it last received in `player_input`. Mineflayer
// only emits that packet for sneaking, so forward/back/left/right/jump/sprint
// never reach the server and the server keeps rejecting the client's movement
// (the bot stays glued in place). We mirror the whole control state into the
// packet once per physics tick, which is what a vanilla client does.

const FLAG_MAP = {
  forward: 'forward',
  back: 'backward',
  left: 'left',
  right: 'right',
  jump: 'jump',
  sneak: 'shift',
  sprint: 'sprint',
}

function buildInputs(bot) {
  const control = bot.controlState || {}
  const inputs = {}
  for (const [controlKey, packetKey] of Object.entries(FLAG_MAP)) {
    inputs[packetKey] = Boolean(control[controlKey])
  }
  return inputs
}

function install(bot) {
  if (typeof bot.supportFeature === 'function' && !bot.supportFeature('newPlayerInputPacket')) {
    return false
  }
  bot.__lastInputs = buildInputs(bot)
  bot.__tickCount = 0
  bot.on('physicsTick', () => {
    bot.__tickCount++
    if (!bot._client || bot._client.state !== 'play') return
    const inputs = buildInputs(bot)
    bot.__lastInputs = inputs
    try {
      bot._client.write('player_input', { inputs })
    } catch {
      /* the packet is best effort; the next tick resends it */
    }
  })
  return true
}

module.exports = { install, buildInputs }
