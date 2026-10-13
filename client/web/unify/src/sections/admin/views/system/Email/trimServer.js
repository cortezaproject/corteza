// SMTP host and addresses with stray whitespace fail when sending, so the
// settings form trims them before saving or testing. The password is kept
// as typed since whitespace can be part of it.
const trim = v => (typeof v === 'string' ? v.trim() : v)

export function trimServer(server) {
  return {
    ...server,
    host: trim(server.host),
    user: trim(server.user),
    from: trim(server.from),
    tlsServerName: trim(server.tlsServerName),
  }
}

// The server reads `smtp.servers[].port` as a JSON string and ignores a
// number, which leaves SMTP with no port; the form edits it as a number.
export function serverToSetting(server) {
  const port = server.port === null || server.port === undefined ? '' : String(server.port)
  return { ...server, port }
}

export function serverFromSetting(value) {
  const port = Number(value?.port)
  return { ...value, port: port > 0 ? port : 25 }
}
