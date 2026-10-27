<template>
  <div class="flex flex-col gap-3" data-test-id="companion-files">
    <CFileDropZone multiple compact :drop-label="dropLabel" @select="$emit('add', $event)" />
    <div
      v-for="f in rows"
      :key="f.key"
      class="flex items-start gap-3 p-3 rounded-lg ring-1 ring-inset ring-surface bg-surface"
      data-test-id="companion-file"
      :data-key="f.key"
      :data-state="f.uploaded ? 'uploaded' : 'waiting'"
    >
      <span class="w-6 h-6 grid place-items-center shrink-0 rounded-md" :class="TILE">
        <i class="pi text-xs" :class="f.image ? 'pi-image' : 'pi-file'" />
      </span>
      <span class="flex-1 min-w-0">
        <span
          class="block text-sm font-semibold text-color whitespace-normal break-words"
          data-test-id="companion-file-name"
        >
          {{ f.name }}
        </span>
        <span class="block text-xs text-muted-color mt-0.5" data-test-id="companion-file-note">
          {{ f.note }}
        </span>
      </span>
      <CPill
        :tone="f.uploaded ? 'positive' : 'neutral'"
        class="shrink-0"
        data-test-id="companion-file-state"
      >
        {{ f.state }}
      </CPill>
      <Button
        v-tooltip.bottom="removeLabel"
        :aria-label="removeLabel"
        icon="pi pi-times"
        size="small"
        severity="secondary"
        variant="text"
        class="shrink-0"
        data-test-id="companion-file-remove"
        @click="$emit('remove', f.key)"
      />
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'

// Step kind `files`: a drop zone that picks files, then one row per file
// picked — its name, what it is and how big, and whether it is on the page
// yet — each with a button that takes it off the list.
defineProps({
  // [{ key, name, note, image, uploaded, state }]
  rows: { type: Array, required: true },
  dropLabel: { type: String, default: '' },
  removeLabel: { type: String, default: '' },
})

defineEmits(['add', 'remove'])

const { CFileDropZone, CPill } = components

const TILE = hue('emerald').pill
</script>
