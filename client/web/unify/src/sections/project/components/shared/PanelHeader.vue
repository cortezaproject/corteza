<template>
  <div class="sticky top-0 z-10 bg-emphasis pb-3 lg:pb-4" data-test-id="panel-head">
    <CPageHeader
      :back="backLabel"
      :back-test-id="backTestId"
      class="overflow-hidden"
      data-test-id="panel-band"
      @back="$emit('back')"
    >
      <template #tile>
        <slot name="tile">
          <CIconTile :icon="tileIcon" :hue="tileTint" />
        </slot>
      </template>
      <template #title>
        <span data-test-id="panel-title">
          <slot name="title">{{ title }}</slot>
        </span>
      </template>
      <template v-if="subtitle || $slots.description" #description>
        <span v-if="subtitle" class="max-sm:hidden" data-test-id="panel-subtitle">
          {{ subtitle }}
        </span>
        <slot name="description" />
      </template>
      <template #actions>
        <slot name="tags" />
        <template v-if="editable">
          <SaveStatus
            :status="status"
            :saved-at="savedAt"
            :dirty="dirty"
            :error="error"
            @retry="$emit(savable ? 'save' : 'retry')"
          />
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
        </template>
        <slot name="grant" />
        <template v-if="editable">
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
      </template>
      <template v-if="$slots.tabs" #toolbar>
        <slot name="tabs" />
      </template>
    </CPageHeader>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import SaveStatus from './SaveStatus.vue'

const { CIconTile, CPageHeader } = components

// Header card of an item open in a project section pane, standing in for the
// section's own: a CPageHeader with an arrow back to the section's overview, the item's hue
// tile (the section's when it names none), what is open with its description
// or what it holds under it, its tags, and while the version is editable the
// save status (saving, saved at, or failed with a retry), extra actions, Save
// when `savable` (on while `dirty` and `canSave`) and delete. Retry is a
// `save` when the header holds Save, a `retry` for a caller with its own. The
// `title` slot stands in for the plain title and the `tile` slot for the tile;
// the `description` slot adds a line under the subtitle.
// Below sm the description is left to the pane below, and the tags and actions
// stay right-aligned when they wrap. The card pins to the top of the pane body
// while the item scrolls under it, and the `tabs` slot, a band under it in the
// same card, pins with it.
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

const section = inject('projectPaneSection', null)

const tileIcon = computed(() => props.icon || section?.value?.icon || 'pi pi-circle')
const tileTint = computed(() => (props.icon ? props.tint : section?.value?.hue || props.tint))
</script>
