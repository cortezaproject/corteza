<template>
  <CDialog
    v-model:visible="visible"
    :title="direct ? t('messaging.details.directTitle') : t('messaging.details.roomTitle')"
    size="md"
  >
    <div v-if="room" class="flex flex-col gap-4" data-testid="messaging-room-dialog">
      <CEditorSection
        v-if="!direct"
        id="messaging-room-details"
        icon="pi pi-comments"
        :title="t('messaging.details.sections.room.title')"
        :description="t('messaging.details.sections.room.description')"
      >
        <div class="flex flex-col gap-4">
          <CFormGroup
            :label="t('messaging.details.name')"
            :description="room.canUpdate ? '' : t('messaging.details.readOnly')"
            input-id="messaging-room-name"
          >
            <InputText
              id="messaging-room-name"
              v-model="name"
              class="w-full"
              maxlength="200"
              :disabled="!room.canUpdate"
              data-testid="messaging-room-name"
            />
          </CFormGroup>

          <CItemTileInput
            :icon="tileIcon"
            :color="tileColor"
            :disabled="!room.canUpdate"
            :none-icon-label="t('messaging.tile.noIcon')"
            :none-color-label="t('messaging.tile.noColor')"
            test-id="messaging-room-tile"
            @update:icon="draftIcon = $event || ''"
            @update:color="draftColor = $event || ''"
          />
        </div>
      </CEditorSection>

      <!-- The room's own answer to @Human, for an owner who may choose it -->
      <CEditorSection
        v-if="!direct && room.canSetAssistant && assistantOn"
        id="messaging-room-assistant"
        resource="corteza::system:agent"
        :title="t('messaging.details.sections.assistant.title')"
        :description="t('messaging.details.sections.assistant.description')"
      >
        <div class="flex flex-col gap-4" data-testid="messaging-room-assistant">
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
      </CEditorSection>

      <CEditorSection
        id="messaging-room-people"
        icon="pi pi-users"
        :title="t('messaging.details.people', { count: members.length })"
        :description="
          t(`messaging.details.sections.people.${direct ? 'directDescription' : 'description'}`)
        "
      >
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
                :fallback="m.name || t('messaging.details.unknown')"
              />
            </div>
            <CPill v-if="m.role === 'owner'" class="shrink-0">
              {{ t('messaging.details.owner') }}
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
              v-if="room.canManageMembers && m.userID !== me"
              icon="pi pi-times"
              severity="secondary"
              variant="text"
              rounded
              size="small"
              class="shrink-0"
              :aria-label="t('messaging.details.remove')"
              v-tooltip.bottom="{ value: t('messaging.details.remove'), showDelay: 500 }"
              :disabled="busy"
              data-testid="messaging-room-remove"
              @click="remove(m.userID)"
            />
          </div>
        </div>

        <CFormGroup v-if="room.canManageMembers" class="mt-4" :label="t('messaging.details.add')">
          <CInputUser
            :model-value="null"
            clear-on-select
            :exclude-users="members.map(m => m.userID)"
            :placeholder="t('messaging.new.peoplePlaceholder')"
            :disabled="busy"
            data-testid="messaging-room-add"
            @select="add($event?.userID)"
          />
        </CFormGroup>
      </CEditorSection>

      <p v-if="error" class="text-sm text-red-600 whitespace-normal break-words" role="alert">
        {{ error }}
      </p>

      <!-- The way out; asked first, since only an owner can add the person back -->
      <div v-if="room.canLeave" class="border-t border-surface pt-4">
        <Button
          :label="t('messaging.details.leave')"
          icon="pi pi-sign-out"
          severity="danger"
          size="small"
          :disabled="busy"
          data-testid="messaging-leave"
          @click="askLeave"
        />
      </div>
      <Popover ref="leavePop">
        <div class="flex max-w-64 flex-col gap-2 text-sm" data-testid="messaging-leave-confirm">
          <span>{{ t('messaging.details.leaveAsk') }}</span>
          <div class="flex justify-end gap-1.5">
            <Button
              :label="t('general.label.cancel')"
              severity="secondary"
              variant="text"
              size="small"
              @click="leavePop?.hide()"
            />
            <Button
              :label="t('messaging.details.leaveAction')"
              severity="danger"
              size="small"
              :loading="busy"
              data-testid="messaging-leave-confirm-button"
              @click="confirmLeave"
            />
          </div>
        </div>
      </Popover>
    </div>

    <template #footer>
      <Button
        :label="t('general.label.close')"
        severity="secondary"
        size="small"
        @click="visible = false"
      />
      <Button
        v-if="!direct && room?.canUpdate"
        :label="t('general.label.save')"
        size="small"
        :disabled="!dirty"
        :loading="busy"
        data-testid="messaging-room-save"
        @click="save"
      />
    </template>
  </CDialog>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CEditorSection from '../editor/CEditorSection.vue'
import CInputSelect from '../input/CInputSelect.vue'
import CInputToggleCard from '../input/CInputToggleCard.vue'
import CPill from '../chip/CPill.vue'
import CInputUser from '../input/CInputUser.vue'
import CItemTileInput from '../input/CItemTileInput.vue'
import { isDirect } from './rooms'

// A conversation's details: a room's name and tile, the assistant that
// answers @Human in it, the people in it, and the way out. Renaming and
// changing who is in it are an owner's, the assistant an owner's who may
// choose rooms' assistants; leaving is asked first.
defineOptions({ name: 'CMessagingRoomDialog' })

const props = defineProps({
  roomID: {
    type: String,
    default: '',
  },
})

const visible = defineModel<boolean>('visible', { default: false })

const { t } = useI18n()
const chat = useChatStore()
const $Auth = inject<any>('$Auth', null)
const $Settings = inject<any>('$Settings', null)
const $SystemAPI = inject<any>('$SystemAPI', null)
const me = computed(() => String($Auth?.user?.userID || ''))

const room = computed(() => (props.roomID ? chat.findRoom(props.roomID) : undefined))
const direct = computed(() => isDirect(room.value))

// Owners first, then in the order people joined.
const members = computed(() =>
  [...(room.value?.members || [])]
    .map((m: any) => ({ userID: String(m.userID), role: m.role, inactive: !!m.inactive }))
    .sort((a, b) => Number(b.role === 'owner') - Number(a.role === 'owner')),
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
const agentOptions = computed(() => {
  const out = [
    { value: DEFAULT, label: t('messaging.details.assistant.default') },
    ...agents.value.map(a => ({
      value: String(a.agentID),
      label: a.meta?.short || a.handle || String(a.agentID),
    })),
  ]
  if (held.value.agentID && !out.some(o => o.value === held.value.agentID)) {
    out.push({ value: held.value.agentID, label: t('messaging.details.assistant.other') })
  }
  return out
})
async function loadAgents() {
  if (!$SystemAPI?.agentList || agentsLoading.value) return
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
  } catch {
    agents.value = []
  } finally {
    agentsLoading.value = false
  }
}

const dirty = computed(() => {
  const named = (draft.value ?? room.value?.name ?? '').trim()
  if (!named) return false
  return detailsDirty.value || assistantDirty.value
})
const detailsDirty = computed(
  () =>
    (draft.value ?? room.value?.name ?? '').trim() !== room.value?.name ||
    tileIcon.value !== (room.value?.meta?.icon || '') ||
    tileColor.value !== (room.value?.meta?.color || ''),
)

const busy = ref(false)
const error = ref('')

watch(visible, on => {
  draft.value = null
  draftIcon.value = null
  draftColor.value = null
  draftAgent.value = null
  draftOwn.value = null
  draftContext.value = null
  error.value = ''
  if (on && room.value?.canSetAssistant && assistantOn.value) loadAgents()
})

// The room went away while its details were open: the person left, or was
// taken out.
watch(room, r => {
  if (!r) visible.value = false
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
    if (detailsDirty.value) {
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
    if (assistantDirty.value) {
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

const leavePop = ref<any>(null)

function askLeave(event: Event) {
  leavePop.value?.show(event)
}

const confirmLeave = () =>
  run(async () => {
    await chat.removeMember(props.roomID, me.value)
    leavePop.value?.hide()
  })
</script>
