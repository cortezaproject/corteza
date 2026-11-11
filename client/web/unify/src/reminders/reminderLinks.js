// The record page a reminder's link names, if any.
export function recordRoute(reminder) {
  const link = reminder?.payload?.link
  return link?.params ? { name: link.name || 'page.record', params: link.params } : null
}

// A reminder's name: its title, else its link's label; empty when it has neither.
export const titleOf = reminder => reminder?.payload?.title || reminder?.payload?.link?.label || ''
