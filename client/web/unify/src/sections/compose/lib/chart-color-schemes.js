// A chart's palette is either one of the tables compiled into lib/js or one the
// instance defines, shared or tied to a project. The instance's own live in a
// single setting, which the server's chart colour scheme API writes; this
// module reads it and puts the two sources in front of a chart author.

export const COLOR_SCHEMES_SETTING = 'ui.charts.colorSchemes'

/** The instance's own schemes, or an empty list where settings never loaded. */
export function readColorSchemes($Settings) {
  const value = $Settings?.get(COLOR_SCHEMES_SETTING, [])
  return Array.isArray(value) ? value : []
}

// getColorschemeColors picks a custom scheme out by this substring, so an id
// without it is looked up in the built-in tables and resolves to nothing.
export const isCustomScheme = id => !!id && String(id).includes('custom')

export const newCustomScheme = (now = Date.now()) => ({
  id: `custom-${now}`,
  name: '',
  colors: ['#6C757D', '#000000'],
})

const capitalize = w => (w ? `${w[0].toUpperCase()}${w.slice(1)}` : w)

// A built-in key carries its swatch count as a suffix ("ClassicOrangeBlue13");
// the picker shows the two apart.
function splitCount(key) {
  const m = /(\D+)(\d+)$/.exec(key)
  return { label: m?.[1] || key, count: m?.[2] || '' }
}

export function builtinColorSchemes(colorschemes = {}, countLabel = c => `${c} colors`) {
  const out = []

  for (const family in colorschemes) {
    for (const key in colorschemes[family]) {
      const { label, count } = splitCount(key)
      out.push({
        id: `${family}.${key}`,
        name: `${capitalize(family)}: ${capitalize(label)} (${countLabel(count)})`,
        colors: [...colorschemes[family][key]],
      })
    }
  }

  return out
}

// The instance's own schemes come first: there is a handful of them among some
// hundreds of built-ins, and they are the ones it actually uses.
export function colorSchemeOptions(custom, colorschemes, countLabel) {
  const own = (custom || [])
    .filter(s => s && s.id)
    .map(({ id, name, colors, projectID }) => ({
      id,
      name: name || id,
      colors: [...(colors || [])],
      ...(projectID ? { projectID } : {}),
    }))

  return [...own, ...builtinColorSchemes(colorschemes, countLabel)]
}
