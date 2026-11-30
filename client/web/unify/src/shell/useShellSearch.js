import { computed, inject, provide, ref } from 'vue'

import { builtinKey } from '@/sections/home/builtinApps'
import { adminNav, reachableGroups } from '@/sections/admin/sidebar/adminNav'
import { spotlightPlaces } from '@/utils/spotlightPlaces'

export const SEARCH_GROUPS = [
  'places',
  'projects',
  'apps',
  'modules',
  'charts',
  'automation',
  'people',
  'desk',
  'records',
]
export const SEARCH_KINDS = [
  'place',
  'application',
  'project',
  'policy',
  'aiSystem',
  'namespace',
  'module',
  'page',
  'chart',
  'workflow',
  'taq',
  'agent',
  'chatbot',
  'user',
  'role',
  'request',
  'record',
]
export const SEARCH_HINTS = ['kind', 'move', 'open', 'newTab', 'close']
export const SEARCH_KEYS = ['tab', 'ctrl', 'esc']

// Every text the topbar search shows, in the person's language.
export function searchLabelsOf(t) {
  const each = (keys, group) =>
    Object.fromEntries(keys.map(k => [k, t(`navigation.search.${group}.${k}`)]))
  return {
    label: t('navigation.search.label'),
    filters: t('navigation.search.filters'),
    placeholder: t('navigation.search.placeholder'),
    recentlyOpened: t('navigation.search.recentlyOpened'),
    disabled: t('navigation.search.disabled'),
    clearHistory: t('navigation.search.clearHistory'),
    all: t('navigation.search.all'),
    groups: each(SEARCH_GROUPS, 'groups'),
    kinds: each(SEARCH_KINDS, 'kinds'),
    searchRecords: query => t('navigation.search.searchRecords', { query }),
    noResults: query => t('navigation.search.noResults', { query }),
    noResultsIn: (group, query) => t('navigation.search.noResultsIn', { group, query }),
    elsewhere: count => t('navigation.search.elsewhere', { count }),
    searching: t('navigation.search.searching'),
    resultCount: count => t('navigation.search.resultCount', { count }),
    noRecords: query => t('navigation.search.noRecords', { query }),
    recordsUnavailable: t('navigation.search.recordsUnavailable'),
    unavailable: t('navigation.search.unavailable'),
    retryHint: t('navigation.search.retryHint'),
    kindsFailed: kinds => t('navigation.search.kindsFailed', { kinds }),
    noResultsHint: t('navigation.search.noResultsHint'),
    hints: each(SEARCH_HINTS, 'hints'),
    keys: each(SEARCH_KEYS, 'keys'),
    notFoundNamespace: t('navigation.search.notFoundNamespace'),
    notFoundPage: t('navigation.search.notFoundPage'),
    recordRedirectError: t('navigation.search.recordRedirectError'),
  }
}

// The profile menu's pages on the auth server, as the topbar's settings leave
// them in that menu
export function accountPages(authURL, topbar = {}) {
  if (!authURL) return []
  const base = authURL.replace(/\/+$/, '')
  return [
    !topbar.hideProfileLink && { key: 'profile', href: base },
    !topbar.hideChangePasswordLink && { key: 'changePassword', href: `${base}/change-password` },
  ].filter(Boolean)
}

// The topbar search as the shell wires it: whether the instance has it, the
// places it offers by name, its texts, and `$search` for any screen to open it
// or to add places of its own (a project's stages), by the name of whoever
// set them.
export function useShellSearch({
  settings,
  applicationsStore,
  rbacStore,
  appReachable,
  router,
  t,
}) {
  const searchRef = ref(null)
  const $Auth = inject('$Auth', null)

  const available = computed(() => settings.get('ui.topbar.showSearch', false) === true)

  const contextPlaces = ref({})
  const setPlaces = (source, places) => {
    const next = { ...contextPlaces.value }
    if (places?.length) next[source] = places
    else delete next[source]
    contextPlaces.value = next
  }

  provide('$search', {
    available,
    open: () => searchRef.value?.open(),
    setPlaces,
  })

  const adminReachable = computed(() =>
    applicationsStore.unifyOnly.some(app => builtinKey(app) === 'admin' && appReachable(app)),
  )

  const places = computed(() => {
    if (!available.value) return []
    return [
      ...Object.values(contextPlaces.value).flat(),
      ...spotlightPlaces({
        apps: applicationsStore.unifyOnly,
        appReachable,
        adminGroups: adminReachable.value
          ? reachableGroups(adminNav, {
              can: (component, operation) => rbacStore.can(component, operation),
              federation: settings.get('federation.enabled', false),
            })
          : [],
        account: accountPages($Auth?.authURL, settings.get('ui.topbar', {}) || {}),
        t,
        resolve: to => router.resolve(to),
      }),
    ]
  })

  const labels = computed(() => searchLabelsOf(t))

  return { searchRef, available, places, labels, setPlaces }
}
