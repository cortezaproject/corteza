import { describe, expect, it } from 'vitest'
import { type Page, toRow } from './recordLookup'
import {
  PIN_COLOR,
  PIN_COLOR_NEUTRAL,
  boundsOf,
  optionPinColor,
  parsePoint,
  pointText,
  recordMapOf,
} from './recordMap'

const status = {
  name: 'status',
  label: 'Status',
  kind: 'Select',
  options: [
    { value: 'open', text: 'Open', style: { backgroundColor: '#e3f4ee', textColor: '#2f8f72' } },
    { value: 'hold', text: 'On hold', style: { backgroundColor: '#c45a2b', textColor: '#ffffff' } },
    { value: 'closed', text: 'Closed' },
  ],
}
const fields = [
  { name: 'name', label: 'Name', kind: 'String' },
  status,
  { name: 'location', label: 'Location', kind: 'Geometry', multi: true },
]
const at = (lat: number, lng: number) => JSON.stringify({ coordinates: [lat, lng] })

function page(records: { id: string; values: [string, string][] }[], f = fields): Page {
  return {
    rows: records.map(r =>
      toRow({ recordID: r.id, values: r.values.map(([name, value]) => ({ name, value })) }, f),
    ),
    refs: {},
    view: { module: { name: 'Clinic sites' }, fields: f },
  }
}

describe('parsePoint', () => {
  // TL;DR: a Geometry value is read as stored, text or parsed, and anything
  // that is not a point on the globe is no point.
  it('reads a stored location and refuses what is not one', () => {
    expect(parsePoint(at(45.7097, 13.873))).toEqual([45.7097, 13.873])
    expect(parsePoint({ coordinates: ['46.05', '14.5'] })).toEqual([46.05, 14.5])
    expect(parsePoint('{"coordinates":[1]}')).toBeUndefined()
    expect(parsePoint('{"coordinates":[91, 0]}')).toBeUndefined()
    expect(parsePoint('not json')).toBeUndefined()
    expect(parsePoint('')).toBeUndefined()
  })

  // TL;DR: a location reads as its latitude and longitude, never as JSON.
  it('writes a location as its two numbers', () => {
    expect(pointText(at(45.7097, 13.873))).toBe('45.7097, 13.873')
    expect(pointText('somewhere')).toBe('somewhere')
  })
})

describe('recordMapOf', () => {
  // TL;DR: one pin per location a record holds, named by the record and its
  // status, in the status option's colour; records without a location are
  // counted, not pinned.
  it('pins every location and counts the records without one', () => {
    const m = recordMapOf(
      page([
        {
          id: '1',
          values: [
            ['name', 'Kras'],
            ['status', 'open'],
            ['location', at(45.7, 13.87)],
          ],
        },
        {
          id: '2',
          values: [
            ['name', 'Sava'],
            ['status', 'hold'],
            ['location', at(46.2, 14.3)],
            ['location', at(46.3, 14.4)],
          ],
        },
        {
          id: '3',
          values: [
            ['name', 'Celje'],
            ['status', 'closed'],
            ['location', at(46.2, 15.2)],
          ],
        },
        {
          id: '4',
          values: [
            ['name', 'Mobile unit'],
            ['status', 'open'],
          ],
        },
      ]),
    )

    expect(m.pins.map(p => [p.recordID, p.title, p.color])).toEqual([
      ['1', 'Kras · Open', '#2f8f72'],
      ['2', 'Sava · On hold', '#c45a2b'],
      ['2', 'Sava · On hold', '#c45a2b'],
      ['3', 'Celje · Closed', PIN_COLOR_NEUTRAL],
    ])
    expect(m.legend).toEqual([
      { label: 'Open', color: '#2f8f72' },
      { label: 'On hold', color: '#c45a2b' },
      { label: 'Closed', color: PIN_COLOR_NEUTRAL },
    ])
    expect(m.unplaced).toBe(1)
    expect(boundsOf(m.pins)).toEqual([
      [45.7, 13.87],
      [46.3, 15.2],
    ])
  })

  // TL;DR: a module with no status field draws its pins in the map's colour
  // and has no legend.
  it('draws pins of a module without a status in one colour, without a legend', () => {
    const plain = [fields[0], fields[2]]
    const m = recordMapOf(
      page(
        [
          {
            id: '1',
            values: [
              ['name', 'Kras'],
              ['location', at(45.7, 13.87)],
            ],
          },
        ],
        plain,
      ),
    )

    expect(m.pins).toEqual([
      { recordID: '1', value: [45.7, 13.87], title: 'Kras', color: PIN_COLOR },
    ])
    expect(m.legend).toEqual([])
  })

  // TL;DR: a status drawn as a pale tint behind strong text is pinned in its
  // text colour; a strong background is the colour itself.
  it("takes the status option's strong colour", () => {
    expect(optionPinColor(status, 'open')).toBe('#2f8f72')
    expect(optionPinColor(status, 'hold')).toBe('#c45a2b')
    expect(optionPinColor(status, 'closed')).toBeUndefined()
  })
})
