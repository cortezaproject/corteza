// A register toolbar's filters. Each spec is
// `{ key, label, all, options: [{ value, label, icon?, count? }], multiple? }`; the
// filter value holds '' (single) or [] (multiple) for a key that is not set.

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
        .map(v => s.options.find(o => o.value === v)?.label ?? v)
        .join(', '),
    }))

// The filter value with the given keys unset.
export const clearKeys = (specs, filter, keys) => ({
  ...filter,
  ...blankFilter(specs.filter(s => keys.includes(s.key))),
})
