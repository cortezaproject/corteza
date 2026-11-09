import type { Api } from '../../fixtures'
import { expect } from '../../fixtures'

// The MCP server's address and the e2e administrator's token, read from the
// signed-in app.
export async function mcpEndpoint(api: Api) {
  const { token, base } = await api.page.evaluate(() => {
    const sys = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
      .$SystemAPI
    return { token: sys.accessTokenFn(), base: sys.baseURL as string }
  })
  return { token, mcp: base.replace(/\/system\/?$/, '/mcp') }
}

// One MCP session: initialize as `client`, then each call in turn.
export async function mcpSession(
  url: string,
  token: string,
  client: string,
  calls: [string, Record<string, unknown>][],
) {
  let session = ''
  let id = 0
  const post = async (msg: Record<string, unknown>) => {
    const res = await fetch(url, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json, text/event-stream',
        Authorization: `Bearer ${token}`,
        ...(session ? { 'Mcp-Session-Id': session } : {}),
      },
      body: JSON.stringify(msg),
    })
    session = res.headers.get('Mcp-Session-Id') || session
    await res.text()
  }
  await post({
    jsonrpc: '2.0',
    id: ++id,
    method: 'initialize',
    params: {
      protocolVersion: '2025-03-26',
      capabilities: {},
      clientInfo: { name: client, version: '1.0' },
    },
  })
  expect(session, 'the server opened a session').not.toBe('')
  await post({ jsonrpc: '2.0', method: 'notifications/initialized' })
  for (const [name, args] of calls) {
    await post({
      jsonrpc: '2.0',
      id: ++id,
      method: 'tools/call',
      params: { name, arguments: args },
    })
  }
}
