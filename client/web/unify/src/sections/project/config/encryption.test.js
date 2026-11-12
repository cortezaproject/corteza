import { describe, expect, it } from 'vitest'
import { DECLARED, encryption } from './encryption'

const report = {
  https: true,
  letsEncrypt: true,
  database: 'postgres',
  databaseTLS: 'verify-full',
  fileStorage: 'minio',
  fileStorageTLS: true,
  filesEncrypted: true,
  outboundVerified: true,
  emailVerified: false,
  passwordHash: 'bcrypt',
}

const rows = groups => Object.fromEntries(groups.flatMap(g => g.rows).map(r => [r.key, r]))

describe('the encryption report', () => {
  it("keeps the design's rows in the design's order", () => {
    expect(encryption(report).map(g => g.rows.map(r => r.key))).toEqual([
      [
        'protocol',
        'cipherSuites',
        'certificate',
        'hsts',
        'internalTraffic',
        'database',
        'outbound',
      ],
      [
        'records',
        'files',
        'backups',
        'keys',
        'keyRotation',
        'secrets',
        'passwords',
        'credentials',
        'deletion',
      ],
    ])
  })

  it('reads what the server reports', () => {
    const groups = encryption(report)
    const r = rows(groups)
    expect(groups.map(g => [g.chip, g.tone])).toEqual([
      ['https', 'positive'],
      ['filesEncrypted', 'positive'],
    ])
    expect([r.protocol.says, r.certificate.says, r.database.says, r.files.says]).toEqual([
      'https',
      'letsEncrypt',
      'verified',
      'encrypted',
    ])
    expect([r.outbound.says, r.outbound.note, r.files.note, r.keys.says]).toEqual([
      'verified',
      'emailUnverified',
      'tls',
      'fileKey',
    ])
    expect(r.records.says).toBe('notEncrypted')
  })

  it('says plainly what is not protected', () => {
    const groups = encryption({
      database: 'postgres',
      databaseTLS: 'disable',
      fileStorage: 'local',
    })
    const r = rows(groups)
    expect(groups.map(g => g.chip)).toEqual(['noHttps', 'notEncrypted'])
    expect([r.protocol.says, r.database.says, r.files.says, r.keys.says]).toEqual([
      'http',
      'off',
      'disk',
      'none',
    ])
    expect(r.certificate.unknown).toBe(true)
    expect(rows(encryption({ database: 'sqlite', databaseTLS: 'local' })).database.says).toBe(
      'local',
    )
    expect(rows(encryption({ database: 'mssql', databaseTLS: 'x' })).database).toMatchObject({
      says: 'other',
      params: { mode: 'x' },
    })
  })

  it('shows what the organisation declared, and marks the rest unknown', () => {
    const r = rows(encryption(report, { encryption: { backups: ' Nightly, 35 days ', hsts: ' ' } }))
    expect(r.backups).toEqual({ key: 'backups', declared: 'Nightly, 35 days' })
    expect(DECLARED.filter(k => r[k].unknown)).toEqual(DECLARED.filter(k => k !== 'backups'))
  })

  it('says whether stored credentials are encrypted, and which keys the server holds', () => {
    const plain = rows(encryption(report))
    expect([plain.credentials.says, plain.keys.says]).toEqual(['notEncrypted', 'fileKey'])

    const sealed = rows(encryption({ ...report, credentialsEncrypted: true }))
    expect([sealed.credentials.says, sealed.keys.says]).toEqual([
      'encrypted',
      'fileAndCredentialKeys',
    ])

    const onlyCredentials = rows(encryption({ credentialsEncrypted: true }))
    expect(onlyCredentials.keys.says).toBe('credentialKey')

    const chips = r => encryption(r)[1].chip
    expect([
      chips({ credentialsEncrypted: true }),
      chips({ ...report, credentialsEncrypted: true }),
      chips(report),
      chips({}),
    ]).toEqual([
      'credentialsEncrypted',
      'filesAndCredentialsEncrypted',
      'filesEncrypted',
      'notEncrypted',
    ])
  })
})
