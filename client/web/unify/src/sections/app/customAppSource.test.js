import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { declarationDiffers, sourcePayload, useCustomAppSource } from './customAppSource'

const t = (k, p) => `${k}:${p?.reason || ''}`

describe('a custom app page as an editor holds it', () => {
  it('tells a changed declaration from the stored one, list by list and ask by ask', () => {
    const meta = { namespace: 'crm', modules: ['a', 'b'], askWrites: 'never' }
    expect(declarationDiffers({ ...meta }, meta)).toBe(false)
    expect(declarationDiffers({ ...meta, modules: ['a'] }, meta)).toBe(true)
    expect(declarationDiffers({ ...meta, askWrites: '' }, meta)).toBe(true)
    expect(declarationDiffers({ ...meta, namespace: 'other' }, meta)).toBe(true)
    expect(declarationDiffers({}, {})).toBe(false)
    expect(declarationDiffers({ modules: ['a', 'b'] }, meta, { bound: true })).toBe(true)
    expect(declarationDiffers({ ...meta, namespace: undefined }, meta, { bound: true })).toBe(false)
  })

  it('sends the whole declaration with the page', () => {
    expect(sourcePayload('9', '<p/>', { namespace: 'crm', modules: ['a'] })).toEqual({
      applicationID: '9',
      source: '<p/>',
      namespace: 'crm',
      modules: ['a'],
      writes: [],
      deletes: [],
      origins: [],
      automations: [],
      chatbots: [],
      askWrites: '',
      askDeletes: '',
      askAutomations: '',
      askLinks: '',
      links: false,
      fullscreen: false,
    })
  })

  it('counts switching full screen as a change, and sends it', () => {
    expect(declarationDiffers({ fullscreen: true }, {})).toBe(true)
    expect(declarationDiffers({ fullscreen: false }, {})).toBe(false)
    expect(declarationDiffers({ fullscreen: true }, { fullscreen: true })).toBe(false)
    expect(sourcePayload('9', '<p/>', { fullscreen: true }).fullscreen).toBe(true)
  })

  it('loads the stored page, counts an edit as a change, and saves it', async () => {
    const api = {
      applicationSourceRead: vi.fn(async () => ({
        source: '<p>1</p>',
        sourceMeta: { namespace: 'crm', modules: ['a'] },
      })),
      applicationSourceSet: vi.fn(async () => ({})),
    }
    const application = ref({
      applicationID: '9',
      sourceMeta: { namespace: 'crm', modules: ['a'], size: 8 },
    })
    const page = useCustomAppSource({ application, $SystemAPI: api, t })

    await page.load()
    expect(page.draft.value).toBe('<p>1</p>')
    expect(page.changed.value).toBe(false)

    page.draft.value = '<p>2</p>'
    expect(page.changed.value).toBe(true)
    await page.save()
    expect(api.applicationSourceSet).toHaveBeenCalledWith(
      expect.objectContaining({ applicationID: '9', source: '<p>2</p>', namespace: 'crm' }),
    )
  })

  it('saves a bound page with its namespace, which an editor never changes', async () => {
    const api = {
      applicationSourceRead: vi.fn(async () => ({ source: '', sourceMeta: {} })),
      applicationSourceSet: vi.fn(async () => ({})),
    }
    const application = ref({ applicationID: '9', sourceMeta: { namespace: 'crm', size: 0 } })
    const page = useCustomAppSource({ application, $SystemAPI: api, t, namespace: () => 'crm' })

    page.declaration.value = { modules: [] }
    expect(page.changed.value).toBe(false)
    await page.save()
    expect(api.applicationSourceSet).toHaveBeenCalledWith(
      expect.objectContaining({ namespace: 'crm' }),
    )
  })

  it('says why a page could not be read', async () => {
    const api = { applicationSourceRead: vi.fn(async () => Promise.reject(new Error('nope'))) }
    const page = useCustomAppSource({
      application: ref({ applicationID: '9' }),
      $SystemAPI: api,
      t,
    })
    await page.load()
    expect(page.problem.value).toBe('system.applications.editor.custom.unreadable:nope')
  })
})
