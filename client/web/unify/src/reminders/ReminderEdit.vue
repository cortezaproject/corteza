<template>
  <div class="flex h-full min-h-0 flex-col">
    <div class="flex shrink-0 items-center gap-2 border-b border-surface px-2 py-2">
      <Button
        icon="pi pi-chevron-left"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        :aria-label="$t('general.label.back')"
        v-tooltip.bottom="$t('general.label.back')"
        data-test-id="button-back"
        @click="$emit('back')"
      />
      <span class="flex-1 text-base font-semibold text-color" data-test-id="reminder-form-title">
        {{ $t(isNew ? 'reminder.edit.newTitle' : 'reminder.edit.title') }}
      </span>
      <Button
        icon="pi pi-check"
        size="small"
        :label="$t('general.label.save')"
        :disabled="disableSave"
        :loading="processing"
        data-test-id="button-save"
        @click="save"
      />
    </div>

    <form v-if="localReminder" class="flex-1 overflow-auto p-4" @submit.prevent="save">
      <div class="flex flex-col gap-4">
        <CFormGroup :label="$t('reminder.edit.titleLabel')">
          <InputText
            v-model="localReminder.payload.title"
            data-test-id="input-title"
            class="w-full"
            :placeholder="$t('reminder.edit.titlePlaceholder')"
          />
        </CFormGroup>

        <CFormGroup :label="$t('reminder.edit.remindAtLabel')">
          <div class="mb-2 flex flex-wrap gap-1.5" data-test-id="reminder-quick-times">
            <button
              v-for="quick in QUICK_TIMES"
              :key="quick.key"
              type="button"
              class="rounded-full border px-2.5 py-0.5 text-xs transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              :class="
                activeQuick === quick.key
                  ? 'border-primary bg-primary-50 font-medium text-primary dark:bg-primary-950/40'
                  : 'border-surface text-color hover:bg-emphasis'
              "
              :aria-pressed="activeQuick === quick.key"
              :data-test-id="`reminder-quick-${quick.key}`"
              @click="setQuick(quick)"
            >
              {{ $t(`reminder.quick.${quick.key}`) }}
            </button>
          </div>
          <CInputDateTime
            v-model="localReminder.remindAt"
            data-test-id="select-remind-at"
            only-future
          />
        </CFormGroup>

        <CFormGroup :label="$t('reminder.edit.notesLabel')">
          <MarkdownTextarea
            v-model="localReminder.payload.notes"
            :html="false"
            data-test-id="textarea-notes"
            :rows="5"
            class="w-full"
            :placeholder="$t('reminder.edit.notesPlaceholder')"
          />
        </CFormGroup>

        <CFormGroup :label="$t('reminder.edit.assigneeLabel')">
          <CInputUser
            v-model="localReminder.assignedTo"
            data-test-id="select-assignee"
            :placeholder="$t('reminder.edit.assigneePlaceholder')"
          />
        </CFormGroup>

        <CFormGroup v-if="localReminder.payload?.link" :label="$t('reminder.edit.linkLabel')">
          <div class="flex items-center gap-2">
            <InputText
              v-model="localReminder.payload.link.label"
              data-test-id="input-link"
              class="flex-1"
            />
            <Button
              v-if="route"
              v-tooltip.bottom="$t('reminder.recordPageLink')"
              :aria-label="$t('reminder.recordPageLink')"
              icon="pi pi-external-link"
              severity="secondary"
              outlined
              @click.prevent="router.push(route)"
            />
          </div>
        </CFormGroup>
      </div>
    </form>
  </div>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { NoID, system } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { recordRoute } from './reminderLinks'
import { QUICK_TIMES } from './reminderTime'

const { CInputDateTime, CInputUser } = components

// A reminder's form, new or existing: Back and Save in its header, and quick
// times that set When from now.
const props = defineProps({
  reminder: { type: Object, default: () => null },
  processing: { type: Boolean, default: false },
})

const emit = defineEmits(['back', 'save'])

const router = useRouter()
const localReminder = ref(null)
const activeQuick = ref(null)
// The value the last quick time wrote, so a hand edit of When clears it.
let quickValue = null

watch(
  () => props.reminder,
  reminder => {
    localReminder.value = reminder
      ? new system.Reminder({
          ...reminder,
          payload: {
            ...(reminder.payload || {}),
            ...(reminder.payload?.link ? { link: { ...reminder.payload.link } } : {}),
          },
        })
      : null
    activeQuick.value = null
    quickValue = null
  },
  { immediate: true },
)

watch(
  () => localReminder.value?.remindAt,
  value => {
    if (quickValue && String(value) !== quickValue) activeQuick.value = null
  },
)

const isNew = computed(() => !props.reminder?.reminderID || props.reminder.reminderID === NoID)

const disableSave = computed(() => !localReminder.value?.payload?.title?.trim())

const route = computed(() => recordRoute(localReminder.value))

function setQuick(quick) {
  quickValue = new Date(Date.now() + quick.ms).toISOString()
  localReminder.value.remindAt = quickValue
  activeQuick.value = quick.key
}

function save() {
  if (disableSave.value) return
  emit('save', localReminder.value)
}
</script>
