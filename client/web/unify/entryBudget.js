// The webapp's entry chunk, held to a size and kept free of the libraries only
// some screens need. A build whose main-*.js breaks either fails, naming why.

// Minified bytes main-*.js may reach.
export const ENTRY_BUDGET = 2_000_000

// Packages that load on demand and never with the app: charts, the code and
// rich text editors, maps, and the emoji list. A trailing * matches a prefix.
export const ENTRY_FORBIDDEN = [
  'echarts',
  'zrender',
  'vue-echarts',
  '@echarts-x/*',
  '@codemirror/*',
  '@lezer/*',
  'leaflet',
  'leaflet.markercluster',
  'leaflet-geosearch',
  'prosemirror-*',
  '@tiptap/*',
]

// The npm package a module id belongs to, or '' for the app's own source.
export function packageOf(id) {
  const at = id.replace(/\\/g, '/').lastIndexOf('/node_modules/')
  if (at < 0) return ''
  const [scope, name] = id
    .replace(/\\/g, '/')
    .slice(at + '/node_modules/'.length)
    .split('/')
  return scope.startsWith('@') ? `${scope}/${name}` : scope
}

const matches = (pkg, pattern) =>
  pattern.endsWith('*') ? pkg.startsWith(pattern.slice(0, -1)) : pkg === pattern

// What is wrong with the entry chunk of a generated bundle; empty when nothing is.
export function entryProblems(
  bundle,
  { entry = 'main', maxBytes = ENTRY_BUDGET, forbidden = ENTRY_FORBIDDEN } = {},
) {
  const chunk = Object.values(bundle).find(c => c.type === 'chunk' && c.isEntry && c.name === entry)
  if (!chunk) return [`There is no entry chunk named "${entry}".`]

  const problems = []
  const size = new TextEncoder().encode(chunk.code).length
  if (size > maxBytes) {
    problems.push(
      `${chunk.fileName} is ${size.toLocaleString('en')} bytes, over its budget of ${maxBytes.toLocaleString('en')}.`,
    )
  }

  const held = [...new Set(Object.keys(chunk.modules).map(packageOf))]
    .filter(pkg => pkg && forbidden.some(p => matches(pkg, p)))
    .sort()
  if (held.length) {
    problems.push(`${chunk.fileName} holds ${held.join(', ')}, which load on demand.`)
  }

  return problems
}

export function entryBudget(options) {
  return {
    name: 'human:entry-budget',
    apply: 'build',
    enforce: 'post',
    // After Vite has finished the chunks: it adds the preload map in generateBundle.
    writeBundle(_output, bundle) {
      const problems = entryProblems(bundle, options)
      if (problems.length) {
        this.error(
          [
            ...problems,
            'Load the widget that brought it in with defineAsyncComponent or import(), or raise ENTRY_BUDGET in client/web/unify/entryBudget.js when the growth is meant.',
          ].join('\n'),
        )
      }
    },
  }
}
