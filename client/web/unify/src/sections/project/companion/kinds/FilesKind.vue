<template>
  <div class="flex flex-col gap-3" data-test-id="companion-files">
    <CFileDropZone multiple compact :drop-label="dropLabel" @select="$emit('add', $event)" />
    <CFileList
      :files="rows"
      :rowAttrs="
        f => ({
          'data-test-id': 'companion-file',
          'data-key': f.key,
          'data-state': f.uploaded ? 'uploaded' : 'waiting',
        })
      "
      :nameAttrs="() => ({ 'data-test-id': 'companion-file-name' })"
      :locale="locale"
    >
      <!-- Its type and size, then whether it is on the page yet -->
      <template #caption="{ file, text }">
        <span class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1">
          <span>{{ text }}</span>
          <CPill :tone="file.uploaded ? 'positive' : 'neutral'" data-test-id="companion-file-state">
            {{ file.state }}
          </CPill>
        </span>
      </template>
      <template #actions="{ file }">
        <Button
          v-tooltip.bottom="removeLabel"
          :aria-label="removeLabel"
          icon="pi pi-times"
          size="small"
          severity="secondary"
          variant="text"
          class="!h-8 !w-8 shrink-0"
          data-test-id="companion-file-remove"
          @click="$emit('remove', file.key)"
        />
      </template>
    </CFileList>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

// Step kind `files`: a drop zone that picks files, then one row per file
// picked — its name, its type and size, and whether it is on the page yet —
// each with a button that takes it off the list.
defineProps({
  // [{ key, name, size, mimetype, image, uploaded, state }]
  rows: { type: Array, required: true },
  dropLabel: { type: String, default: '' },
  removeLabel: { type: String, default: '' },
})

defineEmits(['add', 'remove'])

const { CFileDropZone, CFileList, CPill } = components

const { locale } = useI18n()
</script>
