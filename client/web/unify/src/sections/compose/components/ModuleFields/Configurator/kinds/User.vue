<template>
  <div class="flex flex-col gap-6">
    <!-- Preset with current user -->
    <CInputToggleCard
      v-model="field.options.presetWithAuthenticated"
      :label="$t('field.kind.user.presetWithCurrentUser')"
      :description="$t('field.kind.user.presetWithCurrentUserDescription')"
    />

    <!-- Avatar beside each user -->
    <CInputToggleCard
      v-model="field.options.showAvatar"
      :label="$t('field.kind.user.showAvatar')"
    />

    <!-- Role filter -->
    <CFormGroup :label="$t('field.kind.user.roles.label')">
      <CInputSelect
        multiple
        display="comma"
        v-model="selectedRoles"
        :options="roleOptions"
        option-label="name"
        option-value="roleID"
        :placeholder="$t('field.kind.user.roles.placeholder')"
        :loading="loadingRoles"
        :hide-search="false"
        class="w-full"
        @update:model-value="field.options.roles = $event"
      />
    </CFormGroup>

    <!-- Multi-value select type -->
    <template v-if="field.isMulti">
      <CInputChoices
        v-model="field.options.selectType"
        :label="$t('field.kind.select.optionType.label')"
        :options="selectTypeOptions"
        input-id="userSelectType"
        @update:model-value="onSelectTypeChange"
      />

      <CInputToggleCard
        v-if="showAllowDuplicates"
        :model-value="!field.options.isUniqueMultiValue"
        :label="$t('field.kind.select.allow-duplicates')"
        :description="$t('field.kind.select.allow-duplicates-description')"
        @update:model-value="field.options.isUniqueMultiValue = !$event"
      />
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputSelect } = components

const { t } = useI18n()

const field = inject('fieldDraft')

const $SystemAPI = inject('$SystemAPI')

const roleOptions = ref([])
const loadingRoles = ref(false)

// Roles where duplicates can be allowed
const duplicatesAllowedTypes = ['default', 'each']
const showAllowDuplicates = computed(() =>
  duplicatesAllowedTypes.includes(field.value.options.selectType),
)

const selectTypeOptions = computed(() => [
  { value: 'default', label: t('field.kind.select.optionType.default') },
  { value: 'multiple', label: t('field.kind.select.optionType.multiple') },
  { value: 'each', label: t('field.kind.select.optionType.each') },
])

// selectedRoles is initialized from field.options.roles (array of roleIDs)
const selectedRoles = computed({
  get: () => field.value.options.roles || [],
  set: val => {
    field.value.options.roles = val
  },
})

function onSelectTypeChange(val) {
  const allowDuplicates = duplicatesAllowedTypes.includes(val)
  if (!allowDuplicates) {
    field.value.options.isUniqueMultiValue = true
  }
}

onMounted(async () => {
  if (!$SystemAPI) return
  loadingRoles.value = true
  try {
    const { set } = await $SystemAPI.roleList({ limit: 200, sort: 'name ASC' })
    roleOptions.value = set || []
  } catch {
    // ignore
  } finally {
    loadingRoles.value = false
  }
})
</script>
