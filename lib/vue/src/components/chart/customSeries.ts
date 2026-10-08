// Custom series a `"type": "custom"` series draws by naming one as its
// `renderItem`, installed with echarts' `use`. Each reads its data by position
// and its look from `itemPayload`.

type Api = any
type Params = any

// A number as the chart prints one where the option sets no formatter.
const formatNumber = (n: number) =>
  Number.isFinite(n) ? n.toLocaleString('en-US', { maximumFractionDigits: 2 }) : ''

// A bar's or band's width: a percentage of the category's band, or pixels.
function widthOf(raw: unknown, band: number, fallback: string) {
  const w = raw ?? fallback
  return typeof w === 'string' && w.endsWith('%') ? (parseFloat(w) / 100) * band : Number(w)
}

/**
 * A floating bar per item, `[x, low, high]`, labelled with both ends.
 * itemPayload: `barWidth` (default '60%'), `borderRadius` (4), and `label`:
 * `{ show (true), color, fontSize (12), margin (6) }`.
 */
function barRange(params: Params, api: Api) {
  const payload = params.itemPayload || {}
  const label = { show: true, fontSize: 12, margin: 6, ...(payload.label || {}) }

  const [x, low, high] = [api.value(0), api.value(1), api.value(2)]
  const [from, to] = [api.coord([x, low]), api.coord([x, high])]
  const band = api.size([1, 0])[0]
  const width = widthOf(payload.barWidth, band, '60%')

  const text = (value: number, y: number, verticalAlign: string) => ({
    type: 'text',
    x: from[0],
    y,
    silent: true,
    style: {
      text: formatNumber(value),
      align: 'center',
      verticalAlign,
      fill: label.color,
      fontSize: label.fontSize,
    },
  })

  const top = Math.min(from[1], to[1])
  const bottom = Math.max(from[1], to[1])
  return {
    type: 'group',
    children: [
      {
        type: 'rect',
        shape: {
          x: from[0] - width / 2,
          y: top,
          width,
          height: bottom - top,
          r: payload.borderRadius ?? 4,
        },
        style: { fill: api.visual('color') },
      },
      ...(label.show
        ? [
            text(Math.max(low, high), top - label.margin, 'bottom'),
            text(Math.min(low, high), bottom + label.margin, 'top'),
          ]
        : []),
    ],
  }
}

const gaussian = (u: number) => Math.exp(-0.5 * u * u) / Math.sqrt(2 * Math.PI)

// The density of `values` at `steps` points over their range padded by two
// bandwidths, with Silverman's bandwidth (a tenth of the range when every
// value is the same).
function density(values: Array<number>, steps: number) {
  const n = values.length
  const mean = values.reduce((a, b) => a + b, 0) / n
  const sd = Math.sqrt(values.reduce((a, b) => a + (b - mean) ** 2, 0) / Math.max(n - 1, 1))
  const min = Math.min(...values)
  const max = Math.max(...values)
  const h = sd > 0 ? 1.06 * sd * n ** -0.2 : Math.max(Math.abs(mean) / 10, 1)
  const [lo, hi] = [min - 2 * h, max + 2 * h]

  return Array.from({ length: steps }, (_, i) => {
    const y = lo + ((hi - lo) * i) / (steps - 1)
    const d = values.reduce((sum, v) => sum + gaussian((y - v) / h), 0) / (n * h)
    return [y, d]
  })
}

/**
 * A violin per x value over the items `[x, value]`: how the values spread,
 * mirrored about the x, with a line at the median. Every violin is scaled by
 * the densest one, so their widths compare. itemPayload: `width` (default
 * '80%' of the category band), `areaOpacity` (0.5) and `steps` (64).
 */
function violin(params: Params, api: Api) {
  const payload = params.itemPayload || {}
  const context = params.context

  if (!context.violins) {
    const groups = new Map<unknown, { first: number; values: Array<number> }>()
    for (let i = 0; i < params.dataInsideLength; i++) {
      const v = Number(api.value(1, i))
      if (!Number.isFinite(v)) continue
      const x = api.value(0, i)
      if (!groups.has(x)) groups.set(x, { first: i, values: [] })
      groups.get(x)!.values.push(v)
    }
    const steps = payload.steps || 64
    const shapes = [...groups].map(([x, g]) => {
      const sorted = g.values.sort((a, b) => a - b)
      return {
        x,
        first: g.first,
        curve: density(sorted, steps),
        median: sorted[sorted.length >> 1],
      }
    })
    const peak = Math.max(...shapes.flatMap(s => s.curve.map(([, d]) => d)), Number.MIN_VALUE)
    context.violins = { shapes, peak }
  }

  const { shapes, peak } = context.violins
  const shape = shapes.find((s: any) => s.first === params.dataIndexInside)
  if (!shape) return null

  const half = widthOf(payload.width, api.size([1, 0])[0], '80%') / 2
  const cx = api.coord([shape.x, 0])[0]
  const side = shape.curve.map(([y, d]: Array<number>) => [
    cx + (half * d) / peak,
    api.coord([shape.x, y])[1],
  ])
  const points = [...side, ...side.reverse().map(([px, py]: Array<number>) => [2 * cx - px, py])]
  const my = api.coord([shape.x, shape.median])[1]
  const color = api.visual('color')

  return {
    type: 'group',
    children: [
      {
        type: 'polygon',
        shape: { points, smooth: 0.3 },
        style: { fill: color, opacity: payload.areaOpacity ?? 0.5, stroke: color },
      },
      {
        type: 'line',
        shape: { x1: cx - half / 3, y1: my, x2: cx + half / 3, y2: my },
        style: { stroke: color, lineWidth: 2 },
      },
    ],
  }
}

const installer = (name: string, renderItem: (params: Params, api: Api) => unknown) => ({
  install: (registers: any) => registers.registerCustomSeries(name, renderItem),
})

export const barRangeSeries = installer('barRange', barRange)
export const violinSeries = installer('violin', violin)
