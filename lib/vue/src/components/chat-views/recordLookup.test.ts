import { describe, expect, it } from 'vitest'
import {
  appendPage,
  columnsOf,
  optionColors,
  optionText,
  parseResult,
  refChips,
  refLabel,
  statusField,
  tableColumnsOf,
  titleField,
  toRow,
  viewDataKey,
} from './recordLookup'

const view = {
  module: { name: 'Tasks' },
  fields: [
    { name: 'title', label: 'Title', kind: 'String' },
    { name: 'tags', kind: 'String', multi: true },
    { name: 'contact', kind: 'Record' },
  ],
  links: { '1': 'https://human.example/records/1' },
}

const result = {
  structuredContent: {
    records: [
      {
        recordID: '1',
        values: [
          { name: 'title', value: 'Call Alice' },
          { name: 'tags', value: 'a' },
          { name: 'tags', value: 'b' },
          { name: 'contact', value: '9' },
        ],
      },
    ],
    refs: { '9': 'Alice Novak' },
    nextPageCursor: 'c1',
  },
  _meta: { [viewDataKey]: view },
}

describe('parseResult', () => {
  it('reads records, refs, cursor and the view', () => {
    const page = parseResult(result)

    expect(page.rows).toEqual([
      {
        _dataKey: '1',
        recordID: '1',
        values: { title: 'Call Alice', tags: ['a', 'b'], contact: '9' },
      },
    ])
    expect(page.refs).toEqual({ '9': 'Alice Novak' })
    expect(page.cursor).toBe('c1')
    expect(page.view?.module.name).toBe('Tasks')
  })

  it('reads a lookup by recordID as one row', () => {
    const page = parseResult({
      structuredContent: { recordID: '5', values: [{ name: 'title', value: 'x' }] },
    })
    expect(page.rows.map(r => r.recordID)).toEqual(['5'])
  })

  it('reads the last page as having no cursor', () => {
    expect(
      parseResult({ structuredContent: { records: [], nextPageCursor: null } }).cursor,
    ).toBeUndefined()
  })
})

describe('toRow', () => {
  it('keeps the last value of a single-value field that repeats', () => {
    const row = toRow(
      {
        recordID: '1',
        values: [
          { name: 'title', value: 'a' },
          { name: 'title', value: 'b' },
        ],
      },
      [],
    )
    expect(row.values.title).toBe('b')
  })
})

describe('columnsOf', () => {
  it('uses the module fields when the server described them', () => {
    expect(columnsOf(parseResult(result)).map(f => f.name)).toEqual(['title', 'tags', 'contact'])
  })

  it('falls back to the value names the records carry', () => {
    const page = parseResult({ structuredContent: result.structuredContent })
    expect(columnsOf(page)).toEqual([
      { name: 'title', kind: 'String' },
      { name: 'tags', kind: 'String' },
      { name: 'contact', kind: 'String' },
    ])
  })
})

describe('refLabel', () => {
  it('names each referenced ID and leaves unknown ones as they are', () => {
    expect(refLabel(['9', '8'], { '9': 'Alice Novak' })).toBe('Alice Novak, 8')
    expect(refLabel(undefined, {})).toBe('')
  })
})

describe('refChips', () => {
  // TL;DR: one chip per value; named and readable from refs, linked and
  // given a status only by the view's references; an ID neither holds is
  // one the reader may not read.
  it('draws each referenced ID as a chip, readable only when named or referenced', () => {
    const row = toRow(
      {
        recordID: '1',
        values: [
          { name: 'partners', value: '11' },
          { name: 'partners', value: '12' },
          { name: 'partners', value: '13' },
          { name: 'owner', value: '21' },
        ],
      },
      [{ name: 'partners', kind: 'Record', multi: true }],
    )
    const refs = { '11': 'Northwind', '12': 'Sava Health', '21': 'Maja Novak' }
    const references = {
      '11': { url: '/r/11', status: 'Active', statusStyle: { backgroundColor: '#e3f4ee' } },
      '21': {},
    }

    expect(
      refChips({ name: 'partners', kind: 'Record', multi: true }, row, refs, references),
    ).toEqual([
      {
        id: '11',
        kind: 'compose:record',
        label: 'Northwind',
        readable: true,
        url: '/r/11',
        status: 'Active',
        statusStyle: { backgroundColor: '#e3f4ee' },
      },
      { id: '12', kind: 'compose:record', label: 'Sava Health', readable: true },
      { id: '13', kind: 'compose:record', label: '', readable: false },
    ])
    expect(refChips({ name: 'owner', kind: 'User' }, row, refs, references)).toEqual([
      { id: '21', kind: 'system:user', label: 'Maja Novak', readable: true },
    ])
    expect(refChips({ name: 'none', kind: 'User' }, row)).toEqual([])
  })
})

describe('appendPage', () => {
  it('adds rows, merges refs and links, and takes the next cursor', () => {
    const first = parseResult(result)
    const next = parseResult({
      structuredContent: {
        records: [{ recordID: '2', values: [] }],
        refs: { '7': 'Bojan' },
        nextPageCursor: null,
      },
      _meta: { [viewDataKey]: { ...view, links: { '2': 'https://human.example/records/2' } } },
    })

    const both = appendPage(first, next)

    expect(both.rows.map(r => r.recordID)).toEqual(['1', '2'])
    expect(both.refs).toEqual({ '9': 'Alice Novak', '7': 'Bojan' })
    expect(both.cursor).toBeUndefined()
    expect(Object.keys(both.view?.links ?? {})).toEqual(['1', '2'])
  })
})

describe('a record card', () => {
  const fields = [
    { name: 'notes', kind: 'Text' },
    { name: 'name', kind: 'String' },
    { name: 'industry', kind: 'Select', options: [{ value: 'mfg', text: 'Manufacturing' }] },
    { name: 'tags', kind: 'Select', multi: true },
    {
      name: 'deal_stage',
      kind: 'Select',
      options: [
        {
          value: 'neg',
          text: 'Negotiation',
          style: { backgroundColor: '#dcfce7', textColor: '#166534' },
        },
        'won',
      ],
    },
  ]
  const row = toRow(
    {
      recordID: '1',
      values: [
        { name: 'name', value: 'Fleet renewal' },
        { name: 'industry', value: 'mfg' },
        { name: 'tags', value: 'big' },
        { name: 'deal_stage', value: 'neg' },
      ],
    },
    fields,
  )

  // TL;DR: a card is titled by the record's first text and its status is a
  // choice named as a status, state or stage, in its option's colours; a
  // first choice like Industry is not a status.
  it('takes its title from the first text field and its status from a status-like Select', () => {
    expect(titleField(fields, row)?.name).toBe('name')
    expect(statusField(fields, row)?.name).toBe('deal_stage')
    expect(
      statusField(
        [fields[2], { name: 'x', label: 'Status', kind: 'Select' }],
        toRow(
          {
            recordID: '1',
            values: [
              { name: 'industry', value: 'mfg' },
              { name: 'x', value: 'a' },
            ],
          },
          [],
        ),
      )?.name,
    ).toBe('x')
    expect(optionText(fields[4], 'neg')).toBe('Negotiation')
    expect(optionText(fields[4], 'won')).toBe('won')
    expect(optionColors(fields[4], 'neg')).toEqual({ background: '#dcfce7', color: '#166534' })
    expect(optionColors(fields[4], 'won')).toBeUndefined()
  })

  it('has no status without a status-like Select holding a value', () => {
    expect(statusField(fields.slice(0, 4), row)).toBeUndefined()
    expect(statusField([{ name: 'states', kind: 'Select', multi: true }], row)).toBeUndefined()
  })
})

describe('a record table', () => {
  const fields = [
    'name',
    'industry',
    'status',
    'owner',
    'phone',
    'email',
    'website',
    'city',
    'country',
    'employees',
    'revenue',
    'notes',
  ].map(name => ({
    name,
    kind:
      name === 'industry' || name === 'status'
        ? 'Select'
        : name === 'revenue'
          ? 'Number'
          : 'String',
  }))
  const values = (v: Record<string, string>) =>
    Object.entries(v).map(([name, value]) => ({ name, value }))
  const rows = [
    toRow(
      {
        recordID: '1',
        values: values({
          name: 'Helios',
          industry: 'm',
          status: 'a',
          owner: 'Maja',
          phone: '1',
          email: 'e',
          website: 'w',
          city: 'c',
          country: 'SI',
          revenue: '9',
        }),
      },
      fields,
    ),
    toRow(
      {
        recordID: '2',
        values: values({
          name: 'Brightline',
          industry: 'r',
          status: 'p',
          country: 'AT',
          revenue: '2',
        }),
      },
      fields,
    ),
  ]
  const names = (fs: { name: string }[]) => fs.map(f => f.name)

  // TL;DR: a wide module's table shows six columns: the name, the status,
  // the fields the lookup filtered and sorted by, then fields holding values
  // in the module's order; empty fields never.
  it('draws the name, status and asked-about fields first, six at most', () => {
    expect(names(tableColumnsOf(fields, rows, ['country', 'revenue']))).toEqual([
      'name',
      'status',
      'country',
      'revenue',
      'industry',
      'owner',
    ])
    expect(names(tableColumnsOf(fields, rows))).toEqual([
      'name',
      'status',
      'industry',
      'owner',
      'phone',
      'email',
    ])
    expect(names(tableColumnsOf(fields, rows, ['notes', 'missing']))).not.toContain('notes')
    expect(names(tableColumnsOf(fields.slice(0, 3), rows))).toEqual(['name', 'status', 'industry'])
  })
})

describe('total', () => {
  it('reads how many records match in all, when the lookup asked', () => {
    expect(parseResult({ structuredContent: { records: [], total: 42 } }).total).toBe(42)
    expect(parseResult({ structuredContent: { records: [] } }).total).toBeUndefined()
  })
})
