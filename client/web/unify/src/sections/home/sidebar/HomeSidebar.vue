<template>
  <div class="flex h-full flex-col px-2 pb-4" data-test-id="home-sidebar">
    <CGroupedNav
      :groups="groups"
      :search-placeholder="$t('home.apps.search')"
      :no-results-label="$t('home.apps.noResults')"
      class="min-h-0 flex-1"
      @select="open"
    />
    <p v-if="!groups.length && !applications.loading" class="px-3 py-4 text-sm text-muted-color">
      {{ $t('home.apps.empty') }}
    </p>
  </div>
</template>

<script setup>
import {
  CONCERN_HUES,
  components,
  ownTile,
  resolveAppUrl,
  useApplicationsStore,
  useInternalLink,
} from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { GROUPS, appGroup, appTile } from '../builtinApps'

// Home's left sidebar: the applications the person sees, under the home page
// groups, each a row in its own icon and hue. One that cannot be opened is
// listed greyed. An application this app hosts is a link in place; any other
// opens as a page load.
const { CGroupedNav } = components
const { t } = useI18n()
const applications = useApplicationsStore()
const $appReachable = inject('$appReachable', null)
const { resolveInternalPath } = useInternalLink()

const openable = app => app.enabled && ($appReachable ? $appReachable(app) : true)

function row(app) {
  const href = resolveAppUrl(app.unify?.url)
  const inPlace = resolveInternalPath(href)
  return {
    key: String(app.applicationID),
    label: app.unify?.name || app.name,
    search: app.name,
    ...appTile(app, { ownTile, concernHues: CONCERN_HUES }),
    ...(inPlace ? { to: inPlace } : {}),
    disabled: !openable(app),
    href,
  }
}

const groups = computed(() =>
  GROUPS.map(group => ({
    key: group,
    label: t(`home.apps.groups.${group}`),
    items: applications.unifyOnly.filter(app => appGroup(app) === group).map(row),
  })).filter(group => group.items.length),
)

function open(item) {
  if (!item.to && item.href) window.location.assign(item.href)
}
</script>
