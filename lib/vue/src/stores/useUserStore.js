import { system } from '@planetcrust/human-js'
import { defineStore } from 'pinia'
import { computed, inject, reactive, toRef } from 'vue'

export const useUserStore = defineStore('user', () => {
  const $SystemAPI = inject('$SystemAPI')

  const state = reactive({
    pending: false,
    set: [],
  })

  // Users by userID and by username; the first in the set wins where two share
  // a key.
  const index = computed(() => {
    const byID = new Map()
    const byUsername = new Map()
    state.set.forEach(user => {
      if (!byID.has(user.userID)) byID.set(user.userID, user)
      if (!byUsername.has(user.username)) byUsername.set(user.username, user)
    })
    return { byID, byUsername }
  })

  const findByID = computed(() => {
    const { byID } = index.value
    return ID => byID.get(ID)
  })

  const findByUsername = computed(() => {
    const { byUsername } = index.value
    return username => byUsername.get(username)
  })

  // User list reads under way, by filter: a caller asking for the same filter
  // while one runs shares it.
  const inflightLoads = new Map()

  function load(filter) {
    const key = JSON.stringify(filter ?? null)
    if (!inflightLoads.has(key)) {
      inflightLoads.set(
        key,
        fetchList(filter).finally(() => inflightLoads.delete(key)),
      )
    }
    return inflightLoads.get(key)
  }

  async function fetchList(filter) {
    state.pending = true
    try {
      const { set: userSet = [] } = await $SystemAPI.userList(filter)
      updateSet(userSet)
      return userSet
    } catch (error) {
      console.error('Failed to load users:', error)
      throw error
    } finally {
      state.pending = false
    }
  }

  // Lookups not yet answered, by userID: a second caller waits for the first
  // rather than asking again, and IDs asked for in the same tick share one call.
  const inflightUsers = new Map() // userID -> Promise
  let pendingUsers = null // { ids, promise, resolve, reject } for the next flush

  async function flushUsers() {
    const batch = pendingUsers
    pendingUsers = null
    const ids = [...batch.ids]

    state.pending = true
    try {
      const { set: userSet = [] } = await $SystemAPI.userList({ userID: ids })
      updateSet(userSet)
      batch.resolve()
    } catch (error) {
      console.error('Failed to resolve users:', error)
      batch.reject(error)
    } finally {
      ids.forEach(id => inflightUsers.delete(id))
      state.pending = false
    }
  }

  // Fetches only IDs neither cached nor already being fetched — for batch
  // resolution of encountered user refs. Rejects when the lookup fails.
  async function resolveUsers(list) {
    if (!list?.length) return

    const { byID } = index.value
    const wanted = [...new Set(list.filter(userID => userID && !byID.has(userID)))]

    if (wanted.length === 0) return

    const missing = wanted.filter(userID => !inflightUsers.has(userID))
    if (missing.length) {
      if (!pendingUsers) {
        const batch = { ids: new Set() }
        batch.promise = new Promise((resolve, reject) => {
          batch.resolve = resolve
          batch.reject = reject
        })
        pendingUsers = batch
        queueMicrotask(flushUsers)
      }

      missing.forEach(userID => {
        pendingUsers.ids.add(userID)
        inflightUsers.set(userID, pendingUsers.promise)
      })
    }

    await Promise.all(wanted.map(userID => inflightUsers.get(userID)))
  }

  function updateSet(newSet) {
    const userSet = (Array.isArray(newSet) ? newSet : [newSet])
      .filter(u => !!u)
      .map(i => new system.User(i))

    if (state.set.length === 0) {
      state.set = userSet
      return
    }

    userSet.forEach(newItem => {
      const oldIndex = state.set.findIndex(({ userID }) => userID === newItem.userID)
      if (oldIndex > -1) {
        state.set.splice(oldIndex, 1, newItem)
      } else {
        state.set.push(newItem)
      }
    })
  }

  function storeUsers(users) {
    updateSet(users)
  }

  function removeUsers(ids) {
    const idList = (Array.isArray(ids) ? ids : [ids]).map(String).filter(Boolean)
    if (!idList.length) return
    state.set = state.set.filter(u => !idList.includes(String(u.userID)))
  }

  return {
    pending: toRef(state, 'pending'),
    set: toRef(state, 'set'),

    findByID,
    findByUsername,

    load,
    resolveUsers,
    storeUsers,
    removeUsers,
  }
})
