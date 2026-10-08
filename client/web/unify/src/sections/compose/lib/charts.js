import { compose } from '@planetcrust/human-js'

/**
 * A chart is custom when its config holds a `custom` object.
 * @param {compose.Chart|object} c
 * @returns {boolean}
 */
export function isCustomChart(c) {
  const custom = c?.config?.custom
  return !!custom && typeof custom === 'object' && !Array.isArray(custom)
}

/**
 * Helper function to construct the proper chart sub type (if possible).
 * A `config.custom` object makes a custom chart; otherwise report metric types
 * decide.
 * @param {compose.Chart} c Base chart object
 * @returns {compose.Chart|compose.FunnelChart|compose.GaugeChart|compose.RadarChart|compose.CustomChart}
 */
export function chartConstructor(c) {
  if (isCustomChart(c)) {
    return new compose.CustomChart(c)
  }

  for (const r of c.config.reports) {
    for (const m of r.metrics) {
      if (m.type === 'funnel') {
        return new compose.FunnelChart(c)
      } else if (m.type === 'gauge') {
        return new compose.GaugeChart(c)
      } else if (m.type === 'radar') {
        return new compose.RadarChart(c)
      }
    }
  }

  return new compose.Chart(c)
}

/**
 * Breaks a label onto lines no wider than `width`, at spaces only: a word wider
 * than that keeps a line of its own rather than being split.
 * @param {string|number} text
 * @param {number} width
 * @param {(text: string) => number} measure Rendered width of a piece of text
 * @returns {string}
 */
export function wrapLabel(text, width, measure) {
  const lines = []

  for (const word of String(text).split(' ')) {
    const last = lines.length - 1
    if (last >= 0 && measure(`${lines[last]} ${word}`) <= width) {
      lines[last] += ` ${word}`
    } else {
      lines.push(word)
    }
  }

  return lines.join('\n')
}

// The input a typed chart's own check names when it refuses a dimension or a metric.
const dimensionInputs = {
  missingDimensionsField: 'field',
  missingDimensionsModifier: 'modifier',
}
const metricInputs = {
  missingMetricsField: 'field',
  missingMetricsAggregate: 'aggregate',
  missingMetricsType: 'type',
}

/**
 * Which inputs of a typed chart's report are still needed for it to draw, by
 * the chart class's own `dimCheck` and `mtrCheck`: `{ moduleID, dimensions:
 * [{ field?, modifier? }], metrics: [{ field?, aggregate?, type? }] }`, each
 * true where that input is missing. A check names its first problem only, so
 * the next one shows once that is filled.
 * @param {object} chart A compose chart instance
 * @param {object} report
 */
export function missingChartInputs(chart, report = {}) {
  const which = (check, item, inputs) => {
    try {
      check.call(chart, item)
      return {}
    } catch (e) {
      const input =
        inputs[
          String(e?.message || '')
            .split('.')
            .pop()
        ]
      return input ? { [input]: true } : {}
    }
  }

  return {
    moduleID: !report.moduleID,
    dimensions: (report.dimensions || []).map(d => which(chart.dimCheck, d, dimensionInputs)),
    metrics: (report.metrics || []).map(m => which(chart.mtrCheck, m, metricInputs)),
  }
}
