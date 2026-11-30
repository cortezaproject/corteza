import { isAppUrlLocal, resolveAppUrl, resourceKind } from '@planetcrust/human-vue'

import { appDescription, builtinKey } from '@/sections/home/builtinApps'

const trimSlash = path => (path.length > 1 ? path.replace(/\/+$/, '') : path)

// A message that may not exist, empty when it does not
const optional = (t, key) => {
  const text = t(key)
  return text && text !== key ? text : ''
}

const wordsOf = (t, key) =>
  optional(t, `navigation.search.places.words.${key}`)
    .split(',')
    .map(w => w.trim())
    .filter(Boolean)

// The screens the spotlight offers before and beside what the server finds:
// Home, every application the app menu would offer, every admin screen the
// admin drawer would, and the account pages the profile menu would. Each
// carries the words it answers to besides its name and a line saying what it
// is for. `adminGroups` is reachableGroups' answer, empty for someone the
// admin area does not open for; `account` is the profile menu's pages as
// `{ key, href }`; `resolve` is the router's.
export function spotlightPlaces({ apps, appReachable, adminGroups, account = [], t, resolve }) {
  const home = resourceKind('console:dashboard')
  const application = resourceKind('system:application')
  const user = resourceKind('system:user')

  const places = [{ name: t('navigation.home'), link: '/', icon: home.icon, hue: home.hue }]

  apps
    .filter(app => app.enabled && app.unify?.listed && isAppUrlLocal(app.unify.url))
    .filter(app => appReachable(app))
    .forEach(app => {
      const key = builtinKey(app)
      places.push({
        name: app.unify.name || app.name,
        link: trimSlash(resolve(resolveAppUrl(app.unify.url)).fullPath),
        icon: application.icon,
        hue: application.hue,
        about: appDescription(app, t),
        keywords: key ? wordsOf(t, `apps.${key}`) : [],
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
        about: optional(t, `navigation.search.places.about.${entry.key}`),
        keywords: wordsOf(t, entry.key),
      })
    })
  })

  account.forEach(({ key, href }) => {
    places.push({
      name: t('navigation.search.places.account', { name: t(`navigation.userSettings.${key}`) }),
      href,
      link: href,
      icon: user.icon,
      hue: user.hue,
      about: optional(t, `navigation.search.places.about.${key}`),
      keywords: wordsOf(t, key),
    })
  })

  const seen = new Set()
  return places.filter(p => p.name && !seen.has(p.link) && seen.add(p.link))
}
