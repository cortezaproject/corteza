const unsafeInFileName = /[/\\?%*:|"<>.]/g

// Downloads the workflows, with their triggers, as one file the server
// writes. A selection the server refuses throws its message.
export async function exportWorkflows($AutomationAPI, workflowIDs = [], fileName = '') {
  const name = fileName.replace(unsafeInFileName, '').trim() || 'workflows-export'
  const endpoint = $AutomationAPI.workflowExportEndpoint({ filename: encodeURIComponent(name) })
  const query = new URLSearchParams({ workflowID: workflowIDs.join(',') })
  const token = $AutomationAPI.accessTokenFn ? $AutomationAPI.accessTokenFn() : ''

  const rsp = await fetch(`${$AutomationAPI.baseURL}${endpoint}?${query}`, {
    headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
  })
  if (!rsp.ok || (rsp.headers.get('content-type') || '').includes('json')) {
    const body = await rsp.json().catch(() => ({}))
    throw new Error(body?.error?.message || rsp.statusText)
  }

  const link = document.createElement('a')
  link.href = URL.createObjectURL(await rsp.blob())
  link.download = `${name}.yaml`
  link.click()
  URL.revokeObjectURL(link.href)
}
