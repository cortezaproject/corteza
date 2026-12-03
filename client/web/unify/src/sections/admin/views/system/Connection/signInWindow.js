// The provider's sign-in for a connection, run in a window the console opened.
// The window ends on the auth server's page, which posts how it went; the
// connection is also read until the sign-in lands on it, for a window that
// cannot post. Resolves to { ok: true, cc } once signed in, or to
// { ok: false, reason } when the window says why it was not (and stays open to
// show it) or is closed first (no reason).

export const SIGN_IN_MESSAGE = 'human:connection-oauth2'

export const authOrigin = authBase => {
  try {
    return new URL(authBase, window.location.href).origin
  } catch {
    return ''
  }
}

export function watchSignIn(
  popup,
  { origin, landed, interval = 1500, timeout = 5 * 60 * 1000, target = window },
) {
  return new Promise(resolve => {
    let done = false
    let timer = null
    let limit = null

    const end = (result, { close = true } = {}) => {
      if (done) return
      done = true
      clearInterval(timer)
      clearTimeout(limit)
      target.removeEventListener('message', onMessage)
      if (close) {
        try {
          popup.close()
        } catch {
          // Already closed.
        }
      }
      resolve(result)
    }

    const signedIn = async () => {
      const cc = await landed()
      if (cc) end({ ok: true, cc })
      return cc
    }

    const onMessage = event => {
      if (event.source !== popup || event.origin !== origin) return
      const data = event.data
      if (!data || data.type !== SIGN_IN_MESSAGE) return
      if (data.ok) signedIn()
      else end({ ok: false, reason: String(data.reason || '') }, { close: false })
    }

    target.addEventListener('message', onMessage)
    timer = setInterval(async () => {
      if (await signedIn()) return
      if (popup.closed && !(await signedIn())) end({ ok: false, reason: '' })
    }, interval)
    limit = setTimeout(() => end({ ok: false, reason: '' }), timeout)
  })
}
