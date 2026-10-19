// All code snippets are one array in this system setting; every write re-reads
// it and changes only the snippet it is about, by id.
export const SETTING = 'code-snippets'

export function newSnippetID() {
  const bytes = crypto.getRandomValues(new Uint8Array(12))
  return [...bytes].map(b => b.toString(16).padStart(2, '0')).join('')
}

export function newSnippet() {
  return {
    id: newSnippetID(),
    name: '',
    description: '',
    script: '<script>\n\n</script>\n',
    enabled: true,
  }
}

export async function loadSnippets(api) {
  const values = await api.settingsList({ prefix: SETTING })
  const value = (values || []).find(v => v.name === SETTING)?.value
  return Array.isArray(value) ? value : []
}

async function write(api, list) {
  await api.settingsUpdate({ values: [{ name: SETTING, value: list }] })
  return list
}

export async function saveSnippet(api, snippet) {
  const list = await loadSnippets(api)
  const i = list.findIndex(s => s.id === snippet.id)
  if (i >= 0) {
    list.splice(i, 1, snippet)
  } else {
    list.push(snippet)
  }
  return write(api, list)
}

export async function deleteSnippet(api, id) {
  const list = await loadSnippets(api)
  return write(
    api,
    list.filter(s => s.id !== id),
  )
}

// Puts the snippets in the order of ids; any the caller did not know of keep
// their place after them.
export async function reorderSnippets(api, ids) {
  const list = await loadSnippets(api)
  const byID = new Map(list.map(s => [s.id, s]))
  const ordered = ids.map(id => byID.get(id)).filter(Boolean)
  const rest = list.filter(s => !ids.includes(s.id))
  return write(api, [...ordered, ...rest])
}
