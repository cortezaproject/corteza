// A duration the server reads with Go's time.ParseDuration: one or more
// number-and-unit pairs, e.g. "90s", "5m", "1m30s".
const DURATION = /^(\d+(\.\d+)?(ns|us|µs|ms|s|m|h))+$/

const UNIT_NS = { ns: 1, us: 1e3, µs: 1e3, ms: 1e6, s: 1e9, m: 6e10, h: 3.6e12 }

// isPositiveDuration is whether value is a duration above zero.
export function isPositiveDuration(value) {
  const v = (value || '').trim()
  if (!DURATION.test(v)) return false
  let total = 0
  for (const [, n, , unit] of v.matchAll(/(\d+(\.\d+)?)(ns|us|µs|ms|s|m|h)/g)) {
    total += Number(n) * UNIT_NS[unit]
  }
  return total > 0
}
