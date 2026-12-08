<template>
  <div class="flex flex-col gap-4" data-testid="agent-safety">
    <CLoadingState v-if="loading" />

    <CNotice v-else-if="failed" tone="negative" class="!my-0" data-testid="agent-safety-failed">
      {{ $t(`${T}.loadFailed`) }}
    </CNotice>

    <template v-else-if="safety">
      <section class="flex flex-col gap-2" data-testid="agent-safety-platform">
        <h3 class="text-xs font-semibold uppercase tracking-wide text-muted-color">
          {{ $t(`${T}.platform`) }}
        </h3>
        <ul class="flex flex-col gap-2">
          <li class="flex items-start gap-2.5 rounded-lg border border-surface px-3 py-2.5">
            <i class="pi pi-shield mt-0.5 text-sm text-muted-color" />
            <span class="flex-1 min-w-0 flex flex-col gap-0.5">
              <span class="text-item-title">{{ $t(`${T}.injection.label`) }}</span>
              <span class="text-caption">{{ $t(`${T}.injection.hint`) }}</span>
            </span>
            <CPill tone="positive">{{ $t(`${T}.on`) }}</CPill>
          </li>
          <li
            class="flex items-start gap-2.5 rounded-lg border border-surface px-3 py-2.5"
            data-testid="agent-safety-classifier"
          >
            <i class="pi pi-eye mt-0.5 text-sm text-muted-color" />
            <span class="flex-1 min-w-0 flex flex-col gap-0.5">
              <span class="text-item-title">
                {{ $t(`${T}.classifier.label`) }}
              </span>
              <span class="text-caption whitespace-normal break-words">
                {{
                  safety.inputClassifier
                    ? $t(`${T}.classifier.on`, { provider: safety.inputClassifier })
                    : $t(`${T}.classifier.off`)
                }}
              </span>
            </span>
            <CPill :tone="safety.inputClassifier ? 'positive' : 'neutral'">
              {{ $t(`${T}.${safety.inputClassifier ? 'on' : 'off'}`) }}
            </CPill>
          </li>
        </ul>
      </section>

      <section class="flex flex-col gap-2" data-testid="agent-safety-project">
        <h3 class="text-xs font-semibold uppercase tracking-wide text-muted-color">
          {{ $t(`${T}.project`) }}
        </h3>
        <p v-if="!projectId" class="text-caption" data-testid="agent-safety-global">
          {{ $t(`${T}.global`) }}
        </p>
        <p
          v-else-if="!safety.enforcements.length"
          class="text-caption"
          data-testid="agent-safety-none"
        >
          {{ $t(`${T}.none`) }}
        </p>
        <ul v-else class="flex flex-col gap-2">
          <li
            v-for="e in safety.enforcements"
            :key="e.runtimeEnforcementID"
            class="flex flex-col gap-1.5 rounded-lg border border-surface px-3 py-2.5"
            :data-testid="`agent-safety-enforcement-${e.runtimeEnforcementID}`"
          >
            <div class="flex flex-wrap items-start gap-2">
              <CNewTabLink
                :to="registerLink(e)"
                class="flex-1 min-w-0 text-item-title hover:underline whitespace-normal break-words"
              >
                {{ e.title || $t(`${RE}.untitled`) }}
              </CNewTabLink>
              <CPill :tone="STATUS_TONE[e.status] || 'neutral'">
                {{ $t(`${RE}.statuses.${e.status}`) }}
              </CPill>
            </div>
            <div class="flex flex-wrap items-center gap-1.5">
              <CTypeChip>{{ $t(`${RE}.stages.${e.stage}.short`) }}</CTypeChip>
              <CTypeChip>{{ $t(`${RE}.checkKinds.${e.kind}.short`) }}</CTypeChip>
              <CTypeChip>{{ $t(`${RE}.actions.${e.action}.short`) }}</CTypeChip>
            </div>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { inject, ref, watch } from 'vue'

// What checks an agent's turns, read only: the platform's own input screening
// and the runtime enforcements of its project that name the agent, each
// linking to its panel in Govern › Runtime Enforcement.
const props = defineProps({
  agentId: { type: String, required: true },
  projectId: { type: String, default: '' },
})

const { CLoadingState, CNewTabLink, CNotice, CPill, CTypeChip } = components

const T = 'agent.editor.safety'
const RE = 'project.console.runtimeEnforcement'
const STATUS_TONE = { active: 'positive', draft: 'neutral', paused: 'attention' }

const $SystemAPI = inject('$SystemAPI')

const safety = ref(null)
const loading = ref(false)
const failed = ref(false)

const load = async agentID => {
  safety.value = null
  failed.value = false
  if (!agentID || agentID === '0') return
  loading.value = true
  try {
    safety.value = await $SystemAPI.agentSafety({ agentID })
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.agentId, load, { immediate: true })

const registerLink = e => ({
  name: 'project.stage',
  params: { projectId: String(e.projectID), stage: 'govern', section: 'runtimeEnforcement' },
  query: { panel: String(e.runtimeEnforcementID) },
})
</script>
