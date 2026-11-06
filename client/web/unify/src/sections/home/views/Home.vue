<template>
  <!-- The conversation, once a question is asked or a recent one opened -->
  <div
    v-if="chatting"
    class="home-chat-in flex h-full flex-col px-4 py-4 md:px-8"
    data-test-id="home-chat"
  >
    <!-- The Ask box's width; from 1100 px the conversation list, open from
         the start, sits in the room kept on its left. -->
    <div
      class="mx-auto flex min-h-0 w-full max-w-4xl flex-1 flex-col min-[1100px]:max-w-[calc(56rem+288px)] min-[1100px]:pl-[288px]"
    >
      <div class="home-panel flex min-h-0 w-full flex-1 flex-col overflow-hidden">
        <CAgentChat
          :translations="chatTranslations"
          list-placement="beside"
          :auto-resume="resumeOnOpen"
        >
          <template #actions>
            <Button
              v-tooltip.bottom="{ value: $t('home.chat.close'), showDelay: 500 }"
              icon="pi pi-times"
              severity="secondary"
              variant="text"
              rounded
              size="small"
              :aria-label="$t('home.chat.close')"
              data-test-id="home-chat-close"
              @click="closeChat"
            />
          </template>
        </CAgentChat>
      </div>
    </div>
  </div>

  <div v-else ref="pageEl" class="h-full overflow-y-auto" :class="{ 'home-leaving': leaving }">
    <div
      class="mx-auto flex min-h-full w-full flex-col px-4 py-6 md:px-8"
      :class="setupOnly ? 'max-w-5xl' : 'max-w-4xl'"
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

        <div v-if="showRest" class="flex w-full flex-1 flex-col justify-center gap-4">
          <div class="home-fade flex flex-col items-center gap-1 text-center">
            <img
              v-if="logoUrl"
              :src="logoUrl"
              alt=""
              class="mb-5 h-[52px] w-auto"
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
            <span class="text-muted-color">{{ today }}</span>
          </div>

          <form
            ref="composerEl"
            class="home-panel home-composer flex flex-col gap-2 p-4"
            :style="slide ? { transform: `translateY(${slide}px)` } : undefined"
            data-test-id="home-ask"
            @submit.prevent="ask()"
          >
            <div class="flex items-start gap-2">
              <Textarea
                id="home-ask-input"
                v-model="question"
                auto-resize
                rows="3"
                :placeholder="$t('home.ask.placeholder')"
                :aria-label="$t('home.ask.placeholder')"
                class="min-w-0 flex-1 resize-none !border-0 !bg-transparent !p-0 !shadow-none"
                @keydown.enter.exact.prevent="ask()"
              />
              <Button
                type="submit"
                icon="pi pi-send"
                :label="$t('home.ask.submit')"
                :disabled="!question.trim()"
              />
            </div>
            <div class="flex min-w-0 items-center gap-2" data-test-id="home-ask-suggestions">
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

          <!-- Recent conversations and what needs the person, side by side -->
          <div
            class="home-fade grid items-start gap-5"
            :class="{ 'md:grid-cols-2': recent.length }"
            data-test-id="home-rail"
          >
            <section
              v-if="recent.length"
              class="home-panel flex min-w-0 flex-col"
              data-test-id="home-recent"
            >
              <!-- As tall as the attention header beside it, whose See all is
                   taller than a line of text -->
              <div class="flex min-h-[45.5px] items-center gap-2 border-b border-surface px-4 py-3">
                <CIconTile
                  v-bind="RESOURCE_KINDS['system:ai-conversation']"
                  tile="soft"
                  size="sm"
                />
                <h2 class="m-0 flex-1 text-item-title">{{ $t('home.recent.title') }}</h2>
              </div>
              <div class="flex flex-col gap-0.5 p-2">
                <button
                  v-for="item in recent"
                  :key="item.key"
                  type="button"
                  class="flex cursor-pointer items-center gap-3 rounded-lg border-0 bg-transparent px-2 py-2 text-left hover:bg-emphasis"
                  data-test-id="home-recent-item"
                  @click="openRecent(item)"
                >
                  <i class="pi pi-comment text-sm text-muted-color" aria-hidden="true" />
                  <span class="min-w-0 flex-1 whitespace-normal break-words text-body">
                    {{ item.label }}
                  </span>
                  <span class="shrink-0 text-caption">{{ item.when }}</span>
                </button>
              </div>
            </section>
            <section class="home-panel min-w-0" data-test-id="home-attention">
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
    </div>
  </div>
</template>

<script setup>
import {
  CAgentChat,
  CONCERN_HUES,
  RESOURCE_KINDS,
  components,
  makeAgentChatTranslations,
  sidebarAgents,
  resolveAppUrl,
  hue,
  resourceKind,
  useAgentChatStore,
  useApplicationsStore,
  useBrandLogo,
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
import { ASK_GROUPS, askPresets, pickSuggestions, presetHue } from '../askPresets'
import { homeBand, setupSteps, welcomeStarters } from '../band'
import { useInstanceSetup } from '../composables/useInstanceSetup'
import { useOnboarding } from '../composables/useOnboarding'
import SetupChecklist from '../components/SetupChecklist.vue'
import SetupReminder from '../components/SetupReminder.vue'
import WelcomeCard from '../components/WelcomeCard.vue'
import WelcomeWizard from '../components/wizard/WelcomeWizard.vue'

const { CIconTile, CNotice, CNotificationsDigest } = components

const { t, locale } = useI18n()
const $Auth = inject('$Auth')
const rbac = useRBACStore()
const rightSidebar = useRightSidebarStore()
const agentStore = useAgentChatStore()

// ── Greeting ─────────────────────────────────────────────────
// The instance's own logo over the greeting, in the theme's variant; none when unset.
const logoUrl = useBrandLogo('main')

const now = new Date()
const fullName = computed(() => greetingName($Auth?.user))
const greeting = computed(() => {
  const hour = now.getHours()
  const part = hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening'
  return t(`home.greeting.${part}`)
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
// A question turns the page into the conversation (`?chat=1`), whose chat
// sends it as a new conversation; the drawer shares the same conversations.
const question = ref('')
const router = useRouter()
const chatTranslations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))
const chatting = computed(() => route.query.chat === '1')
// A page loaded on the conversation picks up the latest one; one opened from
// here already holds what it shows.
const resumeOnOpen = ref(chatting.value)

function openChat() {
  resumeOnOpen.value = false
  if (!chatting.value) router.push({ query: { ...route.query, chat: '1' } })
}
function closeChat() {
  const { chat: _chat, ...rest } = route.query
  router.push({ query: rest })
}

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

// Asking slides the box down to where the conversation's own box sits while
// the rest of the page fades, then the conversation takes the page.
const pageEl = ref()
const composerEl = ref()
const leaving = ref(false)
const slide = ref(0)

function slideDown() {
  const page = pageEl.value
  const box = composerEl.value
  if (!page || !box || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
  leaving.value = true
  slide.value = Math.max(
    0,
    page.getBoundingClientRect().bottom - box.getBoundingClientRect().bottom - 16,
  )
  return new Promise(resolve => setTimeout(resolve, 320))
}

async function ask(text = question.value) {
  const prompt = (text || '').trim()
  if (!prompt || leaving.value) return
  agentStore.queuePrompt(prompt)
  await slideDown()
  openChat()
  question.value = ''
  leaving.value = false
  slide.value = 0
}

// ── Recent conversations ─────────────────────────────────────
// The person's newest conversations across the agents the drawer offers.
// With the topbar's assistant button gone from Home, the page reads those
// agents itself.
async function loadAgents() {
  if (agentStore.availableAgents.length) return
  try {
    const res = await $SystemAPI.agentList({ limit: 0 })
    agentStore.setAvailableAgents(sidebarAgents(res?.set || [], $Auth?.user?.roles || []))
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

const firstQuestion = conv =>
  String((conv.messages || []).find(m => m.role === 'user' && m.content)?.content || '')
    .replace(/\s+/g, ' ')
    .trim()

function when(at) {
  const d = new Date(at)
  if (Number.isNaN(d.getTime())) return ''
  return d.toDateString() === now.toDateString()
    ? d.toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' })
    : d.toLocaleDateString(locale.value, { day: 'numeric', month: 'short' })
}

const recent = computed(() =>
  agentIDs.value
    .flatMap(agentID =>
      agentStore.getHistory(agentID).map(conv => ({
        key: String(conv.aiConversationID),
        agentID,
        conv,
        label: conv.title || firstQuestion(conv) || t('home.recent.untitled'),
        at: conv.updatedAt || conv.createdAt,
      })),
    )
    .sort((a, b) => new Date(b.at || 0).getTime() - new Date(a.at || 0).getTime())
    .slice(0, 5)
    .map(item => ({ ...item, when: when(item.at) })),
)

function openRecent(item) {
  agentStore.setActiveAgentID(item.agentID)
  agentStore.openConversationFromHistory(item.agentID, item.conv)
  openChat()
}

const describe = app => appDescription(app, t)

// ── Needs your attention ─────────────────────────────────────
// The newest unread notifications from the shared store; the sidebar's own
// list loads them again when it opens.
const notifications = useNotificationsStore()
const openInApp = useOpenNotification()

onMounted(async () => {
  loadAgents()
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
</script>

<style scoped>
.home-panel {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}

/* The Ask box reads as the page's centre: rounder than the panels around it. */
.home-composer {
  border-radius: 1rem;
  transition: transform 300ms ease-in-out;
}

.home-fade {
  transition: opacity 200ms ease-out;
}
.home-leaving .home-fade {
  opacity: 0;
}

.home-chat-in {
  animation: home-chat-in 220ms ease-out;
}
@keyframes home-chat-in {
  from {
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .home-chat-in {
    animation: none;
  }
}

/* The band's cards (setup, welcome) are the page's one tinted panel. */
.home-band {
  background-color: var(--p-content-background);
  border: 1px solid color-mix(in srgb, var(--p-primary-color) 40%, var(--p-content-border-color));
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
}
</style>
