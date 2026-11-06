<template>
  <div class="h-full overflow-y-auto">
    <div class="mx-auto flex w-full max-w-6xl flex-col gap-5 px-4 py-6 md:px-8">
      <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h1 class="m-0 text-2xl font-semibold text-color" data-test-id="home-greeting">
          {{ greeting }}
        </h1>
        <span class="text-muted-color">{{ today }}</span>
      </div>

      <CNotice v-if="deniedSection" tone="attention">
        {{ $t('home.apps.denied', { app: deniedSection }) }}
      </CNotice>

      <CNotice v-if="homeUnavailable !== undefined" tone="attention">
        {{
          homeUnavailable
            ? $t('home.apps.homeUnavailable', { app: homeUnavailable })
            : $t('home.apps.homeUnavailableUnnamed')
        }}
      </CNotice>

      <SetupChecklist
        v-if="band === 'wizard' || band === 'checklist'"
        :steps="steps"
        :first-time="!onboarding.wizardClosedAt"
        guide
        @go="openGuideAt"
        @hide="hideChecklist"
        @open-guide="guideOpen = true"
      />
      <WelcomeWizard
        v-if="guideOpen"
        visible
        :steps="steps"
        :instance="instance"
        :start-step="guideStep"
        :starters="starters"
        :describe="describe"
        @close="closeGuide"
        @start="startFromGuide"
        @refresh="loadSetup"
      />
      <SetupReminder
        v-else-if="band === 'needsSetup'"
        :steps="steps"
        @continue="continueSetup"
        @not-now="setupNotNow"
      />
      <WelcomeCard
        v-else-if="band === 'welcome' || band === 'welcomeNoAccess'"
        :no-access="band === 'welcomeNoAccess'"
        :starters="starters"
        :describe="describe"
        @start="start"
        @dismiss="dismissWelcome"
      />

      <form
        class="home-panel flex flex-col gap-2 p-3"
        data-test-id="home-ask"
        @submit.prevent="ask()"
      >
        <div class="flex items-center gap-2">
          <i class="pi pi-sparkles px-1 text-primary" aria-hidden="true" />
          <InputText
            id="home-ask-input"
            v-model="question"
            :placeholder="$t('home.ask.placeholder')"
            :aria-label="$t('home.ask.placeholder')"
            class="flex-1 !border-0 !shadow-none !bg-transparent"
            autocomplete="off"
          />
          <Button
            type="submit"
            icon="pi pi-send"
            :label="$t('home.ask.submit')"
            :disabled="!question.trim()"
          />
        </div>
        <div class="flex items-center gap-2">
          <Button
            v-for="preset in suggestions"
            :key="preset.key"
            :label="presetText(preset)"
            severity="secondary"
            variant="outlined"
            size="small"
            rounded
            class="min-w-0 !whitespace-normal !text-left"
            data-test-id="home-ask-suggestion"
            @click="ask(presetText(preset))"
          >
            <i
              :class="[presetIcon(preset), presetHues(preset).text]"
              class="text-xs"
              aria-hidden="true"
            />
            <span>{{ presetText(preset) }}</span>
          </Button>
          <template v-if="presets.length > suggestions.length">
            <Button
              icon="pi pi-ellipsis-h"
              severity="secondary"
              variant="outlined"
              size="small"
              rounded
              :aria-label="$t('home.ask.more')"
              aria-haspopup="true"
              aria-controls="home-ask-more"
              data-test-id="home-ask-more"
              @click="moreMenu.toggle($event)"
            />
            <Menu
              id="home-ask-more"
              ref="moreMenu"
              :model="moreItems"
              popup
              class="w-96 max-w-[90vw]"
            >
              <template #submenulabel="{ item }">
                <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
                  {{ item.label }}
                </span>
              </template>
              <template #item="{ item, props }">
                <a v-bind="props.action" class="flex items-start gap-2.5">
                  <i
                    :class="[item.icon, item.iconColor]"
                    class="mt-1 w-4 shrink-0 text-center text-xs"
                    aria-hidden="true"
                  />
                  <span class="text-body">{{ item.label }}</span>
                </a>
              </template>
            </Menu>
          </template>
        </div>
      </form>

      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <section class="home-panel flex flex-col gap-4 p-4" data-test-id="home-apps">
          <div class="flex flex-wrap items-start gap-3">
            <h2 class="m-0 flex-1 text-base font-semibold text-color">
              {{ $t('home.apps.title') }}
            </h2>
            <CInputSearch v-model="appsQuery" size="small" class="w-64 max-w-full" />
          </div>

          <div
            v-for="group in GROUPS"
            v-show="counts[group]"
            :key="group"
            class="flex flex-col gap-2"
            :data-test-id="`home-apps-${group}`"
          >
            <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-muted-color">
              {{ $t(`home.apps.groups.${group}`) }}
            </h3>
            <CAppList
              variant="tile"
              :group="group"
              :group-of="appGroup"
              :describe="describe"
              :query="appsQuery"
              :labels="appListLabels"
              @visible-count="count => (counts[group] = count)"
            />
          </div>

          <p v-if="noAppsVisible" class="m-0 text-sm text-muted-color">
            {{ appsQuery ? $t('home.apps.noResults') : $t('home.apps.empty') }}
          </p>
        </section>

        <section class="home-panel">
          <CNotificationsDigest
            :notifications="notifications.notifications"
            :title="$t('home.attention.title')"
            :see-all-label="$t('home.attention.seeAll')"
            :empty-text="$t('home.attention.empty')"
            @see-all="rightSidebar.open('notifications')"
            @open="openNotification"
          />
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  CONCERN_HUES,
  components,
  resolveAppUrl,
  hue,
  resourceKind,
  useAgentChatStore,
  useApplicationsStore,
  useNotificationsStore,
  useOpenNotification,
  useRBACStore,
  useRightSidebarStore,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { GROUPS, appDescription, appGroup } from '../builtinApps'
import { ASK_GROUPS, askPresets, pickSuggestions, presetHue } from '../askPresets'
import { homeBand, setupSteps, welcomeStarters } from '../band'
import { useInstanceSetup } from '../composables/useInstanceSetup'
import { useOnboarding } from '../composables/useOnboarding'
import SetupChecklist from '../components/SetupChecklist.vue'
import SetupReminder from '../components/SetupReminder.vue'
import WelcomeCard from '../components/WelcomeCard.vue'
import WelcomeWizard from '../components/wizard/WelcomeWizard.vue'

const { CInputSearch, CAppList, CNotice, CNotificationsDigest } = components

const { t, locale } = useI18n()
const $Auth = inject('$Auth')
const rbac = useRBACStore()
const rightSidebar = useRightSidebarStore()
const agentStore = useAgentChatStore()

// ── Greeting ─────────────────────────────────────────────────
const now = new Date()
const firstName = computed(() => {
  const user = $Auth?.user || {}
  const name = (user.name || user.handle || user.email || '').trim()
  return name.split(/\s+/)[0] || ''
})
const greeting = computed(() => {
  const hour = now.getHours()
  const part = hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening'
  return firstName.value
    ? t(`home.greeting.${part}`, { name: firstName.value })
    : t(`home.greeting.${part}Unnamed`)
})
const today = computed(() =>
  now.toLocaleDateString(locale.value, { weekday: 'long', day: 'numeric', month: 'long' }),
)

// The section the router refused before sending the user here. Without it a
// denied deep link looks like the app simply ignored the address.
const route = useRoute()
const deniedSection = computed(() => String(route.query.denied || '').replace(/^\//, ''))

// The home application the entry redirect could not open, by name ('' when it
// has none the user can see); undefined when there was no such redirect.
const homeUnavailable = computed(() =>
  route.query.homeUnavailable === undefined ? undefined : String(route.query.homeUnavailable),
)

// ── Ask ──────────────────────────────────────────────────────
// A question opens the assistant sidebar, which sends it as a new conversation.
const question = ref('')

// Presets this person can act on (askPresets.js): two on the box, picked in
// an order drawn once per visit, and all of them in the menu beside.
const presets = computed(() =>
  askPresets({
    can: (resource, op) => rbac.can(resource, op),
    openSteps: steps.value.filter(s => !s.done).map(s => s.key),
    canOpenApp: url =>
      applications.unifyOnly.some(
        a =>
          openable(a) &&
          String(a?.unify?.url || '')
            .toLowerCase()
            .replace(/^\/+|\/+$/g, '') === url,
      ),
  }),
)
const ranks = {}
const rank = key => (ranks[key] ??= Math.random())
const suggestions = computed(() => pickSuggestions(presets.value, rank, 2))
const presetText = p => t(`home.ask.suggestions.${p.key}`)
const presetIcon = p => resourceKind(p.kind)?.icon
const presetHues = p => hue(presetHue(p, { concernHues: CONCERN_HUES, kindOf: resourceKind }))

const moreMenu = ref()
// Groups under a heading, a separator between each two.
const moreItems = computed(() =>
  ASK_GROUPS.map(group => ({
    label: t(`home.ask.groups.${group}`),
    items: presets.value
      .filter(p => p.group === group)
      .map(p => ({
        label: presetText(p),
        icon: presetIcon(p),
        iconColor: presetHues(p).text,
        command: () => ask(presetText(p)),
      })),
  }))
    .filter(g => g.items.length)
    .flatMap((g, i) => (i ? [{ separator: true }, g] : [g])),
)

function ask(text = question.value) {
  const prompt = (text || '').trim()
  if (!prompt) return
  agentStore.queuePrompt(prompt)
  rightSidebar.open('agent')
  question.value = ''
}

// ── Apps ─────────────────────────────────────────────────────
const appsQuery = ref('')
const counts = reactive(Object.fromEntries(GROUPS.map(g => [g, 0])))
const noAppsVisible = computed(() => GROUPS.every(g => !counts[g]))
const describe = app => appDescription(app, t)

// ── Needs your attention ─────────────────────────────────────
// The newest unread notifications from the shared store; the sidebar's own
// list loads them again when it opens.
const notifications = useNotificationsStore()
const openInApp = useOpenNotification()

onMounted(async () => {
  if (notifications.notifications.length) return
  try {
    await notifications.fetchNotifications({ unreadOnly: true })
  } catch {
    // the notifications sidebar reports a failed load; here the list stays empty
  }
})

async function openNotification(n) {
  try {
    await notifications.markAsRead(String(n.notificationID))
  } catch {
    // opening still works when marking fails
  }
  if (n.kind === 'record' || n.config?.link) openInApp(n)
}

// ── The band under the greeting ──────────────────────────────
// Chosen from what the person may do, where the instance stands and what they
// have already closed (band.js).
const $SystemAPI = inject('$SystemAPI')
const $appReachable = inject('$appReachable', null)
const $toast = inject('$toast', null)
const router = useRouter()
const applications = useApplicationsStore()
const { onboarding, loaded: onboardingLoaded, load: loadOnboarding, mark } = useOnboarding()
const can = op => rbac.can('system/', op)
const { instance, loaded: setupLoaded, load: loadSetup } = useInstanceSetup({ $SystemAPI, can })

watch(
  () => rbac.loaded,
  ready => ready && (loadSetup(), loadOnboarding()),
  { immediate: true },
)

const openable = app => app.enabled && ($appReachable ? $appReachable(app) : true)
const steps = computed(() => setupSteps({ can, instance, onboarding: onboarding.value }))

const HIDDEN_KEY = 'home.setupNotNow'
const setupHiddenThisSession = ref(sessionStorage.getItem(HIDDEN_KEY) === '1')

const band = computed(() => {
  if (!setupLoaded.value || !onboardingLoaded.value || applications.loading) return 'none'
  return homeBand({
    steps: steps.value,
    onboarding: onboarding.value,
    hasApps: applications.unifyOnly.some(openable),
    setupHiddenThisSession: setupHiddenThisSession.value,
  })
})

const starters = computed(() =>
  welcomeStarters({
    apps: applications.unifyOnly,
    openable,
    unread: notifications.unreadCount,
    canAsk: agentStore.availableAgents.length > 0,
  }),
)

async function save(...fields) {
  try {
    await mark(...fields)
  } catch (error) {
    $toast?.toastErrorHandler?.(t('home.saveError'))(error)
  }
}

// The setup guide opens by itself the first time the band is the wizard, and
// from the checklist after that; it stays open until closed, whatever a step
// does to the band meanwhile.
const guideOpen = ref(false)
const guideStep = ref('')
watch(band, b => b === 'wizard' && (guideOpen.value = true), { immediate: true })

// The guide opened on one step: a checklist action's, or from the setup
// reminder the first step still open.
function openGuideAt(key) {
  guideStep.value = key || ''
  guideOpen.value = true
}
// The reminder's way back: the checklist returns, and the guide opens on
// the first step still open.
function continueSetup() {
  save('checklistShownAt')
  openGuideAt(steps.value.find(s => !s.done)?.key)
}

function closeGuide() {
  guideOpen.value = false
  guideStep.value = ''
  if (!onboarding.value.wizardClosedAt) save('wizardClosedAt', 'welcomeDismissedAt')
}

const hideChecklist = () => save('checklistHiddenAt', 'wizardClosedAt', 'welcomeDismissedAt')
const dismissWelcome = () => save('welcomeDismissedAt')

function setupNotNow() {
  sessionStorage.setItem(HIDDEN_KEY, '1')
  setupHiddenThisSession.value = true
}

function startFromGuide(starter) {
  closeGuide()
  start(starter)
}

function start(starter) {
  if (starter.kind === 'attention') return rightSidebar.open('notifications')
  if (starter.kind === 'ask') return ask(t('home.ask.suggestions.whatCanIDo'))
  const href = resolveAppUrl(starter.app.unify?.url)
  if (href.startsWith('/')) router.push(href)
  else window.location.assign(href)
}

const appListLabels = computed(() => ({
  tileMenu: t('navigation.appList.tileMenu'),
  setHome: t('navigation.appList.setHome'),
  clearHome: t('navigation.appList.clearHome'),
  homeSet: t('navigation.appList.homeSet', { app: '{app}' }),
  homeSetTitle: t('navigation.appList.homeSetTitle'),
  homeClearedTitle: t('navigation.appList.homeClearedTitle'),
  homeErrorTitle: t('navigation.appList.homeErrorTitle'),
  homeCleared: t('navigation.appList.homeCleared', { app: '{app}' }),
  homeOwn: t('navigation.appList.homeOwn'),
  homeGlobal: t('navigation.appList.homeGlobal'),
}))
</script>

<style scoped>
.home-panel {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}

/* The band's cards (setup, welcome) are the page's one tinted panel. */
.home-band {
  background-color: var(--p-content-background);
  border: 1px solid color-mix(in srgb, var(--p-primary-color) 40%, var(--p-content-border-color));
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}
</style>
