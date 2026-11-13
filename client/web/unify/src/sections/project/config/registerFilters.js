// A register toolbar's filters. Each spec is
// `{ key, label, all, options: [{ value, label, icon?, count? }], multiple?, radio?, checkbox?, filter? }`;
// the filter value holds '' (single) or [] (multiple) for a key that is not
// set. A `radio` spec shows its choices as radio buttons, `all` last, with the
// spec's `allIcon` and `allCount`; a multiple `checkbox` spec shows its options
// as checkboxes, and a multiple `filter` spec searches its list. A `date` spec
// picks one day, held as YYYY-MM-DD, and chips it through its `format`.

// The local day of a date or timestamp, as YYYY-MM-DD.
export const dayOf = at => {
  const d = new Date(at)
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export const unset = spec => (spec.multiple ? [] : '')

export const isSet = (spec, value) => (spec.multiple ? !!value?.length : !!value)

// The filter value with every spec unset.
export const blankFilter = specs => Object.fromEntries(specs.map(s => [s.key, unset(s)]))

// One chip per set filter: the spec's label and the chosen options' labels.
export const filterChips = (specs, filter) =>
  specs
    .filter(s => isSet(s, filter[s.key]))
    .map(s => ({
      key: s.key,
      label: s.label,
      value: []
        .concat(filter[s.key])
        .map(v =>
          s.date ? (s.format ? s.format(v) : v) : (s.options.find(o => o.value === v)?.label ?? v),
        )
        .join(', '),
    }))

// The filter value with the given keys unset.
export const clearKeys = (specs, filter, keys) => ({
  ...filter,
  ...blankFilter(specs.filter(s => keys.includes(s.key))),
})

// Whether any of `parts` holds the query, ignoring case; a blank query matches.
export const textMatches = (query, ...parts) => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  return !q || parts.filter(Boolean).join(' ').toLowerCase().includes(q)
}

// A single-choice status filter over the statuses `items` hold, each option
// labelled by `labelOf` and counted; statuses in `order` come first. `quick`
// shows it as the toolbar's switch rather than in the popover.
export const statusFilter = ({ label, all, items, statusOf, labelOf, order = [], quick }) => {
  const counts = {}
  for (const item of items) {
    const s = statusOf(item)
    counts[s] = (counts[s] || 0) + 1
  }
  const rank = s => (order.includes(s) ? order.indexOf(s) : order.length)
  return {
    key: 'status',
    label,
    all,
    ...(quick && { quick }),
    options: Object.keys(counts)
      .sort((a, b) => rank(a) - rank(b))
      .map(value => ({ value, label: labelOf(value), count: counts[value] })),
  }
}
