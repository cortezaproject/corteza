import { expect } from 'chai'
import { escapeQlString, recordPickerQuery, recordSearchFields, resolvePrefilter } from './ql'

describe('compose/helpers/ql', () => {
  describe('escapeQlString', () => {
    it('escapes quotes and backslashes the QL way', () => {
      expect(escapeQlString("O'Brien")).to.equal("O\\'Brien")
      expect(escapeQlString('a\\b')).to.equal('a\\\\b')
    })

    it('escapes LIKE wildcards in a pattern', () => {
      expect(escapeQlString('50%_off', true)).to.equal('50\\\\%\\\\_off')
    })
  })

  describe('resolvePrefilter', () => {
    it('evaluates record expressions', () => {
      const record = { values: { AccountId: '42' } }
      expect(resolvePrefilter('AccountId = ${record.values.AccountId}', { record })).to.equal(
        'AccountId = 42',
      )
    })

    it('keeps the prefilter as written when evaluating it throws', () => {
      expect(resolvePrefilter('AccountId = ${record.values.AccountId}', {})).to.equal(
        'AccountId = ${record.values.AccountId}',
      )
    })

    it('is empty without a prefilter', () => {
      expect(resolvePrefilter(undefined, {})).to.equal('')
    })
  })

  describe('recordSearchFields', () => {
    it('uses the query fields when picked', () => {
      expect(recordSearchFields(['Name', '', 'Email'], 'Name')).to.deep.equal(['Name', 'Email'])
    })

    it('falls back to the label field', () => {
      expect(recordSearchFields([], 'Name')).to.deep.equal(['Name'])
    })

    it('is empty with neither', () => {
      expect(recordSearchFields([], '')).to.deep.equal([])
    })
  })

  describe('recordPickerQuery', () => {
    it('is the prefilter alone without a search', () => {
      expect(recordPickerQuery({ prefilter: 'AccountId = 42', labelField: 'Name' })).to.equal(
        '(AccountId = 42)',
      )
    })

    it('ANDs the prefilter with the search over the query fields', () => {
      expect(
        recordPickerQuery({
          prefilter: 'AccountId = 42',
          search: 'Max',
          queryFields: ['Name', 'Email'],
        }),
      ).to.equal("(AccountId = 42) AND (Name LIKE '%Max%' OR Email LIKE '%Max%')")
    })

    it('searches the label field when no query fields are picked', () => {
      expect(recordPickerQuery({ search: 'Max', labelField: 'Name' })).to.equal(
        "(Name LIKE '%Max%')",
      )
    })

    it('escapes the search text', () => {
      expect(recordPickerQuery({ search: "O'Br", labelField: 'Name' })).to.equal(
        "(Name LIKE '%O\\'Br%')",
      )
    })

    it('is empty with nothing to filter by', () => {
      expect(recordPickerQuery({ search: 'Max' })).to.equal('')
    })
  })
})
