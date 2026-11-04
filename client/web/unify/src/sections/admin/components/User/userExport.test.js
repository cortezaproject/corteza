import { describe, expect, it } from 'vitest'
import { USER_EXPORTS, userExportURL } from './userExport'

const api = {
  baseURL: 'http://api.test/system',
  userExportEndpoint: ({ filename }) => `/users/export/${filename}.zip`,
}

const query = url => Object.fromEntries(new URL(url).searchParams)

describe('userExportURL', () => {
  it('downloads users.zip with the flags of each export', () => {
    const urls = USER_EXPORTS.map(e => userExportURL(api, 'tok', e))

    for (const url of urls) {
      expect(url.startsWith('http://api.test/system/users/export/users.zip?')).toBe(true)
      expect(query(url).jwt).toBe('tok')
    }

    expect(urls.map(query).map(q => [q.inclRoleMembership, q.inclRoles])).toEqual([
      ['false', 'false'],
      ['true', 'false'],
      ['true', 'true'],
    ])
  })
})
