import { computed, inject, ref, toValue, watch } from 'vue'
import { userReads } from '../config/projectRoles'
import { submissionFromApi } from '../config/comply'
import { DASHBOARD_REGIMES } from '../config/compliance'
import { liveVersion, useConsoleStore, workingVersion } from '../stores/console'

// One project's Comply records for the Compliance dashboard: under each
// regime the viewer reads by the chain's live matrix (else its working
// version's), its records, each with the obligation it answers. `root` is the
// chain's root; empty, nothing is read.
export function useComplianceRecords(root) {
  const $SystemAPI = inject('$SystemAPI')
  const store = useConsoleStore()

  const regimes = ref([])
  const pending = ref(false)
  const failed = ref(false)

  const versions = computed(() => {
    const id = toValue(root)
    return id ? store.versionsFor({ projectID: id }) : []
  })
  const versionName = id => versions.value.find(v => v.id === String(id))?.label || ''
  // The version a record opens on in Comply: its own, else the chain's.
  const versionOf = s =>
    versions.value.find(v => v.id === s.revisionID) ||
    liveVersion(versions.value) ||
    workingVersion(versions.value)

  const loadRegime = async (projectID, r) => {
    const [{ set = [] }, cat] = await Promise.all([
      $SystemAPI.projectSubmissionList({ projectID, regime: r.regime }),
      $SystemAPI.projectSubmissionCatalogue({ projectID, regime: r.regime }),
    ])
    const obligations = cat?.obligations || []
    const obligationOf = key => obligations.find(o => o.key === key) || null
    return {
      ...r,
      subs: set.map(raw => {
        const s = submissionFromApi(raw)
        return { ...s, regimeKey: r.key, obligationOf: obligationOf(s.obligation) }
      }),
    }
  }

  let asked = 0
  const load = async id => {
    const mine = ++asked
    regimes.value = []
    failed.value = false
    if (!id) return
    pending.value = true
    try {
      if (!store.hasVersions(id)) await store.listRevisions(id)
      const vv = store.versionsFor({ projectID: id })
      const head = liveVersion(vv) || workingVersion(vv)
      const project = head ? store.projectById(head.id) || { projectID: head.id } : null
      const roles = project
        ? store.rolesFor(project).length
          ? store.rolesFor(project)
          : await store.loadRoles(project)
        : []
      const read = DASHBOARD_REGIMES.filter(r => userReads(roles, store.currentUserID, r.area))
      const loaded = await Promise.all(read.map(r => loadRegime(id, r)))
      const actors = loaded.flatMap(r => r.subs.map(s => s.createdBy)).filter(x => Number(x))
      await store.ensureUsers(actors).catch(() => {})
      if (mine === asked) regimes.value = loaded
    } catch {
      if (mine === asked) failed.value = true
    } finally {
      if (mine === asked) pending.value = false
    }
  }

  watch(() => toValue(root), load, { immediate: true })

  // Every record, each with its regime.
  const records = computed(() => regimes.value.flatMap(r => r.subs.map(s => ({ ...s, regime: r }))))

  return {
    regimes,
    records,
    pending,
    failed,
    versionName,
    versionOf,
    reload: () => load(toValue(root)),
  }
}
