<template>
  <Button
    :label="$t('app.preview.open')"
    icon="pi pi-eye"
    severity="secondary"
    variant="text"
    size="small"
    :disabled="!source"
    data-test-id="custom-app-preview"
    @click="visible = true"
  />
  <Dialog
    v-model:visible="visible"
    modal
    :header="title || $t('app.preview.title')"
    :style="{ width: '95vw', height: '92vh' }"
    :pt="{ content: { class: 'flex flex-col flex-1 min-h-0 gap-2' } }"
    data-test-id="custom-app-preview-dialog"
  >
    <CNotice tone="info">
      {{ $t('app.preview.live') }}
    </CNotice>
    <div
      v-if="problem"
      class="flex flex-1 items-center justify-center text-muted-color italic"
      data-test-id="custom-app-preview-problem"
    >
      {{ problem }}
    </div>
    <CustomAppFrame
      v-else
      class="flex-1 min-h-0"
      :source="source"
      :source-meta="sourceMeta"
      :name="name"
      :context="context"
      :resizable="false"
      @title="title = $event"
      @navigated="problem = $t('app.state.navigated')"
    />
  </Dialog>
</template>

<script setup>
// Runs the page as it stands in an editor, saved or not, in the custom app
// sandbox. Each opening starts a fresh frame on what the editor holds then.
import { components } from '@planetcrust/human-vue'
import { ref, watch } from 'vue'
import CustomAppFrame from './CustomAppFrame.vue'

const { CNotice } = components

defineProps({
  source: { type: String, default: '' },
  // What the page declares, by name; IDs are resolved when missing.
  sourceMeta: { type: Object, default: () => ({}) },
  name: { type: String, default: '' },
  // What `human.context()` answers; null where the page is an application.
  context: { type: Object, default: null },
})

const visible = ref(false)
const title = ref('')
const problem = ref('')

watch(visible, open => {
  if (!open) return
  title.value = ''
  problem.value = ''
})
</script>
