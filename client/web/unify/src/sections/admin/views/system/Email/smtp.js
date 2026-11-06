import { trimServer } from './trimServer'

// Asks the server to connect to the mail server as configured and send to the
// From address; resolves to what went wrong, one line per check that failed,
// and to an empty list when everything passed.
export async function checkSmtpServer($SystemAPI, server) {
  const trimmed = trimServer(server)
  const response = await $SystemAPI.smtpConfigurationCheckerCheck({
    host: trimmed.host,
    port: parseInt(trimmed.port),
    recipients: [trimmed.from],
    username: trimmed.user,
    password: trimmed.pass,
    tlsInsecure: trimmed.tlsInsecure,
    tlsServerName: trimmed.tlsServerName,
  })

  return Object.entries(response || {})
    .filter(([, message]) => message)
    .map(([key, message]) => `${key}: ${message}`)
}
