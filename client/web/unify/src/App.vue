<template>
  <CLoaderLogo :show="loading" :logo-url="logoUrl" />

  <!-- Section whose registry application is disabled (enabled=false) -->
  <CAppDisabled v-if="!loading && !appEnabled" />

  <div v-else class="h-screen flex">
    <!-- Per-section left sidebar (only sections that declare one) -->
    <CSidebar v-if="hasSidebar" v-model="expanded">
      <template #body>
        <component :is="sidebarComponent" />
      </template>
    </CSidebar>

    <!-- Main content area. min-w-0 is load-bearing: without it the column's
         automatic minimum size is its content's min-content width, so a wide
         block (a record list with many columns) makes it wider than the space
         beside the sidebar and the margin carries the topbar off screen. -->
    <div
      class="flex-1 min-w-0 flex flex-col transition-[margin] duration-300"
      :style="{ marginInlineStart: contentMargin }"
    >
      <header>
        <ImpersonationBanner />
        <CTopbar
          v-if="!topbarHidden"
          v-model:sidebar-expanded="expanded"
          :sidebar-disabled="sidebarDisabled"
          :settings="topbarSettings"
          :home-url="topbarHomeURL"
          :labels="{
            appMenu: $t('navigation.appMenu'),
            home: $t('navigation.home'),
            version: $t('navigation.userSettings.version'),
            userSettingsProfile: $t('navigation.userSettings.profile'),
            userSettingsChangePassword: $t('navigation.userSettings.changePassword'),
            userSettingsLogout: $t('navigation.userSettings.logout'),
            userSettingsTheme: $t('navigation.userSettings.theme'),
            lightTheme: $t('navigation.themes.labels.light'),
            darkTheme: $t('navigation.themes.labels.dark'),
            userSettingsLanguage: $t('navigation.userSettings.language'),
            userSettingsDirection: $t('navigation.userSettings.textDirection'),
            systemSetting: $t('navigation.userSettings.system'),
            leftToRight: $t('navigation.textDirections.leftToRight'),
            rightToLeft: $t('navigation.textDirections.rightToLeft'),
          }"
          :custom-profile-items="customProfileItems"
          @app-menu-click="rightSidebarStore.open('app-list')"
        >
          <!-- Who else is near: the same resource, namespace or project, or section. -->
          <template #tools>
            <CPresencePill />
          </template>
          <template #right-tools>
            <Button
              v-if="searchAvailable"
              v-tooltip.bottom="$t('navigation.search.label')"
              icon="pi pi-search"
              severity="secondary"
              variant="text"
              rounded
              :class="searchRef?.visible && openTint('console:search')"
              @click="searchRef.open()"
            />
            <CMessagingSidebarButton v-if="messagingOpen && !topbarSettings.hideMessagingSidebar" />
          </template>
        </CTopbar>
        <!-- Somebody else just wrote a resource a screen here has open. -->
        <CLiveChangeStrip v-if="!topbarHidden" />
      </header>

      <main id="app-main" class="relative flex-1 overflow-hidden">
        <ErrorBoundary :reset-on="route.fullPath">
          <RouterView />
        </ErrorBoundary>
      </main>

      <CToastStack />

      <!-- Sized to its message up to max-w-xl, where a long one wraps, an address included -->
      <ConfirmDialog
        class="max-w-xl mx-4"
        :pt="{ message: { class: 'min-w-0 [overflow-wrap:anywhere]' } }"
      />
    </div>

    <CAppListSidebar
      :describe="describeApp"
      :labels="{
        title: $t('navigation.appList.title'),
        search: $t('navigation.appList.search'),
        noResults: $t('navigation.appList.noResults'),
        noApps: $t('navigation.appList.noApps'),
        tileMenu: $t('navigation.appList.tileMenu'),
        setHome: $t('navigation.appList.setHome'),
        clearHome: $t('navigation.appList.clearHome'),
        homeSet: $t('navigation.appList.homeSet', { app: '{app}' }),
        homeSetTitle: $t('navigation.appList.homeSetTitle'),
        homeClearedTitle: $t('navigation.appList.homeClearedTitle'),
        homeErrorTitle: $t('navigation.appList.homeErrorTitle'),
        homeCleared: $t('navigation.appList.homeCleared', { app: '{app}' }),
        homeOwn: $t('navigation.appList.homeOwn'),
        homeGlobal: $t('navigation.appList.homeGlobal'),
      }"
    />

    <CPrompts />
    <CNotificationSidebar />
    <ReminderSidebar />
    <ReminderToastHost />
    <CAgentSidebar v-if="assistantOpen" :context-provider="agentContextProvider" />
    <CMessagingSidebar v-if="messagingOpen && !topbarSettings.hideMessagingSidebar" />
    <CPermissionsDialog />
    <CTopbarSearch
      v-if="searchAvailable"
      ref="searchRef"
      :places="searchPlaces"
      :discovery="$Settings.get('discovery.enabled', false)"
      :labels="searchLabels"
    />
  </div>
</template>

<script setup>
import { homeHref } from '@/router'
import { sectionById } from '@/sections'
import { previewsSwitchedOffApp } from '@/sections/app/preview'
import { useAssistantOpen } from '@/sections/assistant/access'
import { forgetOnSignOut, useMessagingOpen } from '@/sections/messaging/access'
import { appDescription } from '@/sections/home/builtinApps'
import ReminderSidebar from '@/reminders/ReminderSidebar.vue'
import ReminderToastHost from '@/reminders/ReminderToastHost.vue'
import { useReminderStore } from '@/reminders/store'
import {
  components,
  openTint,
  providePageHue,
  providePermissions,
  useAgentRouteContextProvider,
  agentScreen,
  useAgentChatStore,
  useApplicationsStore,
  useChatStore,
  forgetDrafts,
  useNotificationsStore,
  usePresenceStore,
  useRBACStore,
  useRightSidebarStore,
  useNotificationToast,
  useSystemNotifications,
  useWorkflowPromptsStore,
  websocket,
} from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, ref, watch, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterView, useRoute, useRouter } from 'vue-router'

import {
  useBrandLogo,
  useModuleStore,
  useNamespaceStore,
  useOsColorScheme,
} from '@planetcrust/human-vue'
import ErrorBoundary from '@/components/ErrorBoundary.vue'
import ImpersonationBanner from '@/components/ImpersonationBanner.vue'
import { appIconMap } from '@/utils/appIcons'
import { useAppReachable } from '@/utils/appReachable'
import { spotlightPlaces } from '@/utils/spotlightPlaces'
import { builtinKey } from '@/sections/home/builtinApps'
import { adminNav, reachableGroups } from '@/sections/admin/sidebar/adminNav'
import { useDocumentTitle } from '@/utils/documentTitle'
import { appIconImage, useFavicon } from '@/utils/favicon'

const {
  CTopbar,
  CLoaderLogo,
  CSidebar,
  CAppListSidebar,
  CPrompts,
  CToastStack,
  CNotificationSidebar,
  CLiveChangeStrip,
  CPresencePill,
  CPermissionsDialog,
  CAgentSidebar,
  CMessagingSidebar,
  CMessagingSidebarButton,
  CTopbarSearch,
  CAppDisabled,
} = components

providePermissions()

const APP_KIND = 'unify'

const { t } = useI18n()

// The line under an application's name in the Menu: its own, or the shipped one of a built-in.
const describeApp = app => appDescription(app, t)

const $Auth = inject('$Auth')
const $Settings = inject('$Settings')
const $eventBus = inject('$eventBus', null)

const applicationsStore = useApplicationsStore()
const notificationsStore = useNotificationsStore()
const reminderStore = useReminderStore()
const presenceStore = usePresenceStore()
const agentChatStore = useAgentChatStore()
// What Home's Ask and the Assistant with its drawer start with, and whether
// people pick another there.
agentChatStore.setPlaces({
  home: $Settings?.get('assistant.home', {}) || {},
  assistant: $Settings?.get('assistant.chat', {}) || {},
})
const chatStore = useChatStore()
// The configured app icon for the OS colour scheme: it is drawn on the
// browser tab and in desktop notifications, not inside the app.
const iconUrl = useBrandLogo('icon', { scheme: useOsColorScheme() })
const systemNotifications = useSystemNotifications({ icon: () => appIconImage(iconUrl.value) })
const notificationToast = useNotificationToast()
const rightSidebarStore = useRightSidebarStore()
const workflowPromptsStore = useWorkflowPromptsStore()
const rbacStore = useRBACStore()

const namespaceStore = useNamespaceStore()
const moduleStore = useModuleStore()
provide('$appIconMap', appIconMap)
// The app menu offers exactly what the router's section gate will admit.
const appReachable = useAppReachable()
provide('$appReachable', appReachable)

// The drawer and its topbar button exist only while the Assistant application
// opens for the person.
const assistantOpen = useAssistantOpen(appReachable)

// Messaging likewise; its conversations are read once it opens, for the
// topbar's unread count.
const messagingOpen = useMessagingOpen(appReachable)
watch(messagingOpen, open => open && chatStore.loadRooms().catch(() => {}), { immediate: true })
const offSignOut = forgetOnSignOut($Auth, chatStore)
// What was typed and not sent stays on this device only while signed in.
const offDrafts = $Auth?.onLogout?.(forgetDrafts) || (() => {})

const route = useRoute()
const router = useRouter()

// --- Section awareness -------------------------------------------------------
const activeSection = computed(() => sectionById(route.meta.section))

// A screen's header tile takes the hue its section's navigation draws it in:
// the route's own, else its section's.
providePageHue(() => route.meta.hue || activeSection.value?.hue || '')

// Usability gate: a section whose registry application is disabled (enabled=
// false) shows the "disabled" screen, like the standalone apps did. Reactive
// to route.path so it re-evaluates on client-side navigation. A switched-off
// custom app stays open, as a preview, to whoever may change its page.
const appEnabled = computed(
  () =>
    applicationsStore.isPathEnabled(route.path) ||
    previewsSwitchedOffApp(applicationsStore.appForPath(route.path)),
)

// Identity used for per-webapp filtering (e.g. workflow prompt `meta.webapps`).
// In the unified app the "current webapp" is the active section, so prompts
// keep the same visibility they had in the standalone apps.
const currentWebapp = computed(() => route.meta.section || APP_KIND)
const sidebarComponent = computed(() => activeSection.value?.sidebar || null)
const hasSidebar = computed(() => !!sidebarComponent.value)

// The home button leads to the home application, like opening `/` does.
const topbarHomeURL = computed(() => homeHref())

// A section may leave a route without the topbar, where its own data says so.
const topbarHidden = computed(() => !!activeSection.value?.topbarHidden?.(route))

const topbarSettings = computed(() => ({
  ...$Settings.get('ui.topbar', {}),
  ...(activeSection.value?.topbar || {}),
  ...(assistantOpen.value ? {} : { hideAgentSidebar: true }),
}))

// Agent context carries the active section so the agent sees where the user is;
// a section may enrich it (e.g. compose resolves namespace/page/record).
const baseAgentContext = useAgentRouteContextProvider()
const agentContextProvider = () => {
  const ctx = { ...baseAgentContext(), section: route.meta.section || '' }
  // What the person is looking at: the screen's title, and whatever the open
  // screens describe of themselves.
  const open = agentScreen()
  ctx.screen = { title: document.title, ...(open.length ? { open } : {}) }
  const enrich = activeSection.value?.agentContext
  return enrich ? enrich(ctx) : ctx
}

// Topbar profile-menu items: Reminders, on every screen, with the count of
// open ones; then whatever the active section contributes. `t` is passed in so
// section modules don't call useI18n() outside setup.
const customProfileItems = computed(() => [
  {
    label: t('navigation.userSettings.reminders'),
    icon: 'pi pi-clock',
    badge: reminderStore.activeCount || undefined,
    command: () => rightSidebarStore.toggle('reminders'),
  },
  ...(activeSection.value?.profileItems?.(t) || []),
])

// --- Sidebar expand/collapse -------------------------------------------------
const expanded = ref(false)
const isMobile = ref(window.innerWidth < 1024)

const sidebarDisabled = computed(() => {
  if (!hasSidebar.value) return true
  // Routes opt out of the sidebar via `meta: { hideSidebar: true }` (refactor-
  // safe — the flag travels with the route, so renames can't silently break it);
  // a section may also hide it where its own data says so.
  return !!route.meta.hideSidebar || !!activeSection.value?.sidebarHidden?.(route)
})

const contentMargin = computed(() =>
  !isMobile.value && expanded.value && !sidebarDisabled.value ? 'var(--sidebar-width)' : '0',
)

const handleResize = () => {
  isMobile.value = window.innerWidth < 1024
}

// Sidebar expand/collapse is remembered per webapp in localStorage. First visit
// to a section falls back to its `sidebarExpandedByDefault` flag; after that the
// user's last manual choice wins.
const SIDEBAR_PREFS_KEY = 'ui.sidebar.expanded'

const loadSidebarPrefs = () => {
  try {
    return JSON.parse(localStorage.getItem(SIDEBAR_PREFS_KEY)) || {}
  } catch {
    return {}
  }
}

const saveSidebarPref = (webapp, value) => {
  const prefs = loadSidebarPrefs()
  prefs[webapp] = value
  localStorage.setItem(SIDEBAR_PREFS_KEY, JSON.stringify(prefs))
}

const resolveExpanded = () => {
  if (sidebarDisabled.value || isMobile.value) return false
  const prefs = loadSidebarPrefs()
  const key = currentWebapp.value
  if (key in prefs) return prefs[key]
  return !!activeSection.value?.sidebarExpandedByDefault
}

// Guards the persistence watcher against programmatic (resolve-driven) writes so
// only genuine user toggles are stored. Relies on flush:'sync' below.
let applyingResolved = false
const applyResolved = () => {
  applyingResolved = true
  expanded.value = resolveExpanded()
  applyingResolved = false
}

watch([sidebarDisabled, currentWebapp, isMobile], applyResolved, { immediate: true })

watch(
  expanded,
  value => {
    if (applyingResolved || sidebarDisabled.value || isMobile.value) return
    saveSidebarPref(currentWebapp.value, value)
  },
  { flush: 'sync' },
)

watch(
  () => route.meta.section,
  (newSection, oldSection) => {
    if (newSection !== oldSection) rightSidebarStore.closeSectionPanels()
  },
)

// Sections may declare a `preload` the shell runs when they become active, so
// section-wide data (e.g. the projects list feeding the sidebar) is loaded on
// app load / section entry rather than lazily when a drawer is first opened.
watch(activeSection, section => section?.preload?.(), { immediate: true })

// --- Shell state -------------------------------------------------------------
const searchRef = ref(null)

// The search, when the instance has it, for any screen to open (Home's box in
// place of Ask).
const searchAvailable = computed(() => $Settings.get('ui.topbar.showSearch', false) === true)

// Screens the section on show adds to the search's places (a project's
// stages), by the name of whoever set them.
const searchContextPlaces = ref({})
const setSearchPlaces = (source, places) => {
  const next = { ...searchContextPlaces.value }
  if (places?.length) next[source] = places
  else delete next[source]
  searchContextPlaces.value = next
}
provide('$search', {
  available: searchAvailable,
  open: () => searchRef.value?.open(),
  setPlaces: setSearchPlaces,
})

const adminReachable = computed(() =>
  applicationsStore.unifyOnly.some(app => builtinKey(app) === 'admin' && appReachable(app)),
)
const searchPlaces = computed(() => {
  if (!searchAvailable.value) return []
  return [
    ...Object.values(searchContextPlaces.value).flat(),
    ...spotlightPlaces({
      apps: applicationsStore.unifyOnly,
      appReachable,
      adminGroups: adminReachable.value
        ? reachableGroups(adminNav, {
            can: (component, operation) => rbacStore.can(component, operation),
            federation: $Settings.get('federation.enabled', false),
          })
        : [],
      t,
      resolve: to => router.resolve(to),
    }),
  ]
})

const SEARCH_GROUPS = [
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
const SEARCH_KINDS = [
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
const SEARCH_HINTS = ['kind', 'move', 'open', 'newTab', 'close']
const SEARCH_KEYS = ['tab', 'ctrl', 'esc']
const searchLabels = computed(() => ({
  label: t('navigation.search.label'),
  filters: t('navigation.search.filters'),
  placeholder: t('navigation.search.placeholder'),
  recentlyOpened: t('navigation.search.recentlyOpened'),
  disabled: t('navigation.search.disabled'),
  clearHistory: t('navigation.search.clearHistory'),
  all: t('navigation.search.all'),
  groups: Object.fromEntries(SEARCH_GROUPS.map(k => [k, t(`navigation.search.groups.${k}`)])),
  kinds: Object.fromEntries(SEARCH_KINDS.map(k => [k, t(`navigation.search.kinds.${k}`)])),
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
  hints: Object.fromEntries(SEARCH_HINTS.map(k => [k, t(`navigation.search.hints.${k}`)])),
  keys: Object.fromEntries(SEARCH_KEYS.map(k => [k, t(`navigation.search.keys.${k}`)])),
  notFoundNamespace: t('navigation.search.notFoundNamespace'),
  notFoundPage: t('navigation.search.notFoundPage'),
  recordRedirectError: t('navigation.search.recordRedirectError'),
}))
const loading = ref(true)
let realtimeClient

const logoUrl = useBrandLogo('main')

// Tab title = the heading the active view teleports into the topbar, with the
// unread count kept in front of it unless notifications are muted.
useDocumentTitle(() => notificationsStore.badgeCount)

// Where this tab is, for presence: the screen (the route path) and the
// namespace or project the section names; screens add the resources they
// edit. Two people on the same path see each other when each may read what
// the other has open there.
watchEffect(() =>
  presenceStore.setPlace({
    screen: route.path,
    container: activeSection.value?.presenceContainer?.(route) || '',
  }),
)
useFavicon(iconUrl, () => notificationsStore.badgeCount > 0)

onMounted(async () => {
  window.addEventListener('resize', handleResize)

  // allSettled, not all: every one of these is an optional cache, and being
  // refused one is an ordinary state now that permissions are deny-by-default —
  // a user with no roles may list neither users nor namespaces. Promise.all
  // rejects on the first refusal and the chain below has no catch, so the shell
  // booted with an uncaught error for exactly the users it is meant to serve.
  const fetchPromise = Promise.allSettled([
    // ready(), not fetchApplications(): the router gate already asked for the
    // list before this mounted, and re-fetching would double the request.
    applicationsStore.ready(),
    notificationsStore.fetchNotifications(),
    reminderStore.fetchReminders(),
    workflowPromptsStore.update(currentWebapp.value),
    rbacStore.load(),
    // The namespace list, for the sections and pickers that resolve namespaces
    // synchronously. Users, records and modules are fetched where they are
    // shown and populate their shared stores as they go.
    namespaceStore.load(),
  ]).then(results => {
    // Refused is expected; failed for any other reason is not, and silence
    // would make a broken preload look like empty data.
    results
      .filter(r => r.status === 'rejected')
      .forEach(r => console.warn('shell preload skipped:', r.reason?.message || r.reason))
  })

  // Brief splash floor so the logo doesn't flash-and-vanish on fast loads,
  // without forcing a long wait when data is ready sooner.
  const delayPromise = new Promise(resolve => setTimeout(resolve, 1000))

  Promise.all([fetchPromise, delayPromise]).finally(() => {
    loading.value = false
  })

  realtimeClient = websocket.createRealtimeClient({
    auth: $Auth,
    // Every (re)connect is a new server session, so what this tab has open
    // is declared again right after the credentials.
    onOpen: () => {
      presenceStore.connect((type, value) => realtimeClient.send(type, value))
      // Runs that started or ended while the socket was down.
      agentChatStore.syncRunning()
      // Messages posted while the socket was down.
      chatStore.resync().catch(() => {})
    },
    onMessage: ({ data }) => {
      const msg = JSON.parse(data)
      // Re-broadcast every realtime message so active sections can react to
      // their own types.
      $eventBus?.emit('realtime', msg)
      // Notification.* types are owned by the notifications store; a new one
      // is also shown as a toast here, or by the OS while no @Human tab has focus.
      if (notificationsStore.handleRealtime(msg)) {
        if (msg['@type'] === 'notification') {
          notificationToast.show(msg['@value'])
          systemNotifications.notify(msg['@value'])
        }
        return
      }
      // Who has what open: the presence store keeps it for the screens.
      if (presenceStore.handleRealtime(msg)) return
      // The person's assistant runs starting and ending, on any screen.
      if (agentChatStore.handleRealtime(msg)) return
      // Messages, rooms and read marks of the person's conversations.
      if (chatStore.handleRealtime(msg)) return
      switch (msg['@type']) {
        case 'reminder':
          reminderStore.handleRealtimeReminder(msg['@value'])
          break
        case 'workflowSessionPrompt':
          workflowPromptsStore.newPrompt(msg['@value'], currentWebapp.value)
          break
        case 'workflowSessionResumed':
          workflowPromptsStore.clear(msg['@value'])
          break
      }
    },
  })

  realtimeClient.connect()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  realtimeClient?.disconnect?.()
  reminderStore.dispose()
  offSignOut()
  offDrafts()
})
</script>
