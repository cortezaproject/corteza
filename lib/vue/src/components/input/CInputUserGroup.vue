<template>
  <Select
    :aria-labelledby="groupLabel"
    :model-value="selectedUserGroup"
    @update:model-value="onSelect"
    :options="filteredOptions"
    :option-label="getOptionLabel"
    data-key="userGroupID"
    :placeholder="placeholder"
    :disabled="disabled"
    :loading="loading"
    class="w-full"
    filter
    fluid
    :showClear="clearable"
    @show="onShow"
    :pt="{ overlay: { class: 'max-w-lg' } }"
  >
    <template #option="{ option }">
      <div class="flex flex-col w-full min-w-0 whitespace-normal break-words">
        <div class="flex items-center justify-between w-full">
          <span>
            {{ getOptionLabel(option) }}
          </span>
          <CPill v-if="option.deletedAt" tone="negative" class="ms-2">
            {{ $t('general.deleted') }}
          </CPill>
        </div>
        <small v-if="option.meta?.description" class="text-muted-color">
          <CMarkdownLine :source="option.meta.description" />
        </small>
      </div>
    </template>
  </Select>
</template>

<script setup>
import { useGroupLabel } from './formGroupLabel'
import CMarkdownLine from '../CMarkdownLine.vue'
import CPill from '../chip/CPill.vue'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

// The label of the form group this sits in, which names its dropdown.
const groupLabel = useGroupLabel()
const props = defineProps({
  modelValue: {
    type: [String, Number],
    default: null,
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  clearOnSelect: {
    type: Boolean,
    default: false,
  },
  clearable: {
    type: Boolean,
    default: false,
  },
  excludeUserGroups: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['update:modelValue', 'select'])
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const options = ref([])
const selectedUserGroup = ref(null)

const filteredOptions = computed(() =>
  props.excludeUserGroups.length
    ? options.value.filter(g => !props.excludeUserGroups.includes(g.userGroupID))
    : options.value,
)

const loading = ref(false)

let cancelCurrentRequest = null

function getOptionLabel(userGroup) {
  if (!userGroup) return ''
  return userGroup.name || userGroup.meta?.short || userGroup.handle || userGroup.userGroupID
}

async function fetchUserGroups() {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
    cancelCurrentRequest = null
  }

  loading.value = true
  try {
    const { response, cancel } = $SystemAPI.userGroupListCancellable({
      query: '',
      limit: 100,
      sort: 'name ASC',
    })
    cancelCurrentRequest = cancel

    const result = await response()
    options.value = result.set || []
  } catch (e) {
    if (e?.message !== 'canceled') {
      options.value = []
    }
  } finally {
    loading.value = false
    cancelCurrentRequest = null
  }
}

function onShow() {
  if (options.value.length === 0) {
    fetchUserGroups()
  }
}

function onSelect(value) {
  selectedUserGroup.value = value
  emit('update:modelValue', value?.userGroupID || null)

  if (value) {
    emit('select', value)
  }

  if (props.clearOnSelect && value) {
    setTimeout(() => {
      selectedUserGroup.value = null
      emit('update:modelValue', null)
    }, 0)
  }
}

async function loadUserGroupById(userGroupID) {
  if (!userGroupID || !$SystemAPI) return
  loading.value = true
  try {
    const userGroup = await $SystemAPI.userGroupRead({ userGroupID })
    selectedUserGroup.value = userGroup
    if (!options.value.find(g => g.userGroupID === userGroupID)) {
      options.value = [...options.value, userGroup]
    }
  } catch {
    // UserGroup not found or API error
  } finally {
    loading.value = false
  }
}

watch(
  () => props.modelValue,
  newVal => {
    if (newVal && (!selectedUserGroup.value || selectedUserGroup.value.userGroupID !== newVal)) {
      loadUserGroupById(newVal)
    } else if (!newVal) {
      selectedUserGroup.value = null
    }
  },
  { immediate: true },
)

onMounted(() => {
  fetchUserGroups()
  if (
    props.modelValue &&
    (!selectedUserGroup.value || selectedUserGroup.value.userGroupID !== props.modelValue)
  ) {
    loadUserGroupById(props.modelValue)
  }
})

onBeforeUnmount(() => {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
  }
})
</script>
