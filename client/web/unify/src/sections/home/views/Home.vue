<template>
  <div ref="pageEl" class="h-full overflow-y-auto" :class="{ 'home-leaving': leaving }">
    <div
      class="mx-auto flex min-h-full w-full flex-col px-4 py-6 md:px-8"
      :class="setupOnly ? 'max-w-5xl' : 'max-w-6xl'"
    >
      <!-- The setup or welcome card at the top, the rest centred below it -->
      <div class="flex min-w-0 flex-1 flex-col gap-5">
        <!-- Notices and the setup or welcome card, over the Ask box -->
        <div
          v-if="hasTop"
          class="home-fade flex min-w-0 flex-col gap-4"
          :class="{ 'flex-1 justify-center': setupOnly }"
          data-test-id="home-top"
        >
          <!-- While setup is the page, a greeting over it -->
          <div v-if="setupOnly" class="mb-4 flex flex-col items-center gap-3 text-center">
            <img
              v-if="logoUrl"
              :src="logoUrl"
              alt=""
              class="mb-4 h-[52px] w-auto"
              data-test-id="home-logo"
            />
            <h1
              class="m-0 flex flex-col text-3xl font-semibold text-color"
              data-test-id="home-greeting"
            >
              <span>{{ greeting }}</span>
              <span
                v-if="fullName"
                class="whitespace-normal break-words"
                data-test-id="home-greeting-name"
              >
                {{ fullName }}
              </span>
            </h1>
            <p class="m-0 max-w-xl text-description" data-test-id="home-setup-lead">
              {{ $t('home.setup.pageLead') }}
            </p>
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
        </div>

        <!-- Today in the upper third of the height left under the band:
             the spare height splits one part above, two below -->
        <div v-if="showRest && today.loaded.value" class="flex min-w-0 flex-1 flex-col">
          <div class="flex-[1_1_0]" />
          <div class="home-fade flex w-full flex-col gap-6 pt-2" data-test-id="home-today">
            <TodayHeader
              :sentence="daySentence"
              :line="line"
              :done="today.done.value"
              :name="fullName"
              :now="today.now.value"
              @go="go"
            />

            <!-- The question, the width of the page; larger when nothing waits.
               Without the Assistant, the search takes its place. -->
            <AskBox
              v-if="assistantOpen"
              ref="composer"
              v-model="question"
              :hero="idle"
              :suggestions="shownSuggestions"
              v-model:agent="askAgentID"
              :more-items="moreItems"
              :agents="homeAgents"
              :slide="slide"
              @ask="ask"
            />
            <HomeSearchBox v-else-if="search?.available.value" :hero="idle" @open="search.open()" />

            <div
              class="grid items-start gap-5"
              :class="idle ? 'md:grid-cols-2' : 'lg:grid-cols-[minmax(0,1fr)_372px]'"
            >
              <!-- The work, first thing first -->
              <div v-if="!idle" class="flex min-w-0 flex-col gap-4">
                <NowCard
                  :key="today.work.value.items[0].key"
                  :item="today.work.value.items[0]"
                  :names="today.names.value"
                  :now="today.now.value"
                  @go="go"
                  @later="today.putOff"
                  @done="today.load()"
                />
                <ThenList
                  v-if="today.work.value.items.length > 1 || today.work.value.waiting.length"
                  :items="today.work.value.items.slice(1)"
                  :waiting="today.work.value.waiting"
                  :names="today.names.value"
                  @go="go"
                />
              </div>

              <!-- What changed, and the conversations to go on with; side by side
                 when there is no work beside them -->
              <div class="min-w-0 gap-4" :class="idle ? 'contents' : 'flex flex-col'">
                <SinceAway
                  :notifications="notifications.notifications"
                  :places="notifications.places"
                  :now="today.now.value"
                  @open="openNotification"
                  @see-all="rightSidebar.open('notifications')"
                />

                <!-- The newest conversations, one click from going on; each
                   marked while its run goes, when it failed, or when a reply
                   landed that nobody has seen -->
                <section
                  v-if="recent.length"
                  class="home-panel flex flex-col overflow-hidden"
                  data-test-id="home-recent"
                >
                  <div class="flex h-10 items-center gap-2 border-b border-surface px-4">
                    <span class="text-xs font-semibold uppercase tracking-widest text-muted-color">
                      {{ $t('home.today.continue') }}
                    </span>
                    <Button
                      size="small"
                      class="ms-auto !p-0"
                      :label="$t('home.today.open')"
                      variant="link"
                      data-test-id="home-recent-open"
                      @click="router.push('/assistant')"
                    />
                  </div>
                  <button
                    v-for="(item, i) in recent"
                    :key="item.key"
                    type="button"
                    class="flex cursor-pointer items-start gap-2.5 border-0 border-surface bg-transparent px-4 py-2.5 text-start text-color hover:bg-emphasis"
                    :class="{ 'border-t': i > 0 }"
                    data-test-id="home-recent-item"
                    @click="openRecent(item)"
                  >
                    <i class="pi pi-comment mt-1 text-xs text-muted-color" aria-hidden="true" />
                    <span class="min-w-0 flex-1 whitespace-normal break-words text-body">
                      {{ item.label }}
                    </span>
                    <span class="mt-1 grid h-4 w-3 shrink-0 place-items-center">
                      <i
                        v-if="item.running"
                        class="pi pi-spin pi-spinner text-xs text-primary"
                        :aria-label="recentLabels.working"
                        data-test-id="home-recent-running"
                      />
                      <i
                        v-else-if="item.failed"
                        class="pi pi-exclamation-triangle text-xs text-red-600"
                        :aria-label="recentLabels.failed"
                        data-test-id="home-recent-failed"
                      />
                      <span
                        v-else-if="item.unseen"
                        class="h-2 w-2 rounded-full bg-primary"
                        :aria-label="recentLabels.newReply"
                        data-test-id="home-recent-unseen"
                      />
                    </span>
                    <span class="text-caption">{{ item.when }}</span>
                  </button>
                </section>
              </div>
            </div>
          </div>
          <div class="flex-[2_1_0]" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  components,
  loadSidebarAgents,
  resolveAppUrl,
  hue,
  makeAgentChatTranslations,
  resourceKind,
  useAgentChatStore,
  useApplicationsStore,
  useBrandLogo,
  useConversationList,
  useNotificationsStore,
  useOpenNotification,
  useRBACStore,
  useRightSidebarStore,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { appDescription } from '../builtinApps'
import { greetingName } from '../greeting'
import { ASK_GROUPS, askPresets, liveSuggestions, pickSuggestions, presetHue } from '../askPresets'
import { homeBand, setupSteps, welcomeStarters } from '../band'
import { useInstanceSetup } from '../composables/useInstanceSetup'
import { useOnboarding } from '../composables/useOnboarding'
import { useToday } from '../composables/useToday'
import { dayLine, sentence } from '../today'
import { itemRoute } from '../yourWork'
import AskBox from '../components/AskBox.vue'
import HomeSearchBox from '../components/HomeSearchBox.vue'
import { useAssistantOpen } from '../../assistant/access'
import NowCard from '../components/NowCard.vue'
import SetupChecklist from '../components/SetupChecklist.vue'
import SetupReminder from '../components/SetupReminder.vue'
import WelcomeCard from '../components/WelcomeCard.vue'
import SinceAway from '../components/SinceAway.vue'
import ThenList from '../components/ThenList.vue'
import TodayHeader from '../components/TodayHeader.vue'
import WelcomeWizard from '../components/wizard/WelcomeWizard.vue'

const { CNotice } = components

const { t, locale } = useI18n()
const $Auth = inject('$Auth')
const rbac = useRBACStore()
const rightSidebar = useRightSidebarStore()
const agentStore = useAgentChatStore()

// ── Greeting ─────────────────────────────────────────────────
// The instance's own logo over the greeting while setup is the page, in the
// theme's variant; none when unset.
const logoUrl = useBrandLogo('main')

const now = new Date()
const fullName = computed(() => greetingName($Auth?.user))
const greeting = computed(() => {
  const hour = now.getHours()
  const part = hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening'
  return t(`home.greeting.${part}`)
})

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
// A question opens the Assistant's page (/assistant), whose chat sends it as
// a new conversation; the drawer shares the same conversations. The page
// shows what was asked or chosen here rather than the latest conversation.
const question = ref('')
const router = useRouter()

function openChat() {
  return router.push({ path: '/assistant', state: { resume: false } })
}

// Presets this person can act on (askPresets.js): two on the box, picked in
// an order drawn once per visit, and all of them in the menu beside.
const presets = computed(() =>
  !assistantOpen.value
    ? []
    : askPresets({
        can: (resource, op) => rbac.can(resource, op),
        openSteps: steps.value.filter(s => !s.done).map(s => s.key),
        canOpenApp,
      }),
)
const ranks = {}
const rank = key => (ranks[key] ??= Math.random())
// What waits on the person first (askPresets.js), the random presets after.
const live = computed(() =>
  liveSuggestions({
    requests: today.rows.value,
    approvals: today.work.value.items.filter(i => i.kind === 'approval').length,
  }),
)
const presetText = p => t(`home.ask.suggestions.${p.key}`, p.params || {})
const presetIcon = p => resourceKind(p.kind)?.icon
const presetHues = p => hue(presetHue(p, { kindOf: resourceKind }))

const shownSuggestions = computed(() =>
  [...live.value, ...pickSuggestions(presets.value, rank, 2)].slice(0, 2).map(p => ({
    key: p.key,
    text: presetText(p),
    icon: presetIcon(p),
    iconColor: presetHues(p).text,
  })),
)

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

// Asking slides the box down to where the conversation's own box sits while
// the rest of the page fades, then the conversation takes the page.
const pageEl = ref()
const composer = ref()
const leaving = ref(false)
const slide = ref(0)

function slideDown() {
  const page = pageEl.value
  const box = composer.value?.el
  if (!page || !box || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
  leaving.value = true
  slide.value = Math.max(
    0,
    page.getBoundingClientRect().bottom - box.getBoundingClientRect().bottom - 16,
  )
  return new Promise(resolve => setTimeout(resolve, 320))
}

// The agents Home's Ask offers this person, the one it starts with first,
// and the one picked; a pick no longer offered falls back to the first.
const homeAgents = computed(() =>
  agentStore.placeAgents('home').map(a => ({
    id: String(a.agentID),
    label: a.meta?.short || a.handle || String(a.agentID),
  })),
)
const pickedAgentID = ref('')
const askAgentID = computed({
  get: () =>
    homeAgents.value.some(a => a.id === pickedAgentID.value)
      ? pickedAgentID.value
      : homeAgents.value[0]?.id || '',
  set: id => (pickedAgentID.value = id),
})

async function ask(text = question.value) {
  const prompt = (text || '').trim()
  if (!prompt || leaving.value) return
  if (askAgentID.value) agentStore.setActiveAgentID(askAgentID.value)
  agentStore.queuePrompt(prompt)
  await slideDown()
  question.value = ''
  await openChat()
  // Still here when the page was refused: the box comes back.
  leaving.value = false
  slide.value = 0
}

// ── Recent conversations ─────────────────────────────────────
// The person's newest conversations across the agents the drawer offers.
// The page reads those agents itself, as the topbar's assistant button does;
// whichever comes first fills the store.
async function loadAgents() {
  if (agentStore.availableAgents.length) return
  try {
    agentStore.setAvailableAgents(await loadSidebarAgents($SystemAPI, $Auth?.user))
  } catch {
    // no agents: the Ask box still queues, and the chat says none is available
  }
}

const agentIDs = computed(() => agentStore.availableAgents.map(a => String(a.agentID)))
watch(
  () => agentIDs.value.join(),
  () => agentIDs.value.forEach(id => agentStore.loadHistory(id).catch(() => {})),
  { immediate: true },
)

function when(at) {
  const d = new Date(at)
  if (Number.isNaN(d.getTime())) return ''
  return d.toDateString() === now.toDateString()
    ? d.toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' })
    : d.toLocaleDateString(locale.value, { day: 'numeric', month: 'short' })
}

// The Assistant list's own rows (useConversationList), newest first; one
// asked but not stored yet counts as newest.
const conversations = useConversationList({
  agents: () => (assistantOpen.value ? agentStore.availableAgents : []),
  translations: () => makeAgentChatTranslations(t, 'agent.sidebar.'),
})
const recentLabels = conversations.labels

const recent = computed(() =>
  [...conversations.items.value]
    .map(item => ({ ...item, at: item.time ? new Date(item.time).getTime() : Infinity }))
    .sort((a, b) => b.at - a.at)
    .slice(0, 3)
    .map(item => ({ ...item, when: Number.isFinite(item.at) ? when(item.at) : '' })),
)

function openRecent(item) {
  conversations.pick(item)
  openChat()
}

const describe = app => appDescription(app, t)

// ── Updates ──────────────────────────────────────────────────
// The newest unread notifications from the shared store, under Your work's
// Updates tab; the sidebar's own list loads them again when it opens.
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

// Opening a row marks every notification it groups as read.
async function openNotification(n, members = [n]) {
  try {
    await Promise.all(members.map(m => notifications.markAsRead(String(m.notificationID))))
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

// The Assistant's page, the Ask box, its presets and the conversations to go
// on with exist only while the Assistant application opens for the person.
const assistantOpen = useAssistantOpen($appReachable || (() => true))
watch(assistantOpen, open => open && loadAgents(), { immediate: true })
const search = inject('$search', null)
const canOpenApp = url =>
  applications.unifyOnly.some(
    a =>
      openable(a) &&
      String(a?.unify?.url || '')
        .toLowerCase()
        .replace(/^\/+|\/+$/g, '') === url,
  )

// ── Today ────────────────────────────────────────────────────
// Requests and approvals come from the Service Desk, so only someone who can
// open it sees them; reminders are everyone's (useToday.js, today.js).
const canDesk = () => canOpenApp('desk')
const today = useToday({ $SystemAPI, userID: () => $Auth?.user?.userID, canDesk })
watch(
  () => rbac.loaded && !applications.loading,
  ready => ready && today.load(),
  { immediate: true },
)
const daySentence = computed(() =>
  sentence({
    items: today.work.value.items,
    doneCount: today.done.value.length,
    now: today.now.value,
    names: today.names.value,
  }),
)
const line = computed(() =>
  dayLine({ items: today.work.value.items, done: today.done.value, now: today.now.value }),
)
// Nothing waits on the person: the question takes the work's place.
const idle = computed(() => !today.work.value.items.length)

function go(item) {
  const to = itemRoute(item)
  if (to) router.push(to)
}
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

// While the setup checklist is up it is the page: the rest shows once setup is
// finished or the checklist hidden, and not before the band is known, so it
// never shows only to leave.
const bandKnown = computed(
  () => setupLoaded.value && onboardingLoaded.value && !applications.loading,
)
const setupOnly = computed(() => band.value === 'wizard' || band.value === 'checklist')
const showRest = computed(() => bandKnown.value && !setupOnly.value)

// Something heads the page: a notice, or a setup or welcome card.
const hasTop = computed(
  () =>
    !!deniedSection.value ||
    homeUnavailable.value !== undefined ||
    guideOpen.value ||
    band.value !== 'none',
)

const starters = computed(() =>
  welcomeStarters({
    apps: applications.unifyOnly,
    openable,
    unread: notifications.unreadCount,
    canAsk: assistantOpen.value && agentStore.availableAgents.length > 0,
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
</script>

<style scoped>
.home-panel {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}

.home-fade {
  transition: opacity 200ms ease-out;
}
.home-leaving .home-fade {
  opacity: 0;
}

/* The band's cards (setup, welcome) are the page's one tinted panel. */
.home-band {
  background-color: var(--p-content-background);
  border: 1px solid color-mix(in srgb, var(--p-primary-color) 40%, var(--p-content-border-color));
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}
</style>
