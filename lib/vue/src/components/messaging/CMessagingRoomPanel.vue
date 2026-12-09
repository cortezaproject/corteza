<template>
  <section
    class="room-panel flex min-h-0 flex-1 flex-col"
    :aria-label="heading"
    data-testid="messaging-room-panel"
    :data-page="page"
  >
    <!-- Its header, drawn like the topbar's sidebars: the way back, ⓘ on
         the tile the pressed ⓘ button is tinted with, the page shown, and
         the way out -->
    <div class="flex shrink-0 items-center gap-2 border-b border-surface px-3 py-2">
      <Button
        v-if="page !== 'summary' || swap"
        icon="pi pi-arrow-left"
        severity="secondary"
        variant="text"
        size="small"
        class="!h-8 !w-8 shrink-0"
        :aria-label="page === 'summary' ? t('messaging.details.backToConversation') : backLabel"
        v-tooltip.bottom="{
          value: page === 'summary' ? t('messaging.details.backToConversation') : backLabel,
          showDelay: 500,
        }"
        data-testid="messaging-room-back"
        @click="back"
      />
      <CIconTile
        icon="pi pi-info-circle"
        :hue="RESOURCE_KINDS['system:chat-room'].hue"
        tile="soft"
        size="sm"
        data-testid="messaging-room-panel-tile"
      />
      <h2
        class="m-0 min-w-0 flex-1 whitespace-normal break-words text-base font-semibold text-color"
      >
        {{ heading }}
      </h2>
      <Button
        v-if="editable"
        :label="t('general.label.save')"
        size="small"
        class="shrink-0"
        :disabled="!dirty"
        :loading="busy"
        data-testid="messaging-room-save"
        @click="save"
      />
      <Button
        v-if="!swap"
        icon="pi pi-times"
        severity="secondary"
        variant="text"
        size="small"
        class="!h-8 !w-8 shrink-0"
        :aria-label="t('messaging.details.close')"
        v-tooltip.bottom="{ value: t('messaging.details.close'), showDelay: 500 }"
        data-testid="messaging-room-close"
        @click="emit('close')"
      />
    </div>

    <div v-if="room" class="min-h-0 flex-1 overflow-y-auto" data-testid="messaging-room-body">
      <!-- The summary: what the conversation is, and a row for each page -->
      <template v-if="page === 'summary'">
        <div class="flex flex-col items-center gap-2 px-4 pb-4 pt-6 text-center">
          <CMessagingRoomTile :room="room" size="xl" />
          <span class="whitespace-normal break-words text-lg font-semibold text-color">
            {{ title }}
          </span>
        </div>

        <nav class="flex flex-col border-t border-surface py-1">
          <button
            type="button"
            class="panel-row text-color"
            data-testid="messaging-room-row-people"
            @click="page = 'people'"
          >
            <i class="pi pi-users" aria-hidden="true" />
            <span class="flex-1">{{ t('messaging.details.rows.people') }}</span>
            <span class="text-caption">{{ members.length }}</span>
            <i
              class="pi pi-chevron-right text-xs text-muted-color rtl:rotate-180"
              aria-hidden="true"
            />
          </button>
          <button
            type="button"
            class="panel-row text-color"
            data-testid="messaging-room-row-notifications"
            @click="page = 'notifications'"
          >
            <i :class="muted ? 'pi pi-bell-slash' : 'pi pi-bell'" aria-hidden="true" />
            <span class="flex-1">{{ t('messaging.details.rows.notifications') }}</span>
            <span class="text-caption" data-testid="messaging-room-notify-level">
              {{ t(`messaging.details.notifications.${level}`) }}
            </span>
            <i
              class="pi pi-chevron-right text-xs text-muted-color rtl:rotate-180"
              aria-hidden="true"
            />
          </button>
          <button
            v-if="mayAssistant"
            type="button"
            class="panel-row text-color"
            data-testid="messaging-room-row-assistant"
            @click="page = 'assistant'"
          >
            <i class="pi pi-sparkles" aria-hidden="true" />
            <span class="flex-1">{{ t('messaging.details.sections.assistant.title') }}</span>
            <i
              class="pi pi-chevron-right text-xs text-muted-color rtl:rotate-180"
              aria-hidden="true"
            />
          </button>
          <button
            v-if="!direct && room.canUpdate"
            type="button"
            class="panel-row text-color"
            data-testid="messaging-room-row-room"
            @click="page = 'room'"
          >
            <i class="pi pi-cog" aria-hidden="true" />
            <span class="flex-1">{{ t('messaging.details.rows.room') }}</span>
            <i
              class="pi pi-chevron-right text-xs text-muted-color rtl:rotate-180"
              aria-hidden="true"
            />
          </button>
          <!-- The way out; asked first, since only an owner can add the person back -->
          <button
            v-if="room.canLeave"
            type="button"
            class="panel-row text-red-600 dark:text-red-400"
            :disabled="busy"
            data-testid="messaging-leave"
            @click="askLeave"
          >
            <i class="pi pi-sign-out" aria-hidden="true" />
            <span class="flex-1">{{ t('messaging.details.leave') }}</span>
          </button>
        </nav>
      </template>

      <!-- The people in it and their roles: an owner or a moderator adds
           people and removes members, an owner gives roles and removes
           anyone -->
      <div v-else-if="page === 'people'" class="flex flex-col gap-3 p-3">
        <!-- A private conversation keeps its people: Add people starts a new
             one with them and whoever is added -->
        <Button
          v-if="direct && starts.direct.value"
          :label="t('messaging.details.addPeople')"
          icon="pi pi-plus"
          severity="primary"
          variant="outlined"
          size="small"
          class="self-start"
          data-testid="messaging-direct-add"
          @click="startOpen = true"
        />
        <CFormGroup v-if="room.canManageMembers" :label="t('messaging.details.add')">
          <CInputUser
            :model-value="undefined"
            clear-on-select
            :exclude-users="members.map(m => m.userID)"
            :placeholder="t('messaging.new.peoplePlaceholder')"
            :disabled="busy"
            data-testid="messaging-room-add"
            @select="add($event?.userID)"
          />
        </CFormGroup>
        <div class="flex flex-col gap-2">
          <div
            v-for="m in members"
            :key="m.userID"
            class="flex items-center gap-2 text-sm"
            data-testid="messaging-room-member"
          >
            <div class="min-w-0 flex-1 whitespace-normal break-words">
              <CUserAvatar
                :userID="m.userID"
                with-name
                :status="statusOf(String(m.userID))"
                :fallback="m.name || t('messaging.details.unknown')"
              />
            </div>
            <CPill
              v-if="!direct"
              :tone="ROLE_TONES[m.role] || 'neutral'"
              class="shrink-0"
              data-testid="messaging-room-member-role"
            >
              {{ roleLabel(m.role) }}
            </CPill>
            <CPill
              v-if="m.inactive"
              tone="neutral"
              icon="pi pi-ban"
              class="shrink-0"
              data-testid="messaging-room-member-inactive"
            >
              {{ t('messaging.details.deactivated') }}
            </CPill>
            <Button
              v-if="actionsFor(m).length"
              icon="pi pi-ellipsis-h"
              severity="secondary"
              variant="text"
              size="small"
              class="!w-8 !h-8 shrink-0"
              :aria-label="t('messaging.details.memberActions')"
              aria-haspopup="true"
              :disabled="busy"
              data-testid="messaging-room-member-menu"
              @click="openMemberMenu($event, m)"
            />
          </div>
        </div>
        <Menu
          ref="memberMenu"
          :model="memberMenuItems"
          :popup="true"
          data-testid="messaging-room-member-actions"
        />
      </div>

      <!-- How loudly the conversation reaches the reader, theirs alone; each
           choice saves as it is made -->
      <div
        v-else-if="page === 'notifications'"
        class="flex flex-col gap-4 p-3"
        data-testid="messaging-room-notifications"
      >
        <p class="m-0 text-caption whitespace-normal break-words">
          {{ t('messaging.details.notifications.onlyYou') }}
        </p>
        <CInputChoices
          :model-value="level"
          :options="levelOptions"
          cards
          :disabled="busy"
          input-id="messaging-room-notify"
          @update:model-value="setLevel"
        />
        <CInputToggleCard
          :model-value="emailed"
          :label="t('messaging.details.notifications.email')"
          :description="
            t(
              room.emailsOn
                ? 'messaging.details.notifications.emailHelp'
                : 'messaging.details.notifications.emailOff',
            )
          "
          :disabled="busy || !room.emailsOn || muted"
          data-testid="messaging-room-notify-email"
          @update:model-value="setEmail"
        />
      </div>

      <!-- The room's own answer to @Human, for an owner who may choose it -->
      <div
        v-else-if="page === 'assistant'"
        class="flex flex-col gap-4 p-3"
        data-testid="messaging-room-assistant"
      >
        <CFormGroup
          :label="t('messaging.details.assistant.agent')"
          :description="t('messaging.details.assistant.agentHelp')"
          input-id="messaging-room-agent"
        >
          <CInputSelect
            v-model="agentID"
            input-id="messaging-room-agent"
            :options="agentOptions"
            option-label="label"
            option-value="value"
            hide-search
            :loading="agentsLoading"
            data-testid="messaging-room-agent"
          />
        </CFormGroup>
        <CInputToggleCard
          v-model="ownContext"
          :label="t('messaging.details.assistant.ownContext')"
          :description="t('messaging.details.assistant.ownContextHelp')"
          data-testid="messaging-room-own-context"
        />
        <CFormGroup
          v-if="ownContext"
          :label="t('messaging.details.assistant.context')"
          :description="t('messaging.details.assistant.contextHelp')"
          input-id="messaging-room-context"
        >
          <InputNumber
            v-model="contextMessages"
            input-id="messaging-room-context"
            :min="0"
            :max="100"
            show-buttons
            data-testid="messaging-room-context"
          />
        </CFormGroup>
      </div>

      <!-- A room's name and the tile that stands for it -->
      <div
        v-else-if="page === 'room'"
        class="flex flex-col gap-4 p-3"
        data-testid="messaging-room-details"
      >
        <CFormGroup :label="t('messaging.details.name')" input-id="messaging-room-name">
          <InputText
            id="messaging-room-name"
            v-model="name"
            class="w-full"
            maxlength="200"
            data-testid="messaging-room-name"
          />
        </CFormGroup>
        <CItemTileInput
          :icon="tileIcon"
          :color="tileColor"
          :none-icon-label="t('messaging.tile.noIcon')"
          :none-color-label="t('messaging.tile.noColor')"
          test-id="messaging-room-tile"
          @update:icon="draftIcon = $event || ''"
          @update:color="draftColor = $event || ''"
        />
      </div>

      <p
        v-if="error"
        class="mx-3 mb-3 text-sm text-red-600 whitespace-normal break-words"
        role="alert"
      >
        {{ error }}
      </p>
    </div>

    <CDialog
      v-model:visible="leaving"
      :title="t('messaging.details.leaveTitle')"
      size="sm"
      data-testid="messaging-leave-confirm"
    >
      <p class="m-0 text-sm whitespace-normal break-words">
        {{ t('messaging.details.leaveAsk') }}
      </p>
      <p
        v-if="leaveError"
        class="m-0 mt-2 text-sm text-red-600 whitespace-normal break-words"
        role="alert"
      >
        {{ leaveError }}
      </p>
      <template #footer>
        <Button
          :label="t('general.label.cancel')"
          severity="secondary"
          variant="text"
          size="small"
          :disabled="busy"
          @click="leaving = false"
        />
        <Button
          :label="t('messaging.details.leaveAction')"
          severity="danger"
          size="small"
          :loading="busy"
          data-testid="messaging-leave-confirm-button"
          @click="confirmLeave"
        />
      </template>
    </CDialog>

    <CMessagingNewDialog
      v-if="startOpen && room"
      v-model:visible="startOpen"
      :from="{ roomID: String(room.roomID), title }"
      :people="startPeople"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useStatus } from '../../composables/useStatus'
import { useChatStore } from '../../stores/useChatStore'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CDialog from '../dialog/CDialog.vue'
import CIconTile from '../card/CIconTile.vue'
import CInputChoices from '../input/CInputChoices.vue'
import CInputSelect from '../input/CInputSelect.vue'
import CInputToggleCard from '../input/CInputToggleCard.vue'
import CPill from '../chip/CPill.vue'
import CInputUser from '../input/CInputUser.vue'
import CItemTileInput from '../input/CItemTileInput.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import CMessagingRoomTile from './CMessagingRoomTile.vue'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import { isDirect, otherMemberIDs } from './rooms'
import { useMessagingStarts } from './starts'

// A conversation's details as a panel: what it is and a row for each of its
// pages — the people in it, the assistant that answers @Human in it, a room's
// name and tile — and the way out. Each page opens in the panel with a way
// back; the assistant and the name save from the header. What the reader may
// change follows their role and what the instance fixes for every room, as
// the server reports it; leaving is asked first. `swap` is the drawer's:
// the panel stands in for the conversation, so its summary leads back to it
// rather than closing.
defineOptions({ name: 'CMessagingRoomPanel' })

const props = defineProps({
  roomID: {
    type: String,
    default: '',
  },
  // The conversation's name as its header shows it.
  title: {
    type: String,
    default: '',
  },
  swap: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits<{ (_e: 'close'): void }>()

const { t } = useI18n()
const chat = useChatStore()
const $Auth = inject<any>('$Auth', null)
const $Settings = inject<any>('$Settings', null)
const $SystemAPI = inject<any>('$SystemAPI', null)
const me = computed(() => String($Auth?.user?.userID || ''))

const room = computed(() => (props.roomID ? chat.findRoom(props.roomID) : undefined))
const direct = computed(() => isDirect(room.value))

// Starting a new private conversation from this one, with its other people
// who can still be reached.
const starts = useMessagingStarts()
const startOpen = ref(false)
const startPeople = computed(() => {
  const gone = new Set(
    (room.value?.members || []).filter((m: any) => m.inactive).map((m: any) => String(m.userID)),
  )
  return otherMemberIDs(room.value, me.value).filter(id => !gone.has(id))
})

// A role's pill: an owner in the primary hue, a moderator in violet.
const ROLE_TONES: Record<string, string> = { owner: 'info', moderator: 'violet' }
const ROLES = ['owner', 'moderator', 'member']
// Owners first, then moderators, then members.
const rank = (role: string) => (ROLES.includes(role) ? ROLES.indexOf(role) : ROLES.length)
const roleLabel = (role: string) =>
  t(`messaging.details.roles.${ROLES.includes(role) ? role : 'member'}`)

const myRole = computed(
  () => room.value?.members?.find((m: any) => String(m.userID) === me.value)?.role || 'member',
)
const owners = computed(
  () => (room.value?.members || []).filter((m: any) => m.role === 'owner').length,
)

// What the reader may do to one person: give them another role, as an owner
// (stepping down only while another owner stays), and take them out, an
// owner anyone, a moderator members only.
function actionsFor(m: any) {
  const r = room.value
  if (!r || direct.value) return []
  const self = String(m.userID) === me.value
  const out: any[] = []
  if (r.canSetRoles && (!self || owners.value > 1)) {
    for (const role of ROLES) {
      if (role === m.role) continue
      out.push({
        key: role,
        label: t(`messaging.details.make.${role}`),
        command: () => run(() => chat.setMemberRole(props.roomID, String(m.userID), role)),
      })
    }
  }
  if (!self && r.canManageMembers && (myRole.value === 'owner' || m.role === 'member')) {
    if (out.length) out.push({ separator: true })
    out.push({
      key: 'remove',
      label: t('messaging.details.remove'),
      command: () => remove(String(m.userID)),
    })
  }
  return out
}

const memberMenu = ref<any>(null)
const memberMenuItems = ref<any[]>([])
function openMemberMenu(event: Event, m: any) {
  memberMenuItems.value = actionsFor(m)
  memberMenu.value?.toggle(event)
}

type Page = 'summary' | 'people' | 'notifications' | 'assistant' | 'room'
const page = ref<Page>('summary')

const heading = computed(() => {
  if (page.value === 'people') return t('messaging.details.rows.people')
  if (page.value === 'notifications') return t('messaging.details.rows.notifications')
  if (page.value === 'assistant') return t('messaging.details.sections.assistant.title')
  if (page.value === 'room') return t('messaging.details.rows.room')
  return direct.value ? t('messaging.details.directTitle') : t('messaging.details.roomTitle')
})
const backLabel = computed(() =>
  direct.value ? t('messaging.details.backToDirect') : t('messaging.details.backToRoom'),
)

function back() {
  if (page.value === 'summary') emit('close')
  else page.value = 'summary'
}

// Opens one of the panel's pages from outside, or asks about leaving.
function show(target: string) {
  if (target === 'leave') {
    page.value = 'summary'
    if (room.value?.canLeave) askLeave()
  } else if (target === 'people' || target === 'notifications') {
    page.value = target
  }
}
defineExpose({ show })

// --- How loudly it reaches the reader ---

const LEVELS = ['all', 'mentions', 'muted']
const level = computed(() =>
  LEVELS.includes(room.value?.notify) ? String(room.value?.notify) : 'mentions',
)
const muted = computed(() => level.value === 'muted')
// The instance's switch wins: with emails off for everyone, none is on here.
const emailed = computed(() => !!room.value?.emailsOn && room.value?.email !== false)
const levelOptions = computed(() =>
  LEVELS.map(value => ({
    value,
    label: t(`messaging.details.notifications.${value}`),
    hint: t(
      value === 'all' && room.value?.bellsOn === false
        ? 'messaging.details.notifications.bellsOff'
        : `messaging.details.notifications.${value}Help`,
    ),
    disabled: value === 'all' && room.value?.bellsOn === false,
    testId: `messaging-room-notify-${value}`,
  })),
)
const setLevel = (value: unknown) =>
  run(() =>
    chat.setNotifications(props.roomID, String(value || 'mentions'), room.value?.email !== false),
  )
const setEmail = (on: unknown) => run(() => chat.setNotifications(props.roomID, level.value, !!on))

// Owners first, then in the order people joined.
const members = computed(() =>
  [...(room.value?.members || [])]
    .map((m: any) => ({
      userID: String(m.userID),
      role: m.role,
      inactive: !!m.inactive,
      name: m.name,
    }))
    .sort((a, b) => rank(a.role) - rank(b.role)),
)

// Each active person's online or away dot, while the people are shown.
const statusOf = useStatus(() =>
  page.value === 'people' ? members.value.filter(m => !m.inactive).map(m => m.userID) : [],
)

// The name as typed; the room's own until somebody types.
const draft = ref<string | null>(null)
const name = computed({
  get: () => draft.value ?? room.value?.name ?? '',
  set: v => (draft.value = v),
})
// The tile as picked; the room's own until somebody picks.
const draftIcon = ref<string | null>(null)
const draftColor = ref<string | null>(null)
const tileIcon = computed(() => draftIcon.value ?? room.value?.meta?.icon ?? '')
const tileColor = computed(() => draftColor.value ?? room.value?.meta?.color ?? '')

// --- @Human in this room ---

const assistantOn = computed(() => !$Settings?.get?.('messaging.assistant.disabled', false))
const mayAssistant = computed(
  () => !direct.value && !!room.value?.canSetAssistant && assistantOn.value,
)
// The room's own, as the server holds it: no agent and no count of its own
// follow the instance.
const held = computed(() => ({
  agentID: String(room.value?.meta?.assistant?.agentID || ''),
  ownContext: !!room.value?.meta?.assistant?.ownContext,
  contextMessages: Number(room.value?.meta?.assistant?.contextMessages || 0),
}))
const draftAgent = ref<string | null>(null)
const draftOwn = ref<boolean | null>(null)
const draftContext = ref<number | null>(null)
// The select holds DEFAULT for the instance's assistant: an empty value
// shows as nothing picked.
const DEFAULT = 'default'
const agentID = computed({
  get: () => (draftAgent.value ?? held.value.agentID) || DEFAULT,
  set: v => (draftAgent.value = !v || v === DEFAULT ? '' : String(v)),
})
const pickedAgent = computed(() => (agentID.value === DEFAULT ? '' : agentID.value))
const ownContext = computed({
  get: () => draftOwn.value ?? held.value.ownContext,
  set: v => (draftOwn.value = !!v),
})
const contextMessages = computed({
  get: () =>
    draftContext.value ??
    (held.value.ownContext
      ? held.value.contextMessages
      : Number($Settings?.get?.('messaging.assistant.contextMessages', 20) ?? 20)),
  set: v => (draftContext.value = Math.min(Math.max(Number(v) || 0, 0), 100)),
})
const assistantDirty = computed(
  () =>
    pickedAgent.value !== held.value.agentID ||
    ownContext.value !== held.value.ownContext ||
    (ownContext.value && contextMessages.value !== held.value.contextMessages),
)

// The assistants the person may run, for the whole instance; the room's own
// stays listed when it is not among them.
const agents = ref<any[]>([])
const agentsLoading = ref(false)
const agentsLoaded = ref(false)
const agentName = (a: any) => a.meta?.short || a.handle || String(a.agentID)
// The instance's assistant: the one Admin › Messaging names, else the shipped
// one. The default choice carries its name, and it is not listed again.
const instanceAgentID = computed(() =>
  String($Settings?.get?.('messaging.assistant.agentID', '') || ''),
)
const instanceAgent = computed(() =>
  agents.value.find(a =>
    instanceAgentID.value
      ? String(a.agentID) === instanceAgentID.value
      : a.meta?.system === 'human_assistant' || a.handle === 'human_assistant',
  ),
)
const agentOptions = computed(() => {
  const out = [
    {
      value: DEFAULT,
      label: instanceAgent.value
        ? agentName(instanceAgent.value)
        : t('messaging.details.assistant.default'),
    },
    ...agents.value
      .filter(a => a !== instanceAgent.value)
      .map(a => ({ value: String(a.agentID), label: agentName(a) })),
  ]
  if (held.value.agentID && !out.some(o => o.value === held.value.agentID)) {
    out.push({ value: held.value.agentID, label: t('messaging.details.assistant.other') })
  }
  return out
})
async function loadAgents() {
  if (!$SystemAPI?.agentList || agentsLoading.value || agentsLoaded.value) return
  agentsLoading.value = true
  try {
    const { set = [] } = (await $SystemAPI.agentList({ limit: 200 })) || {}
    agents.value = set
      .filter(
        (a: any) =>
          a.status === 'active' &&
          a.canRunAgent !== false &&
          !a.deletedAt &&
          !Number(a.projectID || 0),
      )
      .sort((a: any, b: any) =>
        String(a.meta?.short || a.handle).localeCompare(String(b.meta?.short || b.handle)),
      )
    agentsLoaded.value = true
  } catch {
    agents.value = []
  } finally {
    agentsLoading.value = false
  }
}

const detailsDirty = computed(
  () =>
    (draft.value ?? room.value?.name ?? '').trim() !== room.value?.name ||
    tileIcon.value !== (room.value?.meta?.icon || '') ||
    tileColor.value !== (room.value?.meta?.color || ''),
)

// The page shown saves what it holds, from the header.
const editable = computed(
  () =>
    (page.value === 'room' && !!room.value?.canUpdate) ||
    (page.value === 'assistant' && mayAssistant.value),
)
const dirty = computed(() => {
  if (page.value === 'room') return !!name.value.trim() && detailsDirty.value
  if (page.value === 'assistant') return assistantDirty.value
  return false
})

const busy = ref(false)
const error = ref('')

function reset() {
  draft.value = null
  draftIcon.value = null
  draftColor.value = null
  draftAgent.value = null
  draftOwn.value = null
  draftContext.value = null
  error.value = ''
}

// Each page opens on what the room holds; leaving one drops what was typed.
watch(page, p => {
  reset()
  if (p === 'assistant') loadAgents()
})

// Another conversation in the same panel starts on its summary.
watch(
  () => props.roomID,
  () => {
    page.value = 'summary'
    agentsLoaded.value = false
    reset()
  },
)

// The room went away while its details were open: the person left, or was
// taken out.
watch(room, r => {
  if (!r) emit('close')
})

async function run(work: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await work()
  } catch (e: any) {
    error.value = e?.message || t('messaging.details.failed')
  } finally {
    busy.value = false
  }
}

const save = () =>
  run(async () => {
    if (page.value === 'room' && detailsDirty.value) {
      await chat.updateRoom(
        props.roomID,
        (draft.value ?? room.value?.name ?? '').trim(),
        tileIcon.value,
        tileColor.value,
      )
      draft.value = null
      draftIcon.value = null
      draftColor.value = null
    }
    if (page.value === 'assistant' && assistantDirty.value) {
      await chat.setRoomAssistant(
        props.roomID,
        pickedAgent.value,
        ownContext.value ? contextMessages.value : null,
      )
      draftAgent.value = null
      draftOwn.value = null
      draftContext.value = null
    }
  })

const add = (userID: unknown) => {
  if (userID) run(() => chat.addMember(props.roomID, String(userID)))
}

const remove = (userID: string) => run(() => chat.removeMember(props.roomID, userID))

// Leaving is asked in a dialog; a refusal stays in it.
const leaving = ref(false)
const leaveError = ref('')

function askLeave() {
  leaveError.value = ''
  leaving.value = true
}

async function confirmLeave() {
  if (busy.value) return
  busy.value = true
  leaveError.value = ''
  try {
    await chat.removeMember(props.roomID, me.value)
    leaving.value = false
  } catch (e: any) {
    leaveError.value = e?.message || t('messaging.details.failed')
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.room-panel {
  background: var(--p-content-background);
}
.panel-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  width: 100%;
  padding: 0.625rem 1rem;
  font: inherit;
  font-size: 0.875rem;
  text-align: start;
  background: transparent;
  border: 0;
  cursor: pointer;
}
.panel-row {
  transition: background-color 180ms cubic-bezier(0.2, 0, 0, 1);
}
@media (prefers-reduced-motion: reduce) {
  .panel-row {
    transition: none;
  }
}
.panel-row:hover {
  background: color-mix(in srgb, var(--p-text-color) 6%, transparent);
}
.panel-row:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: -2px;
}
.panel-row:disabled {
  opacity: 0.6;
  cursor: default;
}
</style>
