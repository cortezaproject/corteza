<template>
  <CDialog
    :visible="visible"
    :title="title"
    :data-test-id="testId"
    @update:visible="$emit('update:visible', $event)"
    size="md"
  >
    <form class="flex flex-col gap-4" @submit.prevent="create">
      <p v-if="lead" class="text-sm text-muted-color">{{ lead }}</p>
      <CFormGroup :input-id="`${testId}-name`" :label="$t('project.console.newItem.name')">
        <InputText
          :id="`${testId}-name`"
          v-model="name"
          autofocus
          :invalid="!name.trim()"
          :data-test-id="`${testId}-name`"
        />
      </CFormGroup>
      <ItemTileInput
        v-if="kind"
        :icon="icon"
        :color="color"
        :test-id="testId"
        @update:icon="icon = $event || ''"
        @update:color="color = $event || ''"
      />
      <CFormGroup
        v-if="withDescription"
        :input-id="`${testId}-description`"
        :label="$t('project.console.newItem.description')"
      >
        <MarkdownTextarea
          :id="`${testId}-description`"
          :html="false"
          v-model="description"
          :rows="6"
          :data-test-id="`${testId}-description`"
        />
      </CFormGroup>
      <p class="text-xs text-muted-color flex items-center gap-1.5">
        <i class="pi pi-external-link text-xs" />
        {{ $t('project.console.newItem.opensEditor') }}
      </p>
    </form>
    <template #footer>
      <Button
        size="small"
        :label="$t('project.console.newItem.cancel')"
        severity="secondary"
        variant="text"
        :data-test-id="`${testId}-cancel`"
        @click="$emit('update:visible', false)"
      />
      <Button
        size="small"
        :label="$t('project.console.newItem.create')"
        icon="pi pi-external-link"
        icon-pos="right"
        :disabled="!name.trim()"
        :loading="creating"
        :data-test-id="`${testId}-create`"
        @click="create"
      />
    </template>
  </CDialog>
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { resourceKind } from '@planetcrust/human-vue'
import { ref, watch } from 'vue'

// The few things a new item outside the project's panes is made with: its
// name, prefilled; its icon and colour, prefilled with its kind's, so the item
// draws the tile its project card does; and a description when the item keeps
// one. Create hands them on; the caller makes the item and opens its editor.
const props = defineProps({
  visible: { type: Boolean, default: false },
  title: { type: String, required: true },
  lead: { type: String, default: '' },
  defaultName: { type: String, default: '' },
  // The item's resource kind ("system:agent"); none leaves the tile out.
  kind: { type: String, default: '' },
  withDescription: { type: Boolean, default: true },
  creating: { type: Boolean, default: false },
  testId: { type: String, default: 'new-item' },
})

const emit = defineEmits(['update:visible', 'create'])

const name = ref('')
const description = ref('')
const icon = ref('')
const color = ref('')

watch(
  () => props.visible,
  open => {
    if (!open) return
    const own = resourceKind(props.kind)
    name.value = props.defaultName
    description.value = ''
    icon.value = own?.icon || ''
    color.value = own?.hue || ''
  },
  { immediate: true },
)

const create = () => {
  if (!name.value.trim() || props.creating) return
  emit('create', {
    name: name.value.trim(),
    description: description.value.trim(),
    icon: icon.value,
    color: color.value,
  })
}
</script>
