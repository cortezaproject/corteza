<template>
  <Dialog
    :visible="visible"
    modal
    :header="title"
    :style="{ width: '32rem' }"
    :data-test-id="testId"
    @update:visible="$emit('update:visible', $event)"
  >
    <form class="flex flex-col gap-4" @submit.prevent="create">
      <p v-if="lead" class="text-sm text-muted-color">{{ lead }}</p>
      <slot />
      <FormField :id="`${testId}-name`" :label="$t('project.console.newItem.name')">
        <InputText
          :id="`${testId}-name`"
          v-model="name"
          autofocus
          :invalid="!name.trim()"
          :data-test-id="`${testId}-name`"
        />
      </FormField>
      <FormField
        v-if="withDescription"
        :id="`${testId}-description`"
        :label="$t('project.console.newItem.description')"
      >
        <Textarea
          :id="`${testId}-description`"
          v-model="description"
          rows="3"
          auto-resize
          :data-test-id="`${testId}-description`"
        />
      </FormField>
      <p class="text-xs text-muted-color flex items-center gap-1.5">
        <i class="pi pi-external-link text-xs" />
        {{ $t('project.console.newItem.opensEditor') }}
      </p>
    </form>
    <template #footer>
      <Button
        :label="$t('project.console.newItem.cancel')"
        severity="secondary"
        variant="text"
        :data-test-id="`${testId}-cancel`"
        @click="$emit('update:visible', false)"
      />
      <Button
        :label="$t('project.console.newItem.create')"
        icon="pi pi-external-link"
        icon-pos="right"
        :disabled="!name.trim()"
        :loading="creating"
        :data-test-id="`${testId}-create`"
        @click="create"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { ref, watch } from 'vue'
import FormField from './FormField.vue'

// The few things a new item outside the project's panes is made with: its
// name, prefilled, and a description when the item keeps one; the default
// slot holds any choice that comes before them. Create hands them on; the
// caller makes the item and opens its editor.
const props = defineProps({
  visible: { type: Boolean, default: false },
  title: { type: String, required: true },
  lead: { type: String, default: '' },
  defaultName: { type: String, default: '' },
  withDescription: { type: Boolean, default: true },
  creating: { type: Boolean, default: false },
  testId: { type: String, default: 'new-item' },
})

const emit = defineEmits(['update:visible', 'create'])

const name = ref('')
const description = ref('')

watch(
  () => props.visible,
  open => {
    if (!open) return
    name.value = props.defaultName
    description.value = ''
  },
  { immediate: true },
)

// A new default replaces the name only while it is still the old default.
watch(
  () => props.defaultName,
  (now, was) => {
    if (name.value === was) name.value = now
  },
)

const create = () => {
  if (!name.value.trim() || props.creating) return
  emit('create', { name: name.value.trim(), description: description.value.trim() })
}
</script>
