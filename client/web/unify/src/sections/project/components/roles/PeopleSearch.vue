<template>
  <div class="flex flex-col gap-1.5">
    <IconField>
      <InputIcon :class="searching ? 'pi pi-spin pi-spinner' : 'pi pi-search'" />
      <InputText
        v-model="query"
        class="w-full"
        size="small"
        :placeholder="placeholder"
        :aria-label="placeholder"
        :data-test-id="testId"
      />
    </IconField>
    <div v-if="query.trim() && !searching && results.length" class="flex flex-col gap-1">
      <button
        v-for="u in results"
        :key="u.id"
        type="button"
        class="flex items-center gap-2.5 w-full px-2.5 py-1.5 rounded-lg border border-surface bg-surface text-left hover:bg-emphasis"
        :data-test-id="`${testId}-add-${u.id}`"
        @click="add(u)"
      >
        <span
          class="w-7 h-7 rounded-full grid place-items-center shrink-0 text-xs font-bold"
          :class="AVATAR"
        >
          {{ initials(u.name) }}
        </span>
        <span class="flex-1 min-w-0">
          <span class="block text-sm font-semibold text-color whitespace-normal break-words">
            {{ u.name }}
          </span>
          <span class="block text-xs text-muted-color whitespace-normal break-words">
            {{ describe(u) }}
          </span>
        </span>
        <span class="shrink-0 text-xs font-bold" :class="ADD">
          {{ $t('project.console.roles.people.add') }}
        </span>
      </button>
    </div>
    <p
      v-else-if="query.trim() && !searching && searched"
      class="text-xs text-muted-color px-1"
      :data-test-id="`${testId}-none`"
    >
      {{ $t('project.console.roles.people.noMatch') }}
    </p>
  </div>
</template>

<script setup>
import { inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { hue } from '@planetcrust/human-vue'
import { initials } from '../../config/projectRoles'

// Search over the system's people by name or email: the first five active
// ones not excluded, each added with a click.
const props = defineProps({
  placeholder: { type: String, default: '' },
  exclude: { type: Array, default: () => [] },
  describe: { type: Function, default: u => u.email },
  testId: { type: String, default: 'people-search' },
})

const emit = defineEmits(['add'])

const RESULTS = 5
const AVATAR = [hue('purple').bg, hue('purple').text].join(' ')
const ADD = hue('purple').text

const { t } = useI18n()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')

const query = ref('')
const results = ref([])
const searching = ref(false)
const searched = ref(false)

let timer = null
let seq = 0

const search = async q => {
  const mine = ++seq
  searching.value = true
  try {
    const { set = [] } = await $SystemAPI.userList({ query: q, limit: RESULTS * 3, sort: 'name' })
    if (mine !== seq) return
    const held = new Set(props.exclude.map(String))
    results.value = (set || [])
      .filter(u => !u.suspendedAt && !held.has(String(u.userID)))
      .slice(0, RESULTS)
      .map(u => ({
        id: String(u.userID),
        name: u.name || u.username || u.email || String(u.userID),
        email: u.email || '',
      }))
    searched.value = true
  } catch (err) {
    if (mine === seq) $toast?.toastErrorHandler(t('project.console.roles.people.searchFailed'))(err)
  } finally {
    if (mine === seq) searching.value = false
  }
}

watch(query, q => {
  clearTimeout(timer)
  searched.value = false
  results.value = []
  if (!q.trim()) {
    seq++
    searching.value = false
    return
  }
  timer = setTimeout(() => search(q.trim()), 250)
})

const add = user => {
  emit('add', user)
  query.value = ''
}
</script>
