// @vitest-environment node
import { describe, expect, it, vi } from 'vitest'
import { ENTRY_BUDGET, entryBudget, entryProblems, packageOf } from './entryBudget'
import viteConfig from './vite.config'

const pnpm = pkg =>
  `/repo/node_modules/.pnpm/${pkg.replace('/', '+')}@1.0.0/node_modules/${pkg}/dist/index.js`

const bundle = ({ bytes = 1000, modules = ['/repo/client/web/unify/src/main.js'] } = {}) => ({
  'main-abc.js': {
    type: 'chunk',
    isEntry: true,
    name: 'main',
    fileName: '_assets/main-abc.js',
    code: 'x'.repeat(bytes),
    modules: Object.fromEntries(modules.map(id => [id, {}])),
  },
  'public-def.js': {
    type: 'chunk',
    isEntry: true,
    name: 'public',
    fileName: '_assets/public-def.js',
    code: 'x'.repeat(ENTRY_BUDGET * 2),
    modules: { [pnpm('echarts')]: {} },
  },
  'CChart-ghi.js': {
    type: 'chunk',
    isEntry: false,
    name: 'CChart',
    fileName: '_assets/CChart-ghi.js',
    code: 'x',
    modules: { [pnpm('echarts')]: {} },
  },
})

describe('packageOf', () => {
  it('names the package of a module, scoped or not, through pnpm', () => {
    expect(packageOf(pnpm('echarts'))).toBe('echarts')
    expect(packageOf(pnpm('@codemirror/view'))).toBe('@codemirror/view')
    expect(packageOf('C:\\repo\\node_modules\\leaflet\\dist\\leaflet-src.js')).toBe('leaflet')
    expect(packageOf('/repo/lib/vue/src/index.ts')).toBe('')
  })
})

describe('entryProblems', () => {
  it('passes an entry chunk within budget that holds none of the on-demand libraries', () => {
    expect(entryProblems(bundle({ modules: [pnpm('vue'), pnpm('axios')] }))).toEqual([])
  })

  it('fails an entry chunk over its budget', () => {
    expect(entryProblems(bundle({ bytes: ENTRY_BUDGET + 1 }))).toEqual([
      `_assets/main-abc.js is ${(ENTRY_BUDGET + 1).toLocaleString('en')} bytes, over its budget of ${ENTRY_BUDGET.toLocaleString('en')}.`,
    ])
  })

  it('counts bytes, not characters', () => {
    expect(entryProblems(bundle({ bytes: 0 }), { maxBytes: 3 })).toEqual([])
    const b = bundle()
    b['main-abc.js'].code = '😀'
    expect(entryProblems(b, { maxBytes: 3 })).toHaveLength(1)
  })

  it.each([
    'echarts',
    'zrender',
    '@codemirror/view',
    '@lezer/lr',
    'leaflet',
    'prosemirror-view',
    '@tiptap/extension-emoji',
  ])('fails an entry chunk that holds %s', pkg => {
    expect(entryProblems(bundle({ modules: [pnpm('vue'), pnpm(pkg)] }))).toEqual([
      `_assets/main-abc.js holds ${pkg}, which load on demand.`,
    ])
  })

  it('looks only at the named entry', () => {
    expect(entryProblems(bundle(), { entry: 'nope' })).toEqual([
      'There is no entry chunk named "nope".',
    ])
  })
})

describe('entryBudget', () => {
  it('fails the build with every problem and the way out', () => {
    const error = vi.fn()
    const plugin = entryBudget()
    plugin.writeBundle.call(
      { error },
      {},
      bundle({ bytes: ENTRY_BUDGET + 1, modules: [pnpm('echarts')] }),
    )
    expect(error).toHaveBeenCalledOnce()
    expect(error.mock.calls[0][0]).toMatch(/over its budget[\s\S]*holds echarts[\s\S]*ENTRY_BUDGET/)
  })

  it('lets a good build through', () => {
    const error = vi.fn()
    entryBudget().writeBundle.call({ error }, {}, bundle())
    expect(error).not.toHaveBeenCalled()
  })

  it('runs on every production build of the webapp', () => {
    const plugins = viteConfig({ mode: 'production', command: 'build' }).plugins.flat()
    expect(plugins.map(p => p?.name)).toContain('human:entry-budget')
  })
})
