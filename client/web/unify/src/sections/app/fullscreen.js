// Whether the custom application the route opens declares itself full screen,
// which leaves the shell without its topbar; `appForPath` finds the registry
// application serving a path.
export function appHidesTopbar(route, appForPath) {
  if (route?.name !== 'app') return false
  return !!appForPath(route.path)?.sourceMeta?.fullscreen
}
