// A namespace's own pages and record pages, where its "hide sidebar" applies;
// its admin screens keep the sidebar, which is their navigation.
const PUBLIC_ROUTES = new Set(['pages', 'page', 'page.record'])

// Whether the namespace the route is in hides the sidebar on this route;
// `namespaceOf` finds a namespace by the slug or ID in the URL.
export function namespaceHidesSidebar(route, namespaceOf) {
  if (!PUBLIC_ROUTES.has(route?.name)) return false
  const slug = route.params?.slug
  return !!(slug && namespaceOf(slug)?.meta?.hideSidebar)
}
