<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="enc-report">
    <CCardGrid v-if="loading" :max-columns="1" loading :skeletons="2" data-test-id="enc-loading" />

    <CEmptyState v-else-if="failed" data-test-id="enc-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <PanelBody v-else class="flex flex-col gap-3 lg:gap-4">
      <section v-for="g in groups" :key="g.key" :class="CARD" :data-test-id="`enc-${g.key}`">
        <header :class="HEAD">
          <CIconTile :icon="ICONS[g.key]" :hue="HUES[g.key]" tile="soft" size="sm" />
          <div class="flex-1 min-w-0">
            <h3 class="text-item-title">{{ $t(`${BASE}.groups.${g.key}.title`) }}</h3>
            <p class="text-caption whitespace-normal break-words">
              {{ $t(`${BASE}.groups.${g.key}.blurb`) }}
            </p>
          </div>
          <CPill :tone="g.tone" class="shrink-0" :data-test-id="`enc-${g.key}-chip`">
            {{ $t(`${BASE}.chips.${g.chip}`) }}
          </CPill>
        </header>
        <div
          v-for="r in g.rows"
          :key="r.key"
          class="flex flex-col sm:flex-row sm:items-start gap-1 sm:gap-3 px-4 py-3 border-b border-surface last:border-b-0"
          :data-test-id="`enc-row-${r.key}`"
        >
          <span :class="LABEL" class="sm:w-52 sm:shrink-0 sm:pt-0.5">
            {{ $t(`${BASE}.rows.${r.key}.label`) }}
          </span>
          <div class="flex-1 min-w-0">
            <span
              class="block text-sm font-medium whitespace-normal break-words"
              :class="{ 'text-muted-color': r.unknown }"
              data-test-id="enc-value"
            >
              {{ value(r) }}
            </span>
            <span
              v-if="note(r)"
              class="block mt-0.5 text-caption whitespace-normal break-words"
              data-test-id="enc-note"
            >
              {{ note(r) }}
            </span>
          </div>
        </div>
      </section>

      <div
        class="flex items-start gap-2.5 p-3 rounded-lg border border-surface bg-emphasis flex-wrap sm:flex-nowrap"
        data-test-id="enc-source"
      >
        <span
          class="w-6 h-6 shrink-0 grid place-items-center rounded-md bg-surface border border-surface text-muted-color"
        >
          <i class="pi pi-info-circle text-xs" aria-hidden="true" />
        </span>
        <span class="flex-1 min-w-0 text-description whitespace-normal break-words">
          {{ $t(`${BASE}.source`, { at: readAt }) }}
        </span>
        <Button
          v-if="canManage"
          as="router-link"
          :to="{ name: 'system.settings', hash: '#encryption' }"
          :label="$t(`${BASE}.admin`)"
          icon="pi pi-cog"
          severity="secondary"
          outlined
          size="small"
          class="shrink-0"
          data-test-id="enc-admin-link"
        />
      </div>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { encryption } from '../../config/encryption'
import { formatDate } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'

// Setup › Encryption: how the project's data is protected in transit and at
// rest. The server reports what its own configuration says; the rest is what
// the organisation declared in Admin › Settings, or not known. Read-only
// here, the same for every project.
defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const { CCardGrid, CEmptyState, CIconTile, CPill } = components

const BASE = 'project.console.encryption'
const CARD = 'bg-surface border border-surface rounded-xl shadow-sm overflow-hidden'
const HEAD = 'flex items-center gap-2.5 px-4 py-3 border-b border-surface'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const ICONS = { transit: 'pi pi-wifi', rest: 'pi pi-database' }
const HUES = { transit: 'blue', rest: 'green' }

const $SystemAPI = inject('$SystemAPI')
const { t, te, locale } = useI18n()
const rbac = useRBACStore()
const canManage = computed(() => rbac.can('system/', 'settings.manage'))

const report = ref(null)
const settings = ref(null)
const loading = ref(true)
const failed = ref(false)

onMounted(async () => {
  try {
    ;[report.value, settings.value] = await Promise.all([
      $SystemAPI.settingsEncryption(),
      $SystemAPI.settingsCurrent(),
    ])
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
})

const groups = computed(() => encryption(report.value, settings.value))

const readAt = computed(() => formatDate(report.value?.readAt, locale.value))

const value = r => {
  if (r.unknown) return t(`${BASE}.unknown`)
  if (r.declared) return r.declared
  return t(`${BASE}.rows.${r.key}.says.${r.says}`, r.params || {})
}

const note = r => {
  if (r.unknown) return ''
  if (r.declared) return t(`${BASE}.declared`)
  const key = `${BASE}.rows.${r.key}.notes.${r.note || r.says}`
  return te(key) ? t(key) : ''
}
</script>
