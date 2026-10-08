import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { flowByKey } from '../companion/flows'
import { clampStep, runSteps } from '../companion/shell'

// The companion's state: the flow open and on which step, the depth its Why
// panels read at, each project's drafts per flow (in memory only), the
// flows waiting for the one open to come back to them, and the banner a
// finished flow leaves on its section. Drafts are keyed by the chain root,
// so every version of a project shares them.
export const useCompanionStore = defineStore('project-companion', () => {
  const active = ref(null)
  // [{ key, root, step }] the flows that launched the one open, innermost last
  const callers = ref([])
  const step = ref(1)
  const whyOpen = ref(false)
  const hint = ref('')
  const applying = ref(false)
  const depths = ref({})
  const drafts = ref({})
  const banner = ref(null)

  const flow = computed(() => (active.value ? flowByKey(active.value.key) : null))
  const total = computed(() => flow.value?.steps.length || 0)

  const draft = computed(() =>
    active.value ? drafts.value[active.value.root]?.[active.value.key] || null : null,
  )

  const draftFor = (root, key) => drafts.value[root]?.[key] || null

  const depth = computed(() => (active.value ? depths.value[active.value.key] || 'plain' : 'plain'))

  const writeDraft = (root, key, value) => {
    drafts.value = { ...drafts.value, [root]: { ...(drafts.value[root] || {}), [key]: value } }
  }

  // Shows a flow on step 1, seeded by the flow from its previous draft.
  // Any banner a flow left is cleared. False when there is no such flow.
  async function start(key, root, ctx) {
    const f = flowByKey(key)
    if (!f) return false
    const seeded = await f.seed(ctx, draftFor(root, key) || undefined)
    writeDraft(root, key, seeded)
    banner.value = null
    active.value = { key, root }
    step.value = 1
    whyOpen.value = false
    hint.value = ''
    return true
  }

  // Opens a flow on its own, on step 1.
  async function open(key, root, ctx) {
    if (!flowByKey(key)) return
    await start(key, root, ctx)
    callers.value = []
  }

  // Opens a flow from the one open, which it comes back to, on the same step
  // and with its draft as it was, once it is applied or closed.
  async function launch(key, root, ctx) {
    if (!active.value) return open(key, root, ctx)
    const caller = { ...active.value, step: step.value }
    if (await start(key, root, ctx)) callers.value = [...callers.value, caller]
  }

  // Back to the flow that launched the one open.
  function backTo(caller) {
    callers.value = callers.value.slice(0, -1)
    active.value = { key: caller.key, root: caller.root }
    step.value = clampStep(caller.step, flowByKey(caller.key)?.steps.length || 0)
    whyOpen.value = false
    hint.value = ''
  }

  // Closes the flow, back to the one that launched it if any; its draft
  // stays for the next time it opens.
  function close() {
    const caller = callers.value[callers.value.length - 1]
    if (caller) return backTo(caller)
    active.value = null
    hint.value = ''
  }

  function goStep(n) {
    step.value = clampStep(n, total.value)
    whyOpen.value = false
    hint.value = ''
  }

  function patch(changes) {
    if (!active.value || !changes || !Object.keys(changes).length) return
    const { root, key } = active.value
    writeDraft(root, key, { ...draft.value, ...changes })
    hint.value = ''
  }

  function setDepth(value) {
    if (active.value) depths.value = { ...depths.value, [active.value.key]: value }
  }

  function toggleWhy() {
    whyOpen.value = !whyOpen.value
  }

  function setHint(text) {
    hint.value = text || ''
  }

  // Runs the flow's apply steps in order. On success a launched flow goes
  // back to the flow that launched it, whose `resume` takes what it did;
  // any other closes back to step 1 and its section shows the banner,
  // holding what each step resolved to. On a failure the flow stays open,
  // its draft rebased on what is now live and on the steps that went
  // through, and the result says what went through and what did not.
  async function apply(ctx, message) {
    if (!flow.value || applying.value) return null
    const { root, key } = active.value
    applying.value = true
    try {
      const result = await runSteps(flow.value.applySteps(draft.value, ctx))
      const caller = callers.value[callers.value.length - 1]
      if (result.ok && caller) {
        const back = { key, flow: flow.value, draft: draft.value, result }
        const resume = flowByKey(caller.key)?.resume
        if (resume) {
          const was = draftFor(caller.root, caller.key)
          const next = await Promise.resolve()
            .then(() => resume(was, back, ctx))
            .catch(() => was)
          writeDraft(caller.root, caller.key, next)
        }
        backTo(caller)
      } else if (result.ok) {
        banner.value = {
          key,
          root,
          message,
          applied: result.applied.map(s => ({ type: s.type, key: s.key, value: s.value })),
        }
        active.value = null
        step.value = 1
        whyOpen.value = false
        hint.value = ''
      } else if (flow.value.rebase) {
        writeDraft(root, key, flow.value.rebase(draft.value, ctx, result))
      }
      return result
    } finally {
      applying.value = false
    }
  }

  const bannerFor = computed(
    () => (root, key) =>
      banner.value && banner.value.root === root && banner.value.key === key ? banner.value : null,
  )

  function dismissBanner() {
    banner.value = null
  }

  return {
    active,
    callers,
    step,
    whyOpen,
    hint,
    applying,
    flow,
    total,
    draft,
    depth,
    banner,
    bannerFor,
    draftFor,
    open,
    launch,
    close,
    goStep,
    patch,
    setDepth,
    toggleWhy,
    setHint,
    apply,
    dismissBanner,
  }
})
