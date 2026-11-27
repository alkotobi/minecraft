'use strict'

// Tiny CLI for poking the bot daemon by hand: node src/cli.js <op> [json args]

const net = require('net')
const cfg = require('./config')

const op = process.argv[2]
if (!op) {
  console.error('usage: node src/cli.js <op> [json-args]')
  process.exit(2)
}
let args = {}
if (process.argv[3]) {
  try {
    args = JSON.parse(process.argv[3])
  } catch (err) {
    console.error('invalid JSON args:', err.message)
    process.exit(2)
  }
}

const socket = net.createConnection({ host: cfg.daemonHost, port: cfg.daemonPort })
let buffer = ''
socket.setEncoding('utf8')
socket.on('connect', () => {
  socket.write(JSON.stringify({ id: 1, op, args }) + '\n')
})
socket.on('data', (chunk) => {
  buffer += chunk
  const idx = buffer.indexOf('\n')
  if (idx < 0) return
  const reply = JSON.parse(buffer.slice(0, idx))
  console.log(JSON.stringify(reply, null, 2))
  socket.end()
})
socket.on('error', (err) => {
  console.error('socket error:', err.message)
  process.exit(1)
})
