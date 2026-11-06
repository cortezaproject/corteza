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

      <div>
        <Button
          :label="$t('home.wizard.project.create')"
          :loading="saving"
          :disabled="!name.trim()"
          data-test-id="home-wizard-project-create"
          @click="create"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { inject, ref } from 'vue'

const { CNotice } = components

// Starts the first project as a draft, the way Projects › New project does.
defineProps({ done: { type: Boolean, default: false } })
const emit = defineEmits(['saved'])

const $SystemAPI = inject('$SystemAPI')

const name = ref('')
const description = ref('')
const saving = ref(false)
const error = ref('')
const created = ref(null)

async function create() {
  saving.value = true
  error.value = ''
  try {
    const raw = await $SystemAPI.projectCreate({
      status: 'draft',
      meta: { short: name.value.trim(), description: description.value.trim() },
    })
    created.value = { projectID: raw.projectID, name: raw.meta?.short || name.value.trim() }
    emit('saved')
  } catch (e) {
    error.value = e?.message || String(e)
  } finally {
    saving.value = false
  }
}
</script>
