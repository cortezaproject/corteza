import { describe, it, expect } from 'vitest'
import {
  escapeQlString,
  evaluatePrefilter,
  evaluatePlacementFilter,
  interpolateDisplayString,
  usesRecordVariables,
  getFieldFilter,
  getPathFilter,
  getRecordListFilterSql,
  convertRecordListFilter,
  orderFilterRows,
  queryToFilter,
  recordListFilterStorageKey,
  recordListPresetsStorageKey,
  recordListRecordStateStorageKey,
  isValuelessOperator,
  formatActiveFilterOperator,
} from './record-filter'

// Helper to build a single-field filter group as consumed by queryToFilter.
// `groupCondition` controls how the group connects to the previous group.
const group = (filter: any[], groupCondition?: string) => ({
  filter,
  groupCondition,
})
const field = (
  name: string,
  value: string,
  { kind = 'String', operator = '=' }: { kind?: string; operator?: string } = {},
) => ({ name, kind, value, operator })

describe('lib/record-filter', () => {
  describe('escapeQlString', () => {
    it('escapes single quotes and backslashes', () => {
      expect(escapeQlString("O'Brien")).toBe("O\\'Brien")
      expect(escapeQlString('a\\b')).toBe('a\\\\b')
    })

    it('escapes LIKE wildcards only in like mode', () => {
      expect(escapeQlString('50%_off', false)).toBe('50%_off')
      expect(escapeQlString('50%_off', true)).toBe('50\\\\%\\\\_off')
    })
  })

  describe('getFieldFilter', () => {
    it('builds a simple equality for strings', () => {
      expect(getFieldFilter('Name', 'String', 'bar', '=')).toBe("(Name = 'bar')")
    })

    it('includes IS NULL fallback for != so nulls are not silently excluded', () => {
      expect(getFieldFilter('Name', 'String', 'bar', '!=')).toBe(
        "((Name != 'bar') OR (Name IS NULL))",
      )
    })

    it('flips operands for IN', () => {
      expect(getFieldFilter('Name', 'String', 'bar', 'IN')).toBe("('bar' IN Name)")
    })

    it('builds LIKE with wildcards', () => {
      expect(getFieldFilter('Name', 'String', 'foo', 'LIKE')).toBe("(Name LIKE '%foo%')")
    })

    it('treats empty value as a NULL check', () => {
      expect(getFieldFilter('Name', 'String', '', '=')).toBe('(Name IS NULL)')
      expect(getFieldFilter('Name', 'String', '', '!=')).toBe('(Name IS NOT NULL)')
    })

    // Date-only comparisons must be inclusive of the whole day: comparing a datetime
    // field against DATE('YYYY-MM-DD') resolves the value to midnight, which drops
    // records logged later that same day. Comparing on DATE(field) keeps it day-level.
    it('compares date-only upper bounds on the field date so the end day is inclusive', () => {
      expect(getFieldFilter('created_at', 'DateTime', '2024-06-29', '<=')).toBe(
        "(DATE(created_at) <= DATE('2024-06-29'))",
      )
    })

    it('compares date-only lower bounds on the field date', () => {
      expect(getFieldFilter('created_at', 'DateTime', '2024-06-26', '>=')).toBe(
        "(DATE(created_at) >= DATE('2024-06-26'))",
      )
    })

    it('builds an inclusive date-only BETWEEN range on the field date', () => {
      expect(
        getFieldFilter(
          'created_at',
          'DateTime',
          { start: '2024-06-26', end: '2024-06-29' },
          'BETWEEN',
        ),
      ).toBe("(DATE(created_at) BETWEEN DATE('2024-06-26') DATE('2024-06-29'))")
    })

    // These are the strings the filter UI actually produces: CInputDateTime emits
    // Date.toISOString() for a datetime field and HH:mm:ss for a time-only one
    // (lib/vue/src/components/input/CInputDateTime.vue). Neither matched the strict
    // formats parsed here, so getFieldFilter returned undefined and
    // getRecordListFilterSql dropped the condition — the filter looked applied and
    // never reached the API. Every other field kind built its condition fine, which
    // is what made it look like a date-only problem.
    // The emitted instant is re-rendered in the runner's timezone, so this pins the
    // shape of the comparison rather than a wall-clock string that only holds in UTC.
    it('accepts the ISO timestamp the date-time editor emits', () => {
      expect(getFieldFilter('created_at', 'DateTime', '2024-06-29T12:30:00.000Z', '>=')).toMatch(
        /^\(TIMESTAMP\(DATE_FORMAT\(created_at, '%Y-%m-%dT%H:%i:%s\.%f\+00:00'\)\) >= TIMESTAMP\(DATE_FORMAT\('2024-06-29T\d{2}:\d{2}:\d{2}[+-]\d{2}:\d{2}', '%Y-%m-%dT%H:%i:%s\.%f\+00:00'\)\)\)$/,
      )
    })

    it('accepts an ISO timestamp on both ends of a BETWEEN range', () => {
      expect(
        getFieldFilter(
          'created_at',
          'DateTime',
          { start: '2024-06-26T00:00:00.000Z', end: '2024-06-29T23:59:59.000Z' },
          'BETWEEN',
        ),
      ).toBeDefined()
    })

    // TIME(field), not the bare field: the value is stored as a timestamp, and
    // postgres rejects "timestamp with time zone >= time without time zone".
    it('accepts the HH:mm:ss the time-only editor emits, comparing on the field time', () => {
      expect(getFieldFilter('start_time', 'DateTime', '14:30:00', '>=')).toBe(
        "(TIME(start_time) >= TIME('14:30:00'))",
      )
    })

    it('compares a time-only BETWEEN range on the field time', () => {
      expect(
        getFieldFilter('start_time', 'DateTime', { start: '09:00:00', end: '17:00:00' }, 'BETWEEN'),
      ).toBe("(TIME(start_time) BETWEEN TIME('09:00:00') TIME('17:00:00'))")
    })

    // compose.Record.createdAt is a Date, and CommentBlock polls for newer
    // comments with it. Interpolated raw it reads as 'Fri Aug 14 2026 13:19:57
    // GMT+0200 (Central European Summer Time)' and postgres answers
    // `time zone "gmt+0200" not recognized`; moment also calls a Date valid
    // against the strict date-only format, which drops the time from the
    // comparison. Both are why a Date has to become ISO before either branch.
    it('accepts a Date and compares it as a timestamp, not a date', () => {
      const built = getFieldFilter('created_at', 'DateTime', new Date('2026-08-14T11:19:57Z'), '>')

      expect(built).not.toMatch(/GMT/)
      expect(built).toMatch(
        /^\(TIMESTAMP\(DATE_FORMAT\(created_at, '%Y-%m-%dT%H:%i:%s\.%f\+00:00'\)\) > TIMESTAMP\(DATE_FORMAT\('2026-08-14T\d{2}:\d{2}:\d{2}[+-]\d{2}:\d{2}', '%Y-%m-%dT%H:%i:%s\.%f\+00:00'\)\)\)$/,
      )
    })

    it('accepts a Date on both ends of a BETWEEN range', () => {
      const built = getFieldFilter(
        'created_at',
        'DateTime',
        { start: new Date('2026-08-14T00:00:00Z'), end: new Date('2026-08-15T23:59:59Z') },
        'BETWEEN',
      )

      expect(built).not.toMatch(/GMT/)
      expect(built).toMatch(/^\(TIMESTAMP\(DATE_FORMAT\(created_at, .*BETWEEN TIMESTAMP\(/)
    })
  })

  describe('evaluatePrefilter', () => {
    it('interpolates record/recordID/ownerID/userID template expressions', () => {
      const record = { values: { status: 'open' } }
      const user = { userID: '42' }
      expect(
        evaluatePrefilter('status = ${record.values.status} AND recordID = ${recordID}', {
          record,
          user,
          recordID: '7',
          ownerID: '3',
          userID: user.userID,
        }),
      ).toBe('status = open AND recordID = 7')
    })

    it('passes through plain strings with no expressions unchanged', () => {
      expect(
        evaluatePrefilter('LocalGroupID = 5', {
          record: undefined,
          user: undefined,
          recordID: '0',
          ownerID: '0',
          userID: '0',
        }),
      ).toBe('LocalGroupID = 5')
    })

    // Callers must not reach evaluation without a record: reading through the
    // missing record is what threw "Cannot read properties of undefined".
    it('throws when a record expression is evaluated without a record', () => {
      expect(() =>
        evaluatePrefilter('status = ${record.values.status}', {
          record: undefined,
          user: undefined,
          recordID: '0',
          ownerID: '0',
          userID: '0',
        }),
      ).toThrow()
    })
  })

  describe('evaluatePlacementFilter', () => {
    const user = { userID: '42' }

    // The chart builder's preview: no record anywhere, and an unevaluated
    // '${recordID}' reaches the report endpoint as an illegal token.
    it('refuses a record filter when there is no record', () => {
      expect(evaluatePlacementFilter('recordID = ${recordID}', { user })).toBeUndefined()
      expect(evaluatePlacementFilter('status = ${record.values.s}', { user })).toBeUndefined()
      expect(evaluatePlacementFilter('owner = ${ownerID}', { user })).toBeUndefined()
    })

    it('evaluates what needs no record, with the signed-in user', () => {
      expect(evaluatePlacementFilter('assignee = ${userID}', { user })).toBe('assignee = 42')
      expect(evaluatePlacementFilter('LocalGroupID = 5', { user })).toBe('LocalGroupID = 5')
    })

    it('evaluates a record filter once a record is placed under it', () => {
      const record = { recordID: '7', ownedBy: '3', values: { status: 'open' } }
      expect(
        evaluatePlacementFilter('status = ${record.values.status} AND id = ${recordID}', {
          record,
          user,
        }),
      ).toBe('status = open AND id = 7')
      expect(evaluatePlacementFilter('owner = ${ownerID}', { record, user })).toBe('owner = 3')
    })

    // Refusing must stay distinguishable from "no filter at all": one reports
    // nothing, the other reports the whole module.
    it('passes an absent filter through rather than refusing it', () => {
      expect(evaluatePlacementFilter('', { user })).toBe('')
      expect(evaluatePlacementFilter(undefined, { user })).toBeUndefined()
    })

    it('falls back to NoID when the user is missing', () => {
      expect(evaluatePlacementFilter('assignee = ${userID}', {})).toBe('assignee = 0')
    })
  })

  describe('usesRecordVariables', () => {
    it('detects the record-dependent expressions', () => {
      expect(usesRecordVariables('status = ${record.values.status}')).toBe(true)
      expect(usesRecordVariables('parent = ${recordID}')).toBe(true)
      expect(usesRecordVariables('owner = ${ownerID}')).toBe(true)
    })

    it('passes filters that need no record', () => {
      expect(usesRecordVariables('LocalGroupID = 5')).toBe(false)
      expect(usesRecordVariables('assignee = ${userID}')).toBe(false)
      expect(usesRecordVariables('author = ${user.name}')).toBe(false)
      expect(usesRecordVariables('')).toBe(false)
      expect(usesRecordVariables(undefined)).toBe(false)
    })
  })

  describe('getRecordListFilterSql', () => {
    it('returns empty string for an empty filter', () => {
      expect(getRecordListFilterSql([])).toBe('')
    })

    it('wraps a single field condition', () => {
      expect(getRecordListFilterSql([field('A', '1')])).toBe("((A = '1'))")
    })

    it('groups OR conditions within a field group', () => {
      const sql = getRecordListFilterSql([
        { ...field('A', '1'), condition: '' },
        { ...field('B', '2'), condition: 'OR' },
      ])
      expect(sql).toBe("(((A = '1') OR (B = '2')))")
    })

    // A row that builds to nothing (a reference path with no value) is left
    // out; the row after it still joins the AND group the left-out row opened,
    // not the row before it with its own OR
    it('keeps the AND of a row it leaves out', () => {
      const pathOperators = () => ['=', 'LIKE']
      const sql = getRecordListFilterSql(
        [
          { ...field('Name', 'x'), condition: '' },
          { name: 'account.status', kind: 'String', value: '', operator: 'LIKE', condition: 'AND' },
          { ...field('Status', 'a'), condition: 'OR' },
        ],
        pathOperators,
      )
      expect(sql).toBe("((Name = 'x') AND (Status = 'a'))")
    })

    it('keeps an OR row after a left-out OR row in its group', () => {
      const pathOperators = () => ['=', 'LIKE']
      const sql = getRecordListFilterSql(
        [
          { ...field('Name', 'x'), condition: '' },
          { name: 'account.status', kind: 'String', value: '', operator: 'LIKE', condition: 'OR' },
          { ...field('Status', 'a'), condition: 'OR' },
        ],
        pathOperators,
      )
      expect(sql).toBe("(((Name = 'x') OR (Status = 'a')))")
    })
  })

  describe('queryToFilter', () => {
    const PRE = "(LocalGroupID = '5')"

    it('returns just the prefilter when no user filter or search is given', () => {
      expect(queryToFilter('', PRE, [], [])).toBe(PRE)
    })

    it('AND-joins a single user filter group to the prefilter', () => {
      expect(queryToFilter('', PRE, [], [group([field('A', '1')])])).toBe(`${PRE} AND ((A = '1'))`)
    })

    // A top-level OR in the user filter must be parenthesised so the prefilter
    // constrains BOTH branches: `PRE AND (a) OR (b)` reads as `(PRE AND a) OR b`
    // in SQL, letting branch `b` escape the prefilter entirely.
    it('wraps a top-level OR so the prefilter applies to every branch', () => {
      const out = queryToFilter(
        '',
        PRE,
        [],
        [group([field('A', '1')]), group([field('B', '2')], 'OR')],
      )
      expect(out).toBe(`${PRE} AND (((A = '1')) OR ((B = '2')))`)

      // Semantic invariant: everything after the prefilter's AND is a single
      // parenthesised expression, so no OR branch can sit outside the prefilter.
      const tail = out.slice(`${PRE} AND `.length)
      expect(tail.startsWith('(')).toBe(true)
      expect(tail.endsWith(')')).toBe(true)
    })

    it('does not add a redundant outer wrap for pure AND groups', () => {
      const out = queryToFilter(
        '',
        PRE,
        [],
        [group([field('A', '1')]), group([field('B', '2')], 'AND')],
      )
      expect(out).toBe(`${PRE} AND (((A = '1')) AND ((B = '2')))`)
    })

    it('handles mixed AND/OR with correct precedence grouping', () => {
      const out = queryToFilter(
        '',
        PRE,
        [],
        [group([field('A', '1')]), group([field('B', '2')], 'AND'), group([field('C', '3')], 'OR')],
      )
      expect(out).toBe(`${PRE} AND ((((A = '1')) AND ((B = '2'))) OR ((C = '3')))`)
    })

    it('keeps the prefilter applied when an OR filter is combined with a search query', () => {
      const fields = [{ name: 'A', kind: 'String' }]
      const out = queryToFilter('foo', PRE, fields, [
        group([field('A', '1')]),
        group([field('B', '2')], 'OR'),
      ])
      expect(out).toBe(`${PRE} AND (((A = '1')) OR ((B = '2'))) AND ((A LIKE '%foo%'))`)
    })

    it('works without a prefilter (OR still grouped on its own)', () => {
      const out = queryToFilter(
        '',
        '',
        [],
        [group([field('A', '1')]), group([field('B', '2')], 'OR')],
      )
      expect(out).toBe("(((A = '1')) OR ((B = '2')))")
    })
  })

  // The filter builder has no AND/OR between rows of one group; the operator
  // decides how rows on the same field combine.
  describe('convertRecordListFilter', () => {
    const sql = (rows: any[]) => queryToFilter('', '', [], [group(convertRecordListFilter(rows))])
    const status = (operator: string, value: string) =>
      field('status', value, { kind: 'Select', operator })

    it('ANDs two exclusions on one field', () => {
      expect(sql([status('!=', 'failed'), status('!=', 'cancelled')])).toBe(
        "((((status != 'failed') OR (status IS NULL))) AND (((status != 'cancelled') OR (status IS NULL))))",
      )
    })

    it('ORs two inclusions on one field', () => {
      expect(sql([status('=', 'open'), status('=', 'pending')])).toBe(
        "(((status = 'open') OR (status = 'pending')))",
      )
    })

    it('ANDs an exclusion onto the inclusions of the same field', () => {
      expect(sql([status('!=', 'failed'), status('=', 'open'), status('=', 'pending')])).toBe(
        "(((status = 'open') OR (status = 'pending')) AND (((status != 'failed') OR (status IS NULL))))",
      )
    })

    it('ANDs a lower and an upper bound into a range', () => {
      const amount = (operator: string, value: string) =>
        field('amount', value, { kind: 'Number', operator })
      expect(sql([amount('>', '10'), amount('<', '100')])).toBe(
        "((amount > '10') AND (amount < '100'))",
      )
    })

    it('ANDs different fields', () => {
      expect(sql([status('=', 'open'), field('name', 'x')])).toBe(
        "((status = 'open') AND (name = 'x'))",
      )
    })

    it('ORs inclusions on one field even when another field sits between them', () => {
      expect(sql([status('=', 'open'), field('name', 'x'), status('=', 'pending')])).toBe(
        "(((status = 'open') OR (status = 'pending')) AND (name = 'x'))",
      )
    })

    it('leaves the stored rows in the order they were entered', () => {
      const rows = [status('=', 'open'), field('name', 'x')]
      convertRecordListFilter(rows)
      expect(rows.map(r => r.name)).toEqual(['status', 'name'])
    })
  })

  describe('orderFilterRows', () => {
    const status = (operator: string, value: string) =>
      field('status', value, { kind: 'Select', operator })
    const view = (rows: any[]) =>
      orderFilterRows(rows).map(({ row, index, connector }) =>
        [connector, `${row.name || '-'}${row.operator}${row.value}`, index].join(' ').trim(),
      )

    it('puts rows on one field together, in the order fields were first added', () => {
      expect(view([status('=', 'open'), field('name', 'x'), status('=', 'pending')])).toEqual([
        'status=open 0',
        'OR status=pending 2',
        'AND name=x 1',
      ])
    })

    it('joins exclusions with AND, after the inclusions of their field', () => {
      expect(
        view([status('!=', 'failed'), status('=', 'open'), status('!=', 'cancelled')]),
      ).toEqual(['status=open 1', 'AND status!=failed 0', 'AND status!=cancelled 2'])
    })

    it('puts rows with no field last, with no word before them', () => {
      expect(view([{ name: '', operator: '=', value: '' }, status('=', 'open')])).toEqual([
        'status=open 1',
        '-= 0',
      ])
    })
  })

  // Verified against real records on the dev server: a field never set has no
  // value row (IS NULL finds it), while a field the user cleared keeps its row
  // with an empty string (only = '' finds it). Both read as empty on screen, so
  // "is empty" has to cover both — but only on the kinds stored in a text
  // column. `Num = ''` is a hard postgres error, not an empty result.
  describe('is empty / is not empty', () => {
    it('covers both a missing row and a cleared value on text kinds', () => {
      expect(getFieldFilter('Text', 'String', undefined, 'IS EMPTY')).toBe(
        "((Text IS NULL) OR (Text = ''))",
      )
    })

    it('excludes both from is-not-empty on text kinds', () => {
      // `NULL != ''` is unknown in SQL, so this drops missing rows too.
      expect(getFieldFilter('Text', 'String', undefined, 'IS NOT EMPTY')).toBe("(Text != '')")
    })

    it('never compares a typed column against an empty string', () => {
      // `Num = ''` -> pq: invalid input syntax for type numeric: ""
      for (const kind of ['Number', 'DateTime', 'Bool', 'User', 'Record', 'File']) {
        expect(getFieldFilter('F', kind, undefined, 'IS EMPTY')).toBe('(F IS NULL)')
        expect(getFieldFilter('F', kind, undefined, 'IS NOT EMPTY')).toBe('(F IS NOT NULL)')
      }
    })

    it('treats an unrecognised kind as typed, so a new kind cannot error', () => {
      expect(getFieldFilter('F', 'SomeFutureKind', undefined, 'IS EMPTY')).toBe('(F IS NULL)')
    })

    it('applies the text form to every text-column kind', () => {
      for (const kind of ['String', 'Email', 'Url', 'Select']) {
        expect(getFieldFilter('F', kind, undefined, 'IS EMPTY')).toBe("((F IS NULL) OR (F = ''))")
      }
    })

    // The Bool branch reads a missing value as `false`; reaching it with these
    // operators would turn "is empty" into "is false" and lose the distinction
    // between a box never touched and one explicitly unchecked.
    it('does not fall into the Bool branch', () => {
      expect(getFieldFilter('Flag', 'Bool', undefined, 'IS EMPTY')).toBe('(Flag IS NULL)')
      expect(getFieldFilter('Flag', 'Bool', undefined, 'IS EMPTY')).not.toContain('false')
    })

    it('ignores any value left over from a previous operator', () => {
      expect(getFieldFilter('Text', 'String', 'stale', 'IS EMPTY')).toBe(
        "((Text IS NULL) OR (Text = ''))",
      )
    })

    it('identifies the operators that carry no value', () => {
      expect(isValuelessOperator('IS EMPTY')).toBe(true)
      expect(isValuelessOperator('IS NOT EMPTY')).toBe(true)
      expect(isValuelessOperator('=')).toBe(false)
      expect(isValuelessOperator('BETWEEN')).toBe(false)
      expect(isValuelessOperator(undefined)).toBe(false)
    })

    it('labels them for the active-filter chip', () => {
      expect(formatActiveFilterOperator('IS EMPTY')).toBe('isEmpty')
      expect(formatActiveFilterOperator('IS NOT EMPTY')).toBe('isNotEmpty')
    })

    // The not-empty form must not contain ' AND ': getRecordListFilterSql
    // splits the assembled query on it to group OR conditions, so an ' AND '
    // inside a single field's condition gets taken apart and re-wrapped.
    it('keeps a whole-query build intact alongside other conditions', () => {
      expect(
        getRecordListFilterSql([
          { name: 'Text', kind: 'String', operator: 'IS NOT EMPTY', condition: '' },
          { name: 'Num', kind: 'Number', value: '1', operator: '=', condition: 'AND' },
        ]),
      ).toBe("((Text != '') AND (Num = '1'))")
    })

    it('survives grouping when combined with an OR condition', () => {
      expect(
        getRecordListFilterSql([
          { name: 'Text', kind: 'String', operator: 'IS EMPTY', condition: '' },
          { name: 'Num', kind: 'Number', value: '1', operator: '=', condition: 'OR' },
        ]),
      ).toBe("((((Text IS NULL) OR (Text = '')) OR (Num = '1')))")
    })

    // The old way of asking this — pick "is equal" and leave the box blank —
    // is still in saved filters, presets and prefilters out there.
    it('leaves the blank-value shorthand working', () => {
      expect(getFieldFilter('Text', 'String', '', '=')).toBe('(Text IS NULL)')
      expect(getFieldFilter('Text', 'String', '', '!=')).toBe('(Text IS NOT NULL)')
    })
  })

  // A blockID counts from 1 within its own page, so two record lists on
  // different pages are routinely both blockID 1. Keys built from the blockID
  // alone collided, and one page's saved filter surfaced on the other page's
  // list — against a different module, hiding every record it held.
  describe('storage keys', () => {
    it('separates the same blockID on different pages', () => {
      expect(recordListFilterStorageKey('P1', '1')).not.toBe(recordListFilterStorageKey('P2', '1'))
      expect(recordListPresetsStorageKey('P1', '1')).not.toBe(
        recordListPresetsStorageKey('P2', '1'),
      )
    })

    it('keeps the record state apart from the filter, scoped the same way', () => {
      expect(recordListRecordStateStorageKey('P1', '1')).not.toBe(
        recordListFilterStorageKey('P1', '1'),
      )
      expect(recordListRecordStateStorageKey('P1', '1')).not.toBe(
        recordListRecordStateStorageKey('P2', '1'),
      )
    })

    it('separates different blocks on the same page', () => {
      expect(recordListFilterStorageKey('P1', '1')).not.toBe(recordListFilterStorageKey('P1', '2'))
    })

    it('is stable for one record list, so its filter survives a revisit', () => {
      expect(recordListFilterStorageKey('P1', '1')).toBe(recordListFilterStorageKey('P1', '1'))
      expect(recordListFilterStorageKey('P1', '1')).toBe('recordListFilter-P1-1')
      expect(recordListPresetsStorageKey('P1', '1')).toBe('recordListFilterPresets-P1-1')
    })

    it('does not collide with the un-scoped keys older builds wrote', () => {
      // Those were `recordListFilter-<blockID>`; nothing may read them again.
      expect(recordListFilterStorageKey('P1', '1')).not.toBe('recordListFilter-1')
    })

    it('keeps filters and presets in separate buckets', () => {
      expect(recordListFilterStorageKey('P1', '1')).not.toBe(recordListPresetsStorageKey('P1', '1'))
    })

    it('falls back to a placeholder page when there is no pageID', () => {
      expect(recordListFilterStorageKey(undefined, '1')).toBe('recordListFilter-0-1')
    })
  })

  describe('interpolateDisplayString', () => {
    const record = { recordID: '7', ownedBy: '3', values: { name: 'Acme' } }
    const user = { userID: '42', name: 'Ada' }

    it('interpolates record and user variables', () => {
      expect(
        interpolateDisplayString('${record.values.name} — ${user.name}', { record, user }),
      ).toBe('Acme — Ada')
      expect(interpolateDisplayString('${recordID}/${ownerID}/${userID}', { record, user })).toBe(
        '7/3/42',
      )
    })

    it('interpolates user variables with no record', () => {
      expect(interpolateDisplayString('Welcome, ${user.name}', { user })).toBe('Welcome, Ada')
    })

    it('renders a record template as authored when there is no record', () => {
      expect(interpolateDisplayString('${record.values.name}', { user })).toBe(
        '${record.values.name}',
      )
      expect(interpolateDisplayString('owner ${ownerID}', { user })).toBe('owner ${ownerID}')
    })

    it('renders an unparsable template as authored', () => {
      expect(interpolateDisplayString('${record.values.name', { record, user })).toBe(
        '${record.values.name',
      )
    })

    it('passes empty and plain strings straight through', () => {
      expect(interpolateDisplayString('', { record, user })).toBe('')
      expect(interpolateDisplayString(undefined, { record, user })).toBeUndefined()
      expect(interpolateDisplayString('Open leads', { record, user })).toBe('Open leads')
    })
  })

  describe('reference paths', () => {
    const ops: Record<string, string[]> = {
      'account.name': ['=', 'LIKE'],
      'account.industry': ['='],
      'owner.email': ['='],
    }
    const pathOperators = (name: string) => ops[name] || []

    it('emits an equals term the server resolves', () => {
      expect(getPathFilter('account.industry', 'Select', 'Tech', '=')).toBe(
        "(account.industry = 'Tech')",
      )
      expect(getPathFilter('owner.email', 'Email', "o'neil@x.io", '=')).toBe(
        "(owner.email = 'o\\'neil@x.io')",
      )
      expect(getPathFilter('account.parent', 'Record', '123', '=')).toBe("(account.parent = '123')")
    })

    it('emits LIKE on text kinds only', () => {
      expect(getPathFilter('account.name', 'String', 'ec', 'LIKE')).toBe(
        "(account.name LIKE '%ec%')",
      )
      expect(getPathFilter('account.industry', 'Select', 'ec', 'LIKE')).toBeUndefined()
    })

    it('never emits a term the server refuses on a path', () => {
      for (const op of [
        '!=',
        '<',
        '>',
        'NOT LIKE',
        'IN',
        'NOT IN',
        'BETWEEN',
        'IS EMPTY',
        'IS NOT EMPTY',
      ]) {
        expect(getPathFilter('account.name', 'String', 'x', op), op).toBeUndefined()
      }
      expect(getPathFilter('account.name', 'String', '', '=')).toBeUndefined()
      expect(getPathFilter('account.name', 'String', undefined, '=')).toBeUndefined()
      expect(getPathFilter('account.parent', 'Record', 'abc', '=')).toBeUndefined()
    })

    it('builds path terms only with an operator the path allows', () => {
      const sql = getRecordListFilterSql(
        [
          { name: 'account.industry', kind: 'Select', operator: '=', value: 'Tech' },
          { name: 'account.name', kind: 'String', operator: 'LIKE', value: 'ec', condition: 'AND' },
          { name: 'owner.email', kind: 'Email', operator: 'LIKE', value: 'a', condition: 'AND' },
          {
            name: 'account.industry',
            kind: 'Select',
            operator: '!=',
            value: 'x',
            condition: 'AND',
          },
        ],
        pathOperators,
      )
      expect(sql).toBe("((account.industry = 'Tech') AND (account.name LIKE '%ec%'))")
      expect(sql).not.toContain('IS NULL')
      expect(sql).not.toContain('owner.email')
    })

    it('leaves path terms out when no operators are known for them', () => {
      expect(
        getRecordListFilterSql([
          { name: 'account.industry', kind: 'Select', operator: '=', value: 'Tech' },
        ]),
      ).toBe('')
    })

    it('keeps path columns out of the quick search', () => {
      const q = queryToFilter(
        'ac',
        '',
        [
          { name: 'name', kind: 'String' },
          { name: 'account.name', kind: 'String' },
        ],
        [group([{ ...field('account.industry', 'Tech', { kind: 'Select' }), condition: '' }])],
        pathOperators,
      )
      expect(q).toBe("((account.industry = 'Tech')) AND ((name LIKE '%ac%'))")
    })
  })
})
