// How a project's data is protected, as the server reports it and the
// organisation declares it: two groups of rows, in transit and at rest, in
// the design's order. Each row says what the server knows (`says`, a label
// key), what the organisation declared (`declared`, its own words), or that
// neither knows it (`unknown`). Every project reads the same report.

// A database connection's TLS mode, by driver and mode, as a label key.
const DATABASE = {
  'postgres:disable': 'off',
  'postgres:allow': 'optional',
  'postgres:prefer': 'optional',
  'postgres:require': 'unverified',
  'postgres:verify-ca': 'authority',
  'postgres:verify-full': 'verified',
  'mysql:false': 'off',
  'mysql:preferred': 'optional',
  'mysql:skip-verify': 'unverified',
  'mysql:true': 'verified',
  'sqlite:local': 'local',
}

// The rows the organisation declares in Admin › Security, by row key.
export const DECLARED = [
  'cipherSuites',
  'hsts',
  'internalTraffic',
  'backups',
  'keyRotation',
  'secrets',
  'deletion',
]

export const encryption = (report = {}, settings = {}) => {
  const declared = settings?.encryption || {}
  const row = (key, says, extra = {}) => ({ key, says, ...extra })
  const decl = key =>
    (declared[key] || '').trim() ? { key, declared: declared[key].trim() } : { key, unknown: true }
  const files =
    report.fileStorage === 'minio' ? (report.filesEncrypted ? 'encrypted' : 'store') : 'disk'
  const keys = report.filesEncrypted
    ? report.credentialsEncrypted
      ? 'fileAndCredentialKeys'
      : 'fileKey'
    : report.credentialsEncrypted
      ? 'credentialKey'
      : 'none'
  const credentials = report.credentialsEncrypted ? 'encrypted' : 'notEncrypted'
  const rest = report.filesEncrypted
    ? report.credentialsEncrypted
      ? 'filesAndCredentialsEncrypted'
      : 'filesEncrypted'
    : report.credentialsEncrypted
      ? 'credentialsEncrypted'
      : 'notEncrypted'

  return [
    {
      key: 'transit',
      chip: report.https ? 'https' : 'noHttps',
      tone: report.https ? 'positive' : 'attention',
      rows: [
        row('protocol', report.https ? 'https' : 'http'),
        decl('cipherSuites'),
        report.letsEncrypt
          ? row('certificate', 'letsEncrypt')
          : { key: 'certificate', unknown: true },
        decl('hsts'),
        decl('internalTraffic'),
        row('database', DATABASE[`${report.database}:${report.databaseTLS}`] || 'other', {
          params: { mode: report.databaseTLS || '' },
        }),
        row('outbound', report.outboundVerified ? 'verified' : 'unverified', {
          note: report.emailVerified ? 'emailVerified' : 'emailUnverified',
        }),
      ],
    },
    {
      key: 'rest',
      chip: rest,
      tone: rest === 'notEncrypted' ? 'attention' : 'positive',
      rows: [
        row('records', 'notEncrypted'),
        row('files', files, {
          note: report.fileStorage === 'minio' ? (report.fileStorageTLS ? 'tls' : 'noTls') : '',
        }),
        decl('backups'),
        row('keys', keys),
        decl('keyRotation'),
        decl('secrets'),
        row('passwords', report.passwordHash || 'bcrypt'),
        row('credentials', credentials),
        decl('deletion'),
      ],
    },
  ]
}
