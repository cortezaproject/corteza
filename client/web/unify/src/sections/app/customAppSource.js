import { computed, ref, toValue } from 'vue'

const LISTS = ['modules', 'writes', 'deletes', 'origins', 'automations', 'chatbots']
const ASKS = ['askWrites', 'askDeletes', 'askAutomations', 'askLinks']

// Whether a declaration differs from the one stored; a page bound to a
// namespace has none of its own to differ in.
export const declarationDiffers = (d = {}, meta = {}, { bound = false } = {}) =>
  (!bound && (d.namespace || '') !== (meta.namespace || '')) ||
  LISTS.some(k => (d[k] || []).join() !== (meta[k] || []).join()) ||
  ASKS.some(k => (d[k] || '') !== (meta[k] || '')) ||
  !!d.links !== !!meta.links ||
  !!d.fullscreen !== !!meta.fullscreen

// What `applicationSourceSet` takes for a page and its declaration. The
// declaration is sent whole: leaving it out would empty what the app may read.
export const sourcePayload = (applicationID, source, d = {}) => ({
  applicationID,
  source,
  namespace: d.namespace || '',
  ...Object.fromEntries(LISTS.map(k => [k, d[k] || []])),
  ...Object.fromEntries(ASKS.map(k => [k, d[k] || ''])),
  links: !!d.links,
  fullscreen: !!d.fullscreen,
})

// A custom application's page and declaration as an editor holds them: what
// the server last stored, what is being edited, and the read and the write.
// The page goes through the endpoint the MCP tool uses, so the same rules
// refuse the same documents however they arrive. `namespace`, when it returns a
// slug, is the namespace the page is bound to: it is saved with the page and
// never counts as a change.
export function useCustomAppSource({ application, $SystemAPI, t, namespace = () => '' }) {
  const source = ref('')
  const draft = ref('')
  const declaration = ref({})
  const problem = ref('')

  const stored = computed(() => toValue(application)?.sourceMeta || { size: 0 })
  const changed = computed(
    () =>
      draft.value !== source.value ||
      declarationDiffers(declaration.value, stored.value, { bound: !!toValue(namespace) }),
  )

  async function load() {
    source.value = ''
    draft.value = ''
    problem.value = ''
    const app = toValue(application)
    if (!app?.applicationID) return

    try {
      const rsp = await $SystemAPI.applicationSourceRead({ applicationID: app.applicationID })
      source.value = rsp.source || ''
      draft.value = source.value
      declaration.value = { ...(rsp.sourceMeta || {}) }
    } catch (e) {
      problem.value = t('system.applications.editor.custom.unreadable', {
        reason: e?.message || String(e),
      })
    }
  }

  async function save() {
    const app = toValue(application)
    const bound = toValue(namespace)
    const d = bound ? { ...declaration.value, namespace: bound } : declaration.value
    await $SystemAPI.applicationSourceSet(sourcePayload(app.applicationID, draft.value, d))
  }

  return { source, draft, declaration, problem, changed, load, save }
}
