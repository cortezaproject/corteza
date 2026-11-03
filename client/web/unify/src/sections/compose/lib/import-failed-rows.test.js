import { describe, it, expect } from 'vitest'
import {
  splitCsvRecords,
  splitJsonEntries,
  failedRowsFile,
  matchesByMessage,
  messageSegments,
} from './import-failed-rows'

describe('splitCsvRecords', () => {
  it('keeps a quoted line break and separator inside one record', () => {
    expect(splitCsvRecords('a,b\r\n"x\ny","1,5"\r\nz,2\n')).toEqual(['a,b', '"x\ny","1,5"', 'z,2'])
  })

  it('skips blank lines and the byte order mark', () => {
    expect(splitCsvRecords('﻿a,b\n\n1,2\n\n')).toEqual(['a,b', '1,2'])
  })
})

describe('splitJsonEntries', () => {
  it('reads an array and a stream of objects alike', () => {
    expect(splitJsonEntries('[{"a":1},{"a":2}]')).toEqual([{ a: 1 }, { a: 2 }])
    expect(splitJsonEntries('{"a":"}"}\n{"a":2}')).toEqual([{ a: '}' }, { a: 2 }])
  })
})

describe('failedRowsFile', () => {
  const rows = [
    { entry: 1, errors: ['participant: more than one lead record has name "Druski" (1, 2)'] },
    { entry: 3, errors: ['invalidValue field num', 'empty field name'] },
  ]

  it('returns the header and the failed CSV records as written, with their error', () => {
    const csv = 'name,participant\n"Call\nback",Druski\nok,Ajwad\nthird,x\n'
    const f = failedRowsFile(csv, 'notes.csv', rows)
    expect(f.ext).toBe('csv')
    expect(f.content).toBe(
      'name,participant,error\n' +
        '"Call\nback",Druski,"participant: more than one lead record has name ""Druski"" (1, 2)"\n' +
        'third,x,invalidValue field num; empty field name\n',
    )
  })

  it('returns failed JSON entries one per line with their error', () => {
    const f = failedRowsFile('[{"n":"a"},{"n":"b"},{"n":"c"}]', 'notes.json', rows)
    expect(f.ext).toBe('json')
    expect(
      f.content
        .trim()
        .split('\n')
        .map(l => JSON.parse(l)),
    ).toEqual([
      { n: 'a', error: rows[0].errors[0] },
      { n: 'c', error: 'invalidValue field num; empty field name' },
    ])
  })

  it('returns null when no failed entry is in the file', () => {
    expect(failedRowsFile('a\n1\n', 'x.csv', [{ entry: 5, errors: [] }])).toBeNull()
  })
})

describe('messageSegments', () => {
  const msg =
    'lead: more than one lead record is named "Acme 2024" (111, 222); put the correct record ID'
  const matches = [{ field: 'lead', moduleID: '9', recordIDs: ['111', '222'] }]

  it('links the matched record IDs and leaves other digits as text', () => {
    expect(messageSegments(msg, matches)).toEqual([
      { text: 'lead: more than one lead record is named "Acme 2024" (' },
      { id: '111', moduleID: '9' },
      { text: ', ' },
      { id: '222', moduleID: '9' },
      { text: '); put the correct record ID' },
    ])
  })

  it('returns the message whole when it names no match', () => {
    expect(messageSegments('empty field name', [])).toEqual([{ text: 'empty field name' }])
  })
})

describe('matchesByMessage', () => {
  it('maps each message of a row with matches to them', () => {
    const matches = [{ field: 'lead', moduleID: '9', recordIDs: ['1', '2'] }]
    expect(
      matchesByMessage([
        { entry: 1, errors: ['a'], matches },
        { entry: 2, errors: ['b'] },
      ]),
    ).toEqual({ a: matches })
  })
})
