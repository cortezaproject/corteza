<template>
  <CDialog
    visible
    size="lg"
    :pt="{
      header: { class: 'border-b border-surface' },
      content: { 'data-testid': 'admin-messaging-room-dialog' },
    }"
    @update:visible="v => (v ? null : $emit('close'))"
  >
    <template #header>
      <div v-if="room" class="flex items-center gap-3 min-w-0 flex-1">
        <CMessagingRoomTile :room="room" size="lg" />
        <div class="flex flex-col min-w-0">
          <span
            class="text-base font-semibold whitespace-normal break-words"
            data-testid="admin-messaging-pane-title"
          >
            {{ title }}
          </span>
          <span class="text-caption">{{ subtitle }}</span>
        </div>
      </div>
    </template>

    <CLoadingState v-if="!room && !failed" />
    <CErrorState
      v-else-if="failed"
      :message="$t('system.messaging.pane.loadFailed')"
      :detail="failed"
    />

    <div
      v-else
      class="flex flex-col gap-6 min-w-0 pt-5 [&>section+section]:border-t [&>section+section]:border-surface [&>section+section]:pt-6"
      data-testid="admin-messaging-room-pane"
    >
      <CNotice v-if="room.deletedAt" tone="negative" data-testid="admin-messaging-pane-deleted">
        {{ $t('system.messaging.pane.deleted', { when: formatDate(room.deletedAt, locale) }) }}
      </CNotice>

      <!-- People: roles and removal in a room; a private conversation's are fixed -->
      <section class="flex flex-col" data-testid="admin-messaging-pane-people">
        <h3 class="text-base font-semibold mb-2">
          {{ $t('system.messaging.pane.sections.people') }}
        </h3>
        <CNotice
          v-if="!room.owned && !room.deletedAt"
          tone="attention"
          icon="pi pi-lock"
          class="mb-2"
          data-testid="admin-messaging-pane-no-owner"
        >
          {{ $t('system.messaging.pane.noOwner') }}
        </CNotice>
        <p
          v-if="private_"
          class="mb-2 text-description whitespace-normal break-words"
          data-testid="admin-messaging-pane-fixed"
        >
          {{ $t('system.messaging.pane.privateFixed') }}
        </p>
        <ul class="flex flex-col">
          <li
            v-for="m in people"
            :key="m.userID"
            class="flex items-center gap-2 py-2 border-t border-surface first:border-t-0"
            :data-testid="`admin-messaging-member-${m.userID}`"
          >
            <div class="flex-1 min-w-0 flex flex-col">
              <CUserAvatar :user-i-d="String(m.userID)" :name="m.name" with-name size="sm" />
              <span class="text-caption ms-9 whitespace-normal break-words">
                <template v-if="m.inactive">{{ $t('system.messaging.pane.inactive') }}</template>
                <template v-else-if="m.lastReadAt">
                  {{
                    $t('system.messaging.pane.lastRead', {
                      when: relativeTime(m.lastReadAt, locale),
                    })
                  }}
                </template>
              </span>
            </div>
            <template v-if="editable">
              <CInputSelect
                :model-value="m.role"
                :options="roleOptions"
                option-label="label"
                option-value="value"
                class="w-36 shrink-0"
                :input-id="`admin-messaging-role-${m.userID}`"
                :data-testid="`admin-messaging-role-${m.userID}`"
                @update:model-value="setRole(m, $event)"
              />
              <Button
                v-tooltip.bottom="$t('system.messaging.pane.remove')"
                :aria-label="$t('system.messaging.pane.remove')"
                icon="pi pi-user-minus"
                severity="secondary"
                variant="text"
                rounded
                size="small"
                :data-testid="`admin-messaging-remove-${m.userID}`"
                @click="remove(m)"
              />
            </template>
          </li>
        </ul>
        <div v-if="editable" class="flex items-center gap-2 border-t border-surface pt-3">
          <CInputUser
            v-model="adding"
            class="flex-1 min-w-0"
            :placeholder="$t('system.messaging.pane.addPlaceholder')"
            data-testid="admin-messaging-add-person"
          />
          <Button
            :label="$t('system.messaging.pane.add')"
            icon="pi pi-user-plus"
            size="small"
            :disabled="!adding"
            data-testid="admin-messaging-add"
            @click="add"
          />
        </div>
      </section>

      <!-- Details: a room's name, topic and tile -->
      <section v-if="editable" data-testid="admin-messaging-pane-details">
        <h3 class="text-base font-semibold mb-3">
          {{ $t('system.messaging.pane.sections.details') }}
        </h3>
        <div class="flex flex-col gap-4">
          <CFormGroup
            :label="$t('system.messaging.pane.name')"
            input-id="admin-messaging-room-name"
          >
            <InputText
              id="admin-messaging-room-name"
              v-model="draft.name"
              class="w-full"
              maxlength="200"
              data-testid="admin-messaging-room-name-input"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('system.messaging.pane.topic')"
            input-id="admin-messaging-room-topic"
          >
            <Textarea
              id="admin-messaging-room-topic"
              v-model="draft.topic"
              class="w-full"
              rows="3"
              maxlength="500"
              auto-resize
            />
          </CFormGroup>
          <CItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :none-icon-label="$t('messaging.tile.noIcon')"
            :none-color-label="$t('messaging.tile.noColor')"
            test-id="admin-messaging-room-tile"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />
        </div>
      </section>

      <!-- Assistant: who answers @Human here, where rooms may choose -->
      <section v-if="editable && room.assistantChoice" data-testid="admin-messaging-pane-assistant">
        <h3 class="text-base font-semibold mb-3">
          {{ $t('system.messaging.pane.sections.assistant') }}
        </h3>
        <div class="flex flex-col gap-4">
          <CFormGroup
            :label="$t('system.messaging.pane.assistant.agent')"
            input-id="admin-messaging-room-agent"
          >
            <CInputSelect
              v-model="draft.agentID"
              input-id="admin-messaging-room-agent"
              :options="agentOptions"
              option-label="label"
              option-value="value"
            />
          </CFormGroup>
          <CInputToggleCard
            v-model="draft.ownContext"
            :label="$t('system.messaging.pane.assistant.own.label')"
            :description="$t('system.messaging.pane.assistant.own.description')"
          />
          <CFormGroup
            v-if="draft.ownContext"
            :label="$t('system.messaging.pane.assistant.count')"
            input-id="admin-messaging-room-context"
          >
            <InputNumber
              v-model="draft.contextMessages"
              input-id="admin-messaging-room-context"
              :min="0"
              :max="100"
              show-buttons
            />
          </CFormGroup>
        </div>
      </section>

      <!-- History: what was done to the conversation, as the event log keeps it -->
      <section class="flex flex-col" data-testid="admin-messaging-pane-history">
        <div class="flex items-center justify-between gap-2 mb-2">
          <h3 class="text-base font-semibold">
            {{ $t('system.messaging.pane.sections.history') }}
          </h3>
          <Button
            :label="$t('system.messaging.pane.history.open')"
            icon="pi pi-external-link"
            icon-pos="right"
            severity="secondary"
            variant="text"
            size="small"
            data-testid="admin-messaging-pane-history-open"
            @click="$emit('history', room)"
          />
        </div>
        <CLoadingState v-if="history === null" />
        <p v-else-if="!history.length" class="text-description">
          {{ $t('system.messaging.pane.history.none') }}
        </p>
        <ul v-else class="flex flex-col">
          <li
            v-for="e in history"
            :key="e.actionID"
            class="py-2 border-t border-surface first:border-t-0 flex flex-col"
            :data-testid="`admin-messaging-history-${e.action}`"
          >
            <span class="whitespace-normal break-words">{{ sentenceOf(e) }}</span>
            <span class="text-caption">{{ formatStamp(e.timestamp, locale) }}</span>
          </li>
        </ul>
      </section>

      <p v-if="error" class="text-sm text-red-600 whitespace-normal break-words" role="alert">
        {{ error }}
      </p>
    </div>

    <template v-if="room && savable" #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.close')"
          severity="secondary"
          text
          size="small"
          data-testid="admin-messaging-pane-close"
          @click="$emit('close')"
        />
        <Button
          :label="$t('general.label.save')"
          icon="pi pi-check"
          size="small"
          :disabled="!dirty"
          :loading="saving"
          data-testid="admin-messaging-pane-save"
          @click="save"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useUserStore } from '@planetcrust/human-vue'
import { formatDate, formatStamp, relativeTime } from '../../../../project/utils/time'
import { conversationTitle, isPrivate } from './rooms'

// One room or private conversation as whoever manages every room sees it,
// in a dialog over the list: its people with their roles, a room's name, topic, tile
// and assistant, and what was done to it. Changes to people apply at once;
// the details and the assistant wait for Save. Never what anyone wrote.
const {
  CDialog,
  CErrorState,
  CInputSelect,
  CInputToggleCard,
  CInputUser,
  CItemTileInput,
  CLoadingState,
  CMessagingRoomTile,
  CNotice,
  CUserAvatar,
} = components

const props = defineProps({ id: { type: String, required: true } })
const emit = defineEmits(['close', 'changed', 'history'])

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const users = useUserStore()

const room = ref(null)
const failed = ref('')
const error = ref('')
const adding = ref(null)
const saving = ref(false)
const history = ref(null)
const agents = ref([])

const draft = reactive({
  name: '',
  topic: '',
  icon: '',
  color: '',
  agentID: '',
  ownContext: false,
  contextMessages: 20,
})

const private_ = computed(() => isPrivate(room.value))
// Owners, then moderators, then members, each by name.
const RANK = { owner: 0, moderator: 1, member: 2 }
const people = computed(() =>
  [...(room.value?.members || [])].sort(
    (a, b) =>
      (RANK[a.role] ?? 3) - (RANK[b.role] ?? 3) ||
      nameOf(a.userID).localeCompare(nameOf(b.userID), locale.value),
  ),
)
const editable = computed(() => !!room.value && !private_.value && !room.value.deletedAt)
const title = computed(() =>
  conversationTitle(
    room.value,
    id => users.findByID(id),
    locale.value,
    t('system.messaging.rooms.private'),
  ),
)
const subtitle = computed(() => {
  const r = room.value
  if (!r) return ''
  const kind = t(`system.messaging.rooms.kinds.${r.kind}`)
  const people = t('system.messaging.pane.people', { count: r.members.length }, r.members.length)
  return `${kind} · ${people}`
})

const roleOptions = computed(() =>
  ['owner', 'moderator', 'member'].map(value => ({
    value,
    label: t(`system.messaging.pane.roles.${value}`),
  })),
)

const SHIPPED = ''
const agentOptions = computed(() => [
  { value: SHIPPED, label: t('system.messaging.pane.assistant.instance') },
  ...agents.value.map(a => ({
    value: String(a.agentID),
    label: a.meta?.short || a.handle || String(a.agentID),
  })),
])

// The form as the room holds it.
function fromRoom(r) {
  const a = r.meta?.assistant || {}
  Object.assign(draft, {
    name: r.name || '',
    topic: r.meta?.topic || '',
    icon: r.meta?.icon || '',
    color: r.meta?.color || '',
    agentID: a.agentID ? String(a.agentID) : SHIPPED,
    ownContext: !!a.ownContext,
    contextMessages: a.ownContext ? Number(a.contextMessages || 0) : 20,
  })
}

const detailsDirty = computed(() => {
  const r = room.value
  if (!r) return false
  return (
    draft.name !== (r.name || '') ||
    draft.topic !== (r.meta?.topic || '') ||
    draft.icon !== (r.meta?.icon || '') ||
    draft.color !== (r.meta?.color || '')
  )
})
const assistantDirty = computed(() => {
  const a = room.value?.meta?.assistant || {}
  return (
    draft.agentID !== (a.agentID ? String(a.agentID) : SHIPPED) ||
    draft.ownContext !== !!a.ownContext ||
    (draft.ownContext && Number(draft.contextMessages) !== Number(a.contextMessages || 0))
  )
})
const savable = computed(() => editable.value)
const assistantShown = computed(() => editable.value && !!room.value?.assistantChoice)
const dirty = computed(() => detailsDirty.value || (assistantShown.value && assistantDirty.value))

function took(r) {
  room.value = r
  fromRoom(r)
  error.value = ''
  users.resolveUsers(r.members.map(m => String(m.userID))).catch(() => {})
  emit('changed', r)
}

function failure(e) {
  error.value = String(e?.message || e || '')
}

async function load() {
  try {
    const r = await $SystemAPI.chatAdminRoomRead({ roomID: props.id })
    await users.resolveUsers(r.members.map(m => String(m.userID))).catch(() => {})
    room.value = r
    fromRoom(r)
  } catch (e) {
    failed.value = String(e?.message || '')
  }
}

async function setRole(m, role) {
  if (!role || role === m.role) return
  try {
    took(await $SystemAPI.chatAdminMemberRole({ roomID: props.id, userID: m.userID, role }))
  } catch (e) {
    failure(e)
  }
}

async function remove(m) {
  try {
    took(await $SystemAPI.chatAdminMemberRemove({ roomID: props.id, userID: m.userID }))
  } catch (e) {
    failure(e)
  }
}

async function add() {
  const userID = adding.value?.userID || adding.value
  if (!userID) return
  try {
    took(await $SystemAPI.chatAdminMemberAdd({ roomID: props.id, userID: String(userID) }))
    adding.value = null
  } catch (e) {
    failure(e)
  }
}

async function save() {
  saving.value = true
  try {
    if (detailsDirty.value) {
      took(
        await $SystemAPI.chatAdminRoomUpdate({
          roomID: props.id,
          name: draft.name,
          topic: draft.topic,
          icon: draft.icon,
          color: draft.color,
        }),
      )
    }
    if (assistantShown.value && assistantDirty.value) {
      took(
        await $SystemAPI.chatAdminRoomAssistant({
          roomID: props.id,
          agentID: draft.agentID || '0',
          ownContext: draft.ownContext,
          contextMessages: draft.ownContext ? Number(draft.contextMessages || 0) : 0,
        }),
      )
    }
  } catch (e) {
    failure(e)
  } finally {
    saving.value = false
  }
}

// A change in words: "Maja Kovač added Luka Horvat".
const nameOf = id =>
  users.findByID(String(id || ''))?.name ||
  room.value?.members?.find(m => String(m.userID) === String(id))?.name ||
  t('system.messaging.pane.history.someone')
const sentenceOf = e =>
  t(
    `system.messaging.pane.history.actions.${e.action}`,
    {
      actor: nameOf(e.actorID),
      person: nameOf(e.userID),
      role: e.role
        ? t(`system.messaging.pane.roles.${e.role}`).toLocaleLowerCase(locale.value)
        : '',
      count: e.people || 0,
    },
    e.people || 0,
  )

// What was done to the conversation, and the agents a room may choose.
async function loadAround() {
  {
    try {
      const res = await $SystemAPI.chatAdminRoomHistory({ roomID: props.id })
      const set = res?.set || []
      const people = set.flatMap(e => [e.actorID, e.userID]).filter(id => id && id !== '0')
      await users.resolveUsers([...new Set(people.map(String))]).catch(() => {})
      history.value = set
    } catch {
      history.value = []
    }
  }
  if (assistantShown.value) {
    const res = await $SystemAPI.agentList({ limit: 200 }).catch(() => ({ set: [] }))
    agents.value = (res?.set || []).filter(
      a =>
        a.status === 'active' &&
        !a.deletedAt &&
        !Number(a.projectID || 0) &&
        a.meta?.system !== 'human_assistant',
    )
  }
}

onMounted(async () => {
  await load()
  loadAround()
})
defineExpose({ room })
</script>
