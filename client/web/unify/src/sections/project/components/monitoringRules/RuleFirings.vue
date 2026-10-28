<template>
  <CPanel data-test-id="mr-firings">
    <template #title>
      <span class="inline-flex items-center gap-2">
        {{ $t(`${F}.title`) }}
        <CCount v-if="firings.length" :value="firings.length" />
      </span>
    </template>

    <span v-if="failed" class="text-sm text-muted-color" data-test-id="mr-firings-failed">
      {{ $t(`${F}.loadFailed`) }}
    </span>
    <span
      v-else-if="loaded && !firings.length"
      class="text-description"
      data-test-id="mr-firings-empty"
    >
      {{ $t(`${F}.empty`) }}
    </span>

    <ul
      v-else-if="firings.length"
      class="flex flex-col rounded-lg border border-surface overflow-hidden"
    >
      <li
        v-for="f in firings"
        :key="f.id"
        class="flex flex-wrap items-center gap-3 px-3 py-2 border-b border-surface last:border-b-0"
        :data-test-id="`mr-firing-${f.id}`"
      >
        <div class="flex flex-col min-w-0 flex-1">
          <span class="text-sm font-medium text-color">{{ formatStamp(f.firedAt, locale) }}</span>
          <span class="text-xs text-muted-color">{{ relativeTime(f.firedAt, locale) }}</span>
        </div>
        <span class="text-xs font-semibold text-muted-color whitespace-nowrap">
          {{ $t(`${F}.events`, { count: f.events }, f.events) }}
        </span>
        <Button
          :label="$t(`${F}.evidence`)"
          icon="pi pi-file"
          size="small"
          severity="secondary"
          outlined
          :data-test-id="`mr-firing-evidence-${f.id}`"
          @click="opened = f"
        />
      </li>
    </ul>

    <EvidenceModal :project-id="projectId" :rule="rule" :firing="opened" @close="opened = null" />
  </CPanel>
</template>

<script setup>
import { inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { firingFromApi } from '../../config/monitoringRules'
import { formatStamp, relativeTime } from '../../utils/time'
import EvidenceModal from './EvidenceModal.vue'
import { components } from '@planetcrust/human-vue'

const { CCount, CPanel } = components

// A rule's latest firings, newest first, each opening the evidence behind it.
const props = defineProps({
  projectId: { type: String, required: true },
  rule: { type: Object, required: true },
})

const F = 'project.console.monitoringRules.firings'

const $SystemAPI = inject('$SystemAPI')
const { locale } = useI18n()

const firings = ref([])
const loaded = ref(false)
const failed = ref(false)
const opened = ref(null)

const load = async () => {
  failed.value = false
  try {
    const raw = await $SystemAPI.projectMonitoringRuleFirings({
      projectID: props.projectId,
      projectMonitoringRuleID: props.rule.id,
    })
    firings.value = (raw || []).map(firingFromApi)
  } catch {
    failed.value = true
  } finally {
    loaded.value = true
  }
}

watch(() => [props.rule.id, props.rule.fires], load, { immediate: true })
</script>
