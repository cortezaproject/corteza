<template>
  <!-- App items -->
  <CDraggableList
    v-if="areAppsVisible"
    v-model="ordered"
    :class="containerClass"
    :disabled="!canReorder"
    filter="[data-app-disabled], button"
  >
    <!-- Tagless, so the tiles stay direct children of the sortable while
         still animating to their new places once a drop settles. -->
    <TransitionGroup move-class="transition-transform duration-300 ease-in-out">
      <div
        v-for="app in filteredApps"
        :key="app.applicationID"
        data-drag-item
        :data-app-disabled="isOpenable(app) ? undefined : ''"
        class="relative group/tile"
      >
        <a
          :href="isOpenable(app) ? getAppUrl(app) : '#'"
          target="_self"
          :class="[
            itemClass,
            {
              'cursor-pointer group': isOpenable(app),
              'cursor-not-allowed opacity-50': !isOpenable(app),
              '!border-primary bg-primary/5': variant !== 'grid' && isActiveApp(app),
            },
          ]"
          @click="onItemClick($event, app)"
        >
          <!-- List and tile variants -->
          <template v-if="variant !== 'grid'">
            <img
              v-if="!app.meta?.icon"
              :src="getAppLogoUrl(app)"
              @error="onAppLogoError"
              :alt="app.unify?.name || app.name"
              class="w-10 h-10 object-contain rounded-lg shrink-0"
              loading="lazy"
            />
            <CEntityLabel
              class="flex-1"
              :icon="app.meta?.icon ? ownTile(app.meta, 'system:application').icon : ''"
              :hue="ownTile(app.meta, 'system:application').hue"
              :tile="variant !== 'grid' && isActiveApp(app) ? 'solid' : 'soft'"
              :lift="isOpenable(app) && !isActiveApp(app)"
            >
              <template #title>
                <template v-if="app.applicationID === applicationsStore.homeID">
                  {{ nameParts(app).head }}
                  <span class="whitespace-nowrap">
                    {{ nameParts(app).tail }}
                    <i
                      class="pi pi-home text-[0.85em] text-muted-color"
                      data-test-id="app-tile-home"
                      role="img"
                      :title="homeBadge"
                      :aria-label="homeBadge"
                    />
                  </span>
                </template>
                <template v-else>{{ app.unify?.name || app.name }}</template>
              </template>
              <template v-if="describe(app)" #subtitle>
                <span data-test-id="app-tile-description">
                  <CMarkdownLine :source="describe(app)" />
                </span>
              </template>
            </CEntityLabel>
          </template>

          <!-- Grid variant -->
          <template v-else>
            <Card
              :pt="{
                body: { class: 'grow justify-center gap-0 pt-1 pb-5' },
                title: { class: 'text-center line-clamp-2 group-hover:line-clamp-none' },
              }"
              :class="[
                'group w-80 overflow-hidden transition-all duration-100',
                isOpenable(app)
                  ? 'cursor-pointer hover:shadow-lg hover:scale-105 hover:text-primary'
                  : 'cursor-not-allowed',
              ]"
            >
              <template #header>
                <div v-if="app.meta?.icon" class="grid place-items-center pt-6 pb-2">
                  <CIconTile
                    :icon="ownTile(app.meta, 'system:application').icon"
                    :hue="ownTile(app.meta, 'system:application').hue"
                    tile="soft"
                    :lift="isOpenable(app)"
                    class="!w-16 !h-16 !rounded-2xl"
                    data-test-id="app-tile-icon"
                  >
                    <i
                      :class="[ownTile(app.meta, 'system:application').icon, '!text-2xl']"
                      aria-hidden="true"
                    />
                  </CIconTile>
                </div>
                <img
                  v-else
                  :src="getAppLogoUrl(app)"
                  @error="onAppLogoError"
                  :alt="app.unify?.name || app.name"
                  class="w-full h-40 object-contain"
                  loading="lazy"
                  decoding="async"
                />
              </template>
              <template #title>
                <template v-if="app.applicationID === applicationsStore.homeID">
                  {{ nameParts(app).head }}
                  <span class="whitespace-nowrap">
                    {{ nameParts(app).tail }}
                    <i
                      class="pi pi-home text-[0.85em] text-muted-color"
                      data-test-id="app-tile-home"
                      role="img"
                      :title="homeBadge"
                      :aria-label="homeBadge"
                    />
                  </span>
                </template>
                <template v-else>{{ app.unify?.name || app.name }}</template>
              </template>
              <template v-if="describe(app)" #subtitle>
                <span class="block text-center break-words" data-test-id="app-tile-description">
                  <CMarkdownLine :source="describe(app)" />
                </span>
              </template>
            </Card>
          </template>
        </a>
        <Button
          v-if="canPickHome"
          icon="pi pi-ellipsis-v"
          text
          size="small"
          severity="secondary"
          :aria-label="labels.tileMenu"
          data-test-id="app-tile-menu"
          class="!absolute top-1 right-1 opacity-0 transition-opacity group-hover/tile:opacity-100 focus-visible:opacity-100"
          @click="openTileMenu($event, app)"
        />
      </div>
    </TransitionGroup>
  </CDraggableList>

  <!-- Empty state; a grouped list leaves it to its host -->
  <div v-else-if="!group" :class="emptyClass">
    <span :class="variant === 'grid' ? 'text-muted-color text-lg' : 'text-muted-color text-sm'">
      {{ query ? noResultsText : noAppsText }}
    </span>
  </div>

  <Menu ref="tileMenu" :model="tileMenuItems" popup />
</template>

<script setup>
import CMarkdownLine from '../CMarkdownLine.vue'
import { computed, inject, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Button from 'primevue/button'
import Menu from 'primevue/menu'
import { useToast } from 'primevue/usetoast'
import CDraggableList from '../drag/CDraggableList.vue'
import { useRBACStore } from '../../composables/useRBAC'
import { useInternalLink } from '../../composables/useInternalLink'
import { useApplicationsStore } from '../../stores/useApplicationsStore'
import { appIconFallback, resolveAppLogoUrl } from '../../utils/appIcons'
import { ownTile } from '../../utils/itemIcons'
import CIconTile from '../card/CIconTile.vue'
import CEntityLabel from '../card/CEntityLabel.vue'
import { resolveAppUrl } from '../../utils/appUrl'

const $appIconMap = inject('$appIconMap', {})

// The host app decides which entries it can actually open; without one every
// entry is openable, which is what a registry with no access control means.
const $appReachable = inject('$appReachable', null)

// An entry the user cannot open reads the same as a switched-off one: shown,
// greyed, inert. Hiding it instead would leave the menu silently shorter than
// the registry, with nothing saying why.
const isOpenable = app => app.enabled && ($appReachable ? $appReachable(app) : true)

const props = defineProps({
  query: {
    type: String,
    default: '',
  },
  variant: {
    type: String,
    default: 'list', // 'list' | 'grid' | 'tile'
  },
  // Lists only the applications in this home page group ('' lists them all).
  group: {
    type: String,
    default: '',
  },
  // The group an application sits in; the host may fill in one it leaves empty.
  groupOf: {
    type: Function,
    default: app => app.unify?.group || 'build',
  },
  // The one line under an application's name.
  describe: {
    type: Function,
    default: app => app.meta?.description || '',
  },
  noAppsText: {
    type: String,
    default: 'No applications',
  },
  noResultsText: {
    type: String,
    default: 'No applications found',
  },
  labels: {
    type: Object,
    default: () => ({
      tileMenu: 'Application options',
      setHome: 'Set as Home',
      clearHome: 'Remove as Home',
      homeSetTitle: 'Home page set',
      homeSet: '{app} now opens when you sign in or select Home.',
      homeClearedTitle: 'Home page removed',
      homeCleared: '{app} no longer opens when you sign in or select Home.',
      homeErrorTitle: 'Your home page could not be changed',
      homeOwn: 'Your home page',
      homeGlobal: 'Home page for everyone',
    }),
  },
})

const $SystemAPI = inject('$SystemAPI')
const applicationsStore = useApplicationsStore()
const route = useRoute()

const isActiveApp = app => {
  const url = app.unify?.url
  if (!url) return false
  const base = '/' + url.toLowerCase().replace(/^\/|\/$/g, '')
  const path = route.path.toLowerCase()
  return path === base || path.startsWith(base + '/')
}

const { onAnchorClick } = useInternalLink()

// Left-click on an app the current SPA hosts internally routes client-side
// (no reload, no splash). Anything else (other app, external, modified click)
// falls through to the anchor's native navigation, preserving prior behavior.
const onItemClick = (event, app) => {
  if (!isOpenable(app)) {
    event.preventDefault()
    return
  }
  onAnchorClick(event, getAppUrl(app))
}

const apps = computed(() => applicationsStore.unifyOnly)
const canReorder = computed(() => applicationsStore.apps.some(a => a.canUpdateApplication))

const normalizedQuery = computed(() => (props.query || '').trim().toUpperCase())

const isAppVisible = app => {
  if (props.group && props.groupOf(app) !== props.group) return false
  const q = normalizedQuery.value
  if (!q) return true
  return (
    (app.name?.toUpperCase() || '').includes(q) ||
    (app.unify?.name?.toUpperCase() || '').includes(q)
  )
}

const filteredApps = computed(() => apps.value.filter(isAppVisible))
const areAppsVisible = computed(() => filteredApps.value.length > 0)

// How many entries show, so a host can hide the heading of an empty group.
const emit = defineEmits(['visible-count'])
watch(
  () => filteredApps.value.length,
  count => emit('visible-count', count),
  { immediate: true },
)

const getAppLogoUrl = app => resolveAppLogoUrl(app, $SystemAPI.baseURL, $appIconMap)
const onAppLogoError = appIconFallback($appIconMap)

const getAppUrl = app => resolveAppUrl(app.unify?.url)

// The per-tile menu picks the user's own home application.
const toast = useToast()
const rbac = useRBACStore()
const canPickHome = computed(() => rbac.can('system/', 'application.flag.self'))

const tileMenu = ref(null)
const tileMenuApp = ref(null)

const openTileMenu = (event, app) => {
  tileMenuApp.value = app
  tileMenu.value.toggle(event)
}

// The home badge rides with the name's last word, so a wrapping name never
// leaves it alone on a line.
const nameParts = app => {
  const name = (app.unify?.name || app.name || '').trim()
  const at = name.lastIndexOf(' ')
  return { head: at === -1 ? '' : name.slice(0, at), tail: name.slice(at + 1) }
}

// The badge names whose pick the home application is.
const homeBadge = computed(() =>
  applicationsStore.ownHomeID ? props.labels.homeOwn : props.labels.homeGlobal,
)

const pickHome = async (app, set) => {
  const name = app.unify?.name || app.name
  try {
    await applicationsStore.setOwnHome(set ? app.applicationID : '')
    toast.add({
      severity: 'success',
      summary: set ? props.labels.homeSetTitle : props.labels.homeClearedTitle,
      detail: (set ? props.labels.homeSet : props.labels.homeCleared).replace('{app}', name),
      life: 4000,
    })
  } catch (error) {
    toast.add({
      severity: 'error',
      summary: props.labels.homeErrorTitle,
      detail: error?.message || String(error),
      life: 6000,
    })
  }
}

const tileMenuItems = computed(() => {
  const app = tileMenuApp.value
  if (!app) return []

  const isHome = applicationsStore.ownHomeID === app.applicationID
  return [
    {
      label: isHome ? props.labels.clearHome : props.labels.setHome,
      icon: isHome ? 'pi pi-times' : 'pi pi-home',
      command: () => pickHome(app, !isHome),
    },
  ]
})

// The list being dragged is the filtered one, but the order being saved is the
// whole one. The visible apps are put back into the slots they already occupy,
// in their new sequence, so an app hidden by the search keeps its place instead
// of being displaced by an index that never referred to it.
const ordered = computed({
  get: () => filteredApps.value,
  set: next => {
    const slots = []
    apps.value.forEach((app, i) => {
      if (isAppVisible(app)) slots.push(i)
    })

    const full = [...apps.value]
    slots.forEach((slot, i) => {
      full[slot] = next[i]
    })

    applicationsStore.reorder(full)
  },
})

// Layout classes
const containerClass = computed(
  () =>
    ({
      list: 'flex flex-col gap-3',
      tile: 'grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-3',
    })[props.variant] || 'flex flex-wrap justify-center gap-7',
)

const itemClass = computed(() =>
  props.variant === 'grid'
    ? 'block'
    : 'flex items-center gap-3 px-3 py-2.5 pr-10 h-full rounded-lg border border-surface hover:bg-emphasis hover:border-primary transition-all duration-150 no-underline text-color',
)

const emptyClass = computed(() =>
  props.variant === 'grid'
    ? 'flex justify-center items-center mt-20 w-full'
    : 'flex items-center justify-center',
)
</script>
