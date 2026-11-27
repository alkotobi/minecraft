'use strict'

// stderr-only logging. stdout is reserved for the control protocol replies,
// the daemon is meant to be supervised (not spoken to by a human).

function stamp() {
  return new Date().toISOString().replace('T', ' ').slice(0, 19)
}

function log(level, msg, extra) {
  let line = `[${stamp()}] [${level}] ${msg}`
  if (extra !== undefined) {
    try {
      line += ' ' + JSON.stringify(extra)
    } catch {
      line += ' <unserializable>'
    }
  }
  process.stderr.write(line + '\n')
}

module.exports = {
  info: (msg, extra) => log('INFO', msg, extra),
  warn: (msg, extra) => log('WARN', msg, extra),
  error: (msg, extra) => log('ERROR', msg, extra),
  debug: (msg, extra) => log('DEBUG', msg, extra),
}
