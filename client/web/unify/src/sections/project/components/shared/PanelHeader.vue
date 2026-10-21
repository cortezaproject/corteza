<template>
  <div
    class="sticky top-0 z-10"
    :class="bare ? 'bg-emphasis pb-3 lg:pb-4' : 'bg-surface'"
    data-test-id="panel-head"
  >
    <div
      :class="{ 'bg-surface border border-surface rounded-xl overflow-hidden': bare }"
      data-test-id="panel-band"
    >
      <div
        class="flex items-start gap-3 px-3 py-3 sm:px-5 sm:py-4 border-surface flex-wrap"
        :class="{ 'border-b': !bare || $slots.tabs }"
        data-test-id="panel-header"
      >
        <div class="h-10 flex items-center gap-3 shrink-0">
          <Button
            v-tooltip.bottom="backLabel"
            :aria-label="backLabel"
            icon="pi pi-arrow-left"
            severity="secondary"
            variant="text"
            rounded
            class="-ml-3"
            :data-test-id="backTestId"
            @click="$emit('back')"
          />
          <slot name="tile">
            <span
              class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
              :class="hue(tileTint).solid"
            >
              <i :class="tileIcon" />
            </span>
          </slot>
        </div>
        <div class="flex-1 min-w-48 min-h-10 flex flex-col justify-center">
          <div
            class="text-lg font-semibold leading-tight text-color whitespace-normal break-words"
            data-test-id="panel-title"
          >
            <slot name="title">{{ title }}</slot>
          </div>
          <div
            v-if="subtitle"
            class="max-sm:hidden text-sm text-muted-color whitespace-normal break-words"
            data-test-id="panel-subtitle"
          >
            {{ subtitle }}
          </div>
        </div>
        <div class="min-h-10 ml-auto flex items-center justify-end gap-3 flex-wrap">
          <slot name="tags" />
          <ReadOnlyPill />
          <template v-if="editable">
            <span
              v-if="status === 'saving'"
              class="flex items-center gap-2 text-sm text-muted-color"
              data-test-id="panel-status"
              data-status="saving"
            >
              <i class="pi pi-spin pi-spinner text-xs" />
              {{ $t('project.console.panel.saving') }}
            </span>
            <span
              v-else-if="status === 'saved' && !dirty"
              class="flex items-center gap-2 text-sm text-muted-color"
              data-test-id="panel-status"
              data-status="saved"
            >
              <i class="pi pi-check text-xs" />
              {{ $t('project.console.panel.savedAt', { time: savedTime }) }}
            </span>
            <span
              v-else-if="status === 'error'"
              class="flex items-center gap-1 text-sm text-red-600 dark:text-red-400"
              data-test-id="panel-status"
              data-status="error"
            >
              <span v-tooltip.bottom="errorText" class="flex items-center gap-2">
                <i class="pi pi-exclamation-circle text-xs" />
                {{ $t('project.console.panel.saveError') }}
              </span>
              <span aria-hidden="true">—</span>
              <Button
                :label="$t('project.console.panel.retry')"
                size="small"
                variant="link"
                class="p-0"
                data-test-id="panel-retry"
                @click="$emit(savable ? 'save' : 'retry')"
              />
            </span>
            <slot name="actions" />
            <Button
              v-if="savable"
              :label="saveLabel || $t('project.console.panel.save')"
              icon="pi pi-check"
              size="small"
              :disabled="!dirty || !canSave"
              :loading="status === 'saving'"
              :data-test-id="saveTestId"
              @click="$emit('save')"
            />
            <Button
              v-if="deletable"
              v-tooltip.bottom="deleteLabel"
              :aria-label="deleteLabel"
              icon="pi pi-trash"
              size="small"
              severity="danger"
              variant="outlined"
              data-test-id="panel-delete"
              @click="$emit('delete')"
            />
          </template>
        </div>
      </div>
      <slot name="tabs" />
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import ReadOnlyPill from './ReadOnlyPill.vue'
import { useI18n } from 'vue-i18n'

// Header band of an item open in a project section pane, standing in for the
// section's own: an arrow back to the section's overview, the item's solid hue
// tile (the section's when it names none), what is open with its description
// or what it holds under it, its tags, and while the version is editable the
// save status (saving, saved at, or failed with a retry), extra actions, Save
// when `savable` (on while `dirty` and `canSave`) and delete. Retry is a
// `save` when the header holds Save, a `retry` for a caller with its own. The
// `title` slot stands in for the plain title and the `tile` slot for the tile.
// Below sm the description is left to the pane below, and the tags and actions
// stay right-aligned when they wrap. The band pins to the top of the pane body
// while the item scrolls under it, and the `tabs` slot pins with it. In a bare
// pane the band is its own card, as the section's header card is.
const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  icon: { type: String, default: '' },
  tint: { type: String, default: 'gray' },
  backLabel: { type: String, required: true },
  backTestId: { type: String, default: 'panel-back' },
  dirty: { type: Boolean, default: false },
  savable: { type: Boolean, default: false },
  canSave: { type: Boolean, default: true },
  saveLabel: { type: String, default: '' },
  saveTestId: { type: String, default: 'panel-save' },
  deleteLabel: { type: String, default: '' },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  status: { type: String, default: 'idle' },
  savedAt: { type: Date, default: null },
  error: { type: [Error, Object], default: null },
})

defineEmits(['back', 'save', 'retry', 'delete'])

const { locale } = useI18n()
const section = inject('projectPaneSection', null)
const bare = inject('projectPaneBare', null)

const tileIcon = computed(() => props.icon || section?.value?.icon || 'pi pi-circle')
const tileTint = computed(() => (props.icon ? props.tint : section?.value?.hue || props.tint))

const savedTime = computed(
  () =>
    props.savedAt?.toLocaleTimeString(locale.value, { hour: '2-digit', minute: '2-digit' }) || '',
)

const errorText = computed(() => props.error?.message || String(props.error || ''))
</script>
