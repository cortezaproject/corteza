// Window size and colour theme for the browser drivers (verify-ui.mjs,
// drive.mjs, dev/mcp/uiverify.mjs).
//
// The theme is not a browser preference here: the webapp reads it from the
// signed-in user's `theme`, which arrives in the oauth2 token and info
// responses, and toggles `html.dark` from that at boot. Forcing a theme
// therefore rewrites those two responses inside the browser, leaving the shared
// agent user's stored setting alone.

export const DEFAULT_VIEWPORT = Object.freeze({ width: 1440, height: 900 })
export const THEMES = ['light', 'dark']

const AUTH_RESPONSES = /\/oauth2\/(default-client|info)(\?|$)/

// size returns a viewport from optional width and height, each a positive
// integer or a string of one; anything else throws.
export function size(width, height) {
  const pick = (v, fallback, name) => {
    if (v === undefined || v === null || v === '') return fallback
    const n = Number(v)
    if (!Number.isInteger(n) || n < 200 || n > 8000)
      throw new Error(`${name} must be a whole number of pixels between 200 and 8000, got ${v}`)
    return n
  }
  return {
    width: pick(width, DEFAULT_VIEWPORT.width, 'width'),
    height: pick(height, DEFAULT_VIEWPORT.height, 'height'),
  }
}

export function theme(value) {
  if (value === undefined || value === null || value === '') return null
  if (!THEMES.includes(value))
    throw new Error(`theme must be one of ${THEMES.join(', ')}, got ${value}`)
  return value
}

// locale returns a browser locale such as 'ar' or 'sl-SI', or null for the
// browser's own; a tag Intl cannot parse throws. Playwright sets it as both
// navigator.language and the Intl default, which is what the webapp reads as
// the system's locale.
export function locale(value) {
  if (value === undefined || value === null || value === '') return null
  try {
    return Intl.getCanonicalLocales(value)[0]
  } catch {
    throw new Error(`locale must be a language tag such as ar or sl-SI, got ${value}`)
  }
}

// displayArgs takes --width N, --height N, --theme light|dark and --locale TAG
// out of argv and returns them with the arguments that remain.
export function displayArgs(argv) {
  const rest = []
  let width, height, chosen, tag
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--width') width = argv[++i]
    else if (argv[i] === '--height') height = argv[++i]
    else if (argv[i] === '--theme') chosen = argv[++i]
    else if (argv[i] === '--locale') tag = argv[++i]
    else rest.push(argv[i])
  }
  return { viewport: size(width, height), theme: theme(chosen), locale: locale(tag), rest }
}

// withTheme returns a token or info response body with the user's theme set.
export function withTheme(body, value) {
  const data = JSON.parse(body)
  data.theme = value
  return JSON.stringify(data)
}

// forceTheme makes every page of a playwright page or context boot in the
// given theme; a null theme leaves the user's own.
export async function forceTheme(target, value) {
  if (!value) return
  await target.route(AUTH_RESPONSES, async route => {
    // The same URL is also the login redirect the browser navigates through;
    // only the app's own XHR carries the user.
    if (!['xhr', 'fetch'].includes(route.request().resourceType())) return route.continue()
    const response = await route.fetch()
    let body = await response.text()
    try {
      body = withTheme(body, value)
    } catch {
      // not JSON (an error page): pass it through untouched
    }
    await route.fulfill({ response, body })
  })
}

// appliedDisplay reads what the page actually ended up with, so a report
// states the theme and size it saw rather than the ones it asked for.
export async function appliedDisplay(page) {
  return page.evaluate(() => ({
    width: window.innerWidth,
    height: window.innerHeight,
    theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light',
  }))
}
