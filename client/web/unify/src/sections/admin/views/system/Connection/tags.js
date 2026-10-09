// The readable name of a connector's catalogue tag ("task-management"):
// its translation, else the tag in words ("Task management").
export const connectorTagLabel = (t, te, tag) => {
  const key = `system.connections.tags.${tag}`
  if (te(key)) return t(key)
  const words = String(tag || '')
    .replace(/[-_]+/g, ' ')
    .trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}
