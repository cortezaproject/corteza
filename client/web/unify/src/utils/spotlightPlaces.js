import { isAppUrlLocal, resolveAppUrl, resourceKind } from '@planetcrust/human-vue'

const trimSlash = path => (path.length > 1 ? path.replace(/\/+$/, '') : path)

// The screens the spotlight offers before and beside what the server finds:
// Home, every application the app menu would offer, and every admin screen
// the admin drawer would. `adminGroups` is reachableGroups' answer, empty for
// someone the admin area does not open for; `resolve` is the router's.
export function spotlightPlaces({ apps, appReachable, adminGroups, t, resolve }) {
  const home = resourceKind('console:dashboard')
  const application = resourceKind('system:application')

  const places = [{ name: t('navigation.home'), link: '/', icon: home.icon, hue: home.hue }]

  apps
    .filter(app => app.enabled && app.unify?.listed && isAppUrlLocal(app.unify.url))
    .filter(app => appReachable(app))
    .forEach(app => {
      places.push({
        name: app.unify.name || app.name,
        link: trimSlash(resolve(resolveAppUrl(app.unify.url)).fullPath),
        icon: application.icon,
        hue: application.hue,
      })
    })

  adminGroups.forEach(group => {
    group.items.forEach(entry => {
      const kind = resourceKind(entry.kind)
      places.push({
        name: t('navigation.search.places.admin', {
          name: t(`navigation.admin.items.${entry.key}`),
        }),
        link: resolve(entry.to).fullPath,
        icon: kind?.icon,
        hue: kind?.hue,
      })
    })
  })

  const seen = new Set()
  return places.filter(p => p.name && !seen.has(p.link) && seen.add(p.link))
}
