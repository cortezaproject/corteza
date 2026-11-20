<template>
  <CDialog v-model:visible="visible" :title="t('messaging.new.title')" size="md">
    <div class="flex flex-col gap-4" data-testid="messaging-new-dialog">
      <CSegmented
        v-if="kinds.length > 1"
        v-model="kind"
        :options="kinds"
        fluid
        test-id="messaging-new-kind"
      />

      <CFormGroup
        v-if="kind === 'room'"
        :label="t('messaging.new.name')"
        input-id="messaging-new-name"
        required
      >
        <InputText
          id="messaging-new-name"
          v-model="name"
          class="w-full"
          maxlength="200"
          data-testid="messaging-new-name"
        />
      </CFormGroup>

      <CItemTileInput
        v-if="kind === 'room'"
        :icon="icon"
        :color="color"
        :none-icon-label="t('messaging.tile.noIcon')"
        :none-color-label="t('messaging.tile.noColor')"
        test-id="messaging-new-tile"
        @update:icon="icon = $event || ''"
        @update:color="color = $event || ''"
      />

      <CFormGroup
        :label="t('messaging.new.people')"
        :description="
          kind === 'direct'
            ? t('messaging.new.directHelp', { max: DIRECT_MAX_OTHERS })
            : t('messaging.new.roomHelp')
        "
        :required="kind === 'direct'"
      >
        <CInputUser
          v-model="people"
          multiple
          :exclude-users="me ? [me] : []"
          :placeholder="t('messaging.new.peoplePlaceholder')"
          data-testid="messaging-new-people"
        />
      </CFormGroup>

      <p v-if="tooMany" class="text-sm text-red-600 whitespace-normal break-words" role="alert">
        {{ t('messaging.new.tooMany', { max: DIRECT_MAX_OTHERS }) }}
      </p>
      <p v-else-if="error" class="text-sm text-red-600 whitespace-normal break-words" role="alert">
        {{ error }}
      </p>
    </div>

    <template #footer>
      <Button
        :label="t('general.label.cancel')"
        severity="secondary"
        size="small"
        @click="visible = false"
      />
      <Button
        :label="t('messaging.new.create')"
        size="small"
        :disabled="!valid"
        :loading="saving"
        data-testid="messaging-new-create"
        @click="create"
      />
    </template>
  </CDialog>
</template>

<script setup lang="ts">
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CInputUser from '../input/CInputUser.vue'
import CItemTileInput from '../input/CItemTileInput.vue'
import { DIRECT_MAX_OTHERS } from './rooms'
import { useMessagingStarts } from './starts'

// Starts a conversation: a private one with the people picked, or a named
// room they are added to, each offered only to who may start it. The new
// conversation becomes the one shown.
defineOptions({ name: 'CMessagingNewDialog' })

const visible = defineModel<boolean>('visible', { default: false })

const emit = defineEmits<{ (_e: 'created', _roomID: string): void }>()

const { t } = useI18n()
const chat = useChatStore()
const $Auth = inject<any>('$Auth', null)
const me = computed(() => String($Auth?.user?.userID || ''))

const starts = useMessagingStarts()
const kind = ref<'direct' | 'room'>(starts.direct.value ? 'direct' : 'room')
const kinds = computed(() => [
  ...(starts.direct.value ? [{ label: t('messaging.new.direct'), value: 'direct' }] : []),
  ...(starts.room.value ? [{ label: t('messaging.new.room'), value: 'room' }] : []),
])

const name = ref('')
const icon = ref('')
const color = ref('')
const people = ref<string[]>([])
const saving = ref(false)
const error = ref('')

const tooMany = computed(() => kind.value === 'direct' && people.value.length > DIRECT_MAX_OTHERS)
const valid = computed(() =>
  kind.value === 'direct' ? people.value.length > 0 && !tooMany.value : !!name.value.trim(),
)

async function create() {
  if (!valid.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const room = await chat.createRoom(
      kind.value,
      kind.value === 'room' ? name.value.trim() : '',
      people.value.map(String),
      icon.value,
      color.value,
    )
    const roomID = String(room.roomID)
    chat.activeRoomID = roomID
    emit('created', roomID)
    visible.value = false
  } catch (e: any) {
    error.value = e?.message || t('messaging.new.failed')
  } finally {
    saving.value = false
  }
}
</script>
