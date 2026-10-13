import { reactive } from 'vue'

// A group's display name: its short name, else its handle, else its ID.
export function groupLabel(group) {
  return group.meta?.short || group.handle || group.userGroupID
}

// User group names by userGroupID for a list page. `remember` records groups
// the page already holds; `resolve` fetches the rest in one call, deleted
// groups included, and never asks twice for the same ID.
export function useGroupNames($SystemAPI) {
  const names = reactive({})

  function remember(groups) {
    for (const g of groups || []) names[g.userGroupID] = groupLabel(g)
  }

  async function resolve(ids) {
    const missing = [...new Set(ids)].filter(id => id && id !== '0' && !(id in names))
    if (!missing.length) return

    for (const id of missing) names[id] = ''
    try {
      const { set = [] } = await $SystemAPI.userGroupList({
        userGroupID: missing,
        deleted: '1',
        limit: missing.length,
      })
      remember(set)
    } catch (e) {
      console.error('Failed to load user groups:', e)
    }
  }

  return { names, remember, resolve }
}
