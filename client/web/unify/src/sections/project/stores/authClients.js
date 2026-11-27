import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import { toAuthClient } from '../config/authClients'
import { listAll } from '@/utils/listAll'

// Build › Auth clients: each chain's clients and the user groups they may put
// people in, keyed by the chain root. A secret is never kept here; create and
// regenerate hand theirs to the caller, once.
export const useAuthClientsStore = defineStore('project-auth-clients', () => {
  const $SystemAPI = inject('$SystemAPI')

  const clientsByRoot = ref({})
  const groupsByRoot = ref({})

  const rootOf = project => String(project?.rootProjectID || project?.projectID || '')

  const clientsFor = computed(() => project => clientsByRoot.value[rootOf(project)] || [])
  const groupsFor = computed(() => project => groupsByRoot.value[rootOf(project)] || [])

  async function load(project) {
    const root = rootOf(project)
    const [{ set = [] }, groups] = await Promise.all([
      listAll($SystemAPI, 'authClientList', { projectID: root, limit: 1000, sort: 'name' }),
      listAll($SystemAPI, 'userGroupList', { projectID: root, limit: 1000 }).catch(() => ({
        set: [],
      })),
    ])
    clientsByRoot.value[root] = set.map(toAuthClient)
    groupsByRoot.value[root] = (groups.set || []).map(g => ({
      id: String(g.userGroupID),
      name: g.meta?.name || g.name || g.handle || String(g.userGroupID),
    }))
  }

  const put = (project, raw) => {
    const root = rootOf(project)
    const c = toAuthClient(raw)
    const list = clientsByRoot.value[root] || []
    clientsByRoot.value[root] = list.some(x => x.id === c.id)
      ? list.map(x => (x.id === c.id ? c : x))
      : [...list, c]
    return c
  }

  // The new client and its secret, which nothing reads back.
  async function create(project, payload) {
    const raw = await $SystemAPI.authClientCreate(payload)
    return { client: put(project, raw), secret: raw.secret || '' }
  }

  async function update(project, payload) {
    return put(project, await $SystemAPI.authClientUpdate(payload))
  }

  async function remove(project, id) {
    await $SystemAPI.authClientDelete({ clientID: id })
    const root = rootOf(project)
    clientsByRoot.value[root] = (clientsByRoot.value[root] || []).filter(c => c.id !== id)
  }

  // A fresh secret in place of the old one, which stops working.
  async function regenerateSecret(id) {
    const secret = await $SystemAPI.authClientRegenerateSecret({ clientID: id })
    return typeof secret === 'string' ? secret : secret?.secret || ''
  }

  return { clientsFor, groupsFor, load, create, update, remove, regenerateSecret }
})
