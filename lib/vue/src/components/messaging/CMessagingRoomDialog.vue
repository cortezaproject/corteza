<template>
  <CDialog
    v-model:visible="visible"
    :title="direct ? t('messaging.details.directTitle') : t('messaging.details.roomTitle')"
    size="sm"
  >
    <div v-if="room" class="flex flex-col gap-4" data-testid="messaging-room-dialog">
      <CFormGroup
        v-if="!direct"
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
        v-if="!direct"
        :icon="tileIcon"
        :color="tileColor"
        :disabled="!room.canUpdate"
        :none-icon-label="t('messaging.tile.noIcon')"
        :none-color-label="t('messaging.tile.noColor')"
        test-id="messaging-room-tile"
        @update:icon="draftIcon = $event || ''"
        @update:color="draftColor = $event || ''"
      />

      <div class="flex flex-col gap-2">
        <div class="text-sm font-semibold">
          {{ t('messaging.details.people', { count: members.length }) }}
        </div>
        <div
          v-for="m in members"
          :key="m.userID"
          class="flex items-center gap-2 text-sm"
          data-testid="messaging-room-member"
        >
          <div class="min-w-0 flex-1 whitespace-normal break-words">
            <CUserAvatar :userID="m.userID" with-name :fallback="t('messaging.details.unknown')" />
          </div>
          <CPill v-if="m.role === 'owner'" class="shrink-0">
            {{ t('messaging.details.owner') }}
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

      <CFormGroup v-if="room.canManageMembers" :label="t('messaging.details.add')">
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
import CPill from '../chip/CPill.vue'
import CInputUser from '../input/CInputUser.vue'
import CItemTileInput from '../input/CItemTileInput.vue'
import { isDirect } from './rooms'

// A conversation's details: a room's name, the people in it, and the way
// out. Renaming and changing who is in it are an owner's; leaving is asked
// first.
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
const me = computed(() => String($Auth?.user?.userID || ''))

const room = computed(() => (props.roomID ? chat.findRoom(props.roomID) : undefined))
const direct = computed(() => isDirect(room.value))

// Owners first, then in the order people joined.
const members = computed(() =>
  [...(room.value?.members || [])]
    .map((m: any) => ({ userID: String(m.userID), role: m.role }))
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

const dirty = computed(() => {
  const named = (draft.value ?? room.value?.name ?? '').trim()
  if (!named) return false
  return (
    named !== room.value?.name ||
    tileIcon.value !== (room.value?.meta?.icon || '') ||
    tileColor.value !== (room.value?.meta?.color || '')
  )
})

const busy = ref(false)
const error = ref('')

watch(visible, () => {
  draft.value = null
  draftIcon.value = null
  draftColor.value = null
  error.value = ''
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
    await chat.updateRoom(
      props.roomID,
      (draft.value ?? room.value?.name ?? '').trim(),
      tileIcon.value,
      tileColor.value,
    )
    draft.value = null
    draftIcon.value = null
    draftColor.value = null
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
