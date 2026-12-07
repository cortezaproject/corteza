<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.project.lead') }}</p>

    <CNotice v-if="created" tone="positive">
      <span class="flex flex-wrap items-center gap-x-3 gap-y-1">
        {{ $t('home.wizard.project.created', { name: created.name }) }}
        <RouterLink :to="{ name: 'project.open', params: { projectId: created.projectID } }">
          {{ $t('home.wizard.project.open') }}
        </RouterLink>
      </span>
    </CNotice>
    <CNotice v-else-if="done" tone="positive">{{ $t('home.wizard.project.done') }}</CNotice>

    <template v-if="!created">
      <CFormGroup :label="$t('home.wizard.project.name')" input-id="wizard-project-name">
        <InputText id="wizard-project-name" v-model="name" class="w-full" />
      </CFormGroup>
      <CFormGroup
        :label="$t('home.wizard.project.description')"
        input-id="wizard-project-description"
      >
        <Textarea
          id="wizard-project-description"
          v-model="description"
          rows="3"
          auto-resize
          class="w-full"
        />
      </CFormGroup>

      <CNotice v-if="error" tone="attention">{{ error }}</CNotice>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CNotice } = components

// Starts the first project as a draft, the way Projects › New project does;
// that is the action the wizard's footer runs.
const props = defineProps({ done: { type: Boolean, default: false } })

const { t } = useI18n()

const $SystemAPI = inject('$SystemAPI')

const name = ref('')
const description = ref('')
const saving = ref(false)
const error = ref('')
const created = ref(null)

// true once the project exists
async function create() {
  saving.value = true
  error.value = ''
  try {
    const raw = await $SystemAPI.projectCreate({
      status: 'draft',
      meta: { short: name.value.trim(), description: description.value.trim() },
    })
    created.value = { projectID: raw.projectID, name: raw.meta?.short || name.value.trim() }
    return true
  } catch (e) {
    error.value = e?.message || String(e)
    return false
  } finally {
    saving.value = false
  }
}

defineExpose({
  action: computed(() => ({
    offered: !props.done && !created.value,
    ready: !!name.value.trim(),
    busy: saving.value,
    label: t('home.wizard.project.continue'),
    lastLabel: t('home.wizard.project.finish'),
    run: create,
  })),
})
</script>
