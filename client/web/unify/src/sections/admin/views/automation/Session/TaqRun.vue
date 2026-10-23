<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('automation.sessions.taqRun.title') }}</span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <div v-else-if="run" class="flex flex-col h-full">
    <CViewContainer scroll width="sections">
      <CEditorSections resource="automation:session">
        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('automation.sessions.taqRun.info.title')"
          :description="$t('automation.sessions.taqRun.info.description')"
        >
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.automation') }}
              </span>
              <router-link
                :to="automationRoute(run)"
                class="text-primary hover:underline whitespace-normal break-words"
              >
                {{ automationLabel(run) }}
              </router-link>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.status') }}
              </span>
              <RunStatusPill :status="run.status" class="self-start" />
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.runID') }}
              </span>
              <span class="font-mono text-sm">{{ run.runID }}</span>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.startedBy') }}
              </span>
              <CUserAvatar
                :userID="run.startedBy"
                :name="actors.label(run.startedBy)"
                fallback="—"
                with-name
              />
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.startedAt') }}
              </span>
              <span>{{ locFullDateTime(run.startedAt) }}</span>
            </div>

            <div v-if="run.completedAt" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.completedAt') }}
              </span>
              <span>{{ locFullDateTime(run.completedAt) }} · {{ runDuration(run) }}</span>
            </div>

            <div v-if="run.entryPoint" class="flex flex-col gap-1" data-test-id="taq-run-trigger">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.trigger') }}
              </span>
              <span class="whitespace-normal break-words">
                {{ triggerLabel || run.entryPoint }}
              </span>
            </div>

            <div v-if="run.eventType" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.eventType') }}
              </span>
              <span class="font-mono text-sm">{{ run.eventType }}</span>
            </div>

            <div v-if="run.resourceType" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.taqRun.info.resourceType') }}
              </span>
              <span class="font-mono text-sm">{{ run.resourceType }}</span>
            </div>
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="run.error"
          id="error"
          icon="pi pi-exclamation-triangle"
          :title="$t('automation.sessions.taqRun.error.title')"
          :description="$t('automation.sessions.taqRun.error.description')"
        >
          <pre
            class="text-sm text-red-500 whitespace-pre-wrap break-all font-mono bg-highlight rounded p-3"
            >{{ run.error }}</pre
          >
        </CEditorSection>

        <CEditorSection
          id="steps"
          icon="pi pi-list"
          :title="$t('automation.sessions.taqRun.steps.title')"
          :description="$t('automation.sessions.taqRun.steps.description')"
        >
          <p v-if="!frames.length" class="text-sm text-muted-color">
            {{ $t('automation.sessions.taqRun.steps.none') }}
          </p>

          <ol v-else class="flex flex-col gap-2">
            <li
              v-for="f in frames"
              :key="f.id"
              class="flex flex-col gap-1 rounded border border-surface p-3"
              :data-test-id="`run-step-${f.handle || f.stepID}`"
            >
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-mono text-sm whitespace-normal break-words">
                  {{ f.handle || f.stepID }}
                </span>
                <CTypeChip v-if="f.kind" :label="f.kind" />
                <span class="ml-auto text-xs text-muted-color">
                  {{ runDuration({ startedAt: f.startedAt, completedAt: f.endedAt }) }}
                </span>
              </div>
              <span
                v-if="frameError(f)"
                class="text-sm text-red-500 font-mono whitespace-pre-wrap break-words"
              >
                {{ frameError(f) }}
              </span>
            </li>
          </ol>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions :back-to="{ name: 'automation.sessions' }">
      <Button
        :label="$t('automation.sessions.taqRun.openBuilder')"
        icon="pi pi-external-link"
        severity="secondary"
        @click="openBuilder"
      />
      <Button
        :label="$t('automation.sessions.taqRun.openTaq')"
        icon="pi pi-arrow-right"
        severity="secondary"
        @click="$router.push(automationRoute(run))"
      />
      <Button
        v-if="canStop"
        :label="$t('automation.sessions.taqRun.stop')"
        icon="pi pi-stop-circle"
        severity="danger"
        :loading="stopping"
        data-test-id="button-stop-run"
        @click="handleStop"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { useActors } from '@/sections/admin/components/Dashboard/useActors'
import { computed, inject, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, filters } from '@planetcrust/human-vue'
import { automationLabel, automationRoute, runDuration, runRoute } from './runs'
import RunStatusPill from './RunStatusPill.vue'

const { CUserAvatar, CEditorSection, CEditorSections, CTypeChip, CViewContainer } = components
const { locFullDateTime } = filters

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const actors = useActors(inject('$SystemAPI'))

const loading = ref(false)
const stopping = ref(false)
const run = ref(null)
const frames = ref([])
const canManageRuns = ref(false)
// The name of the trigger the run started from, read from the TAQ
const triggerLabel = ref('')

const canStop = computed(() => run.value && !run.value.completedAt && canManageRuns.value)

// A step's error is the server's error object, or its message alone
function frameError(f) {
  if (!f.error) return ''
  return typeof f.error === 'string' ? f.error : f.error.message || ''
}

function openBuilder() {
  window.open(`/taq/builder/${run.value.automationID}`, '_blank')
}

async function loadRun() {
  loading.value = true
  try {
    const r = await $AutomationAPI.runRead({ runID: route.params.runID })
    if (r.kind !== 'taq') {
      router.replace(runRoute(r))
      return
    }

    run.value = r
    actors.resolve([r.startedBy])

    // The TAQ names the run's trigger, and stopping takes executions.manage on
    // it while the run is unfinished
    const taq =
      r.entryPoint || !r.completedAt
        ? await $AutomationAPI.ngAutomationRead({ automationID: r.automationID }).catch(() => null)
        : null
    canManageRuns.value = !r.completedAt && !!taq?.canManageNgAutomationExecutions
    triggerLabel.value = taq?.triggers?.find(tr => tr.handle === r.entryPoint)?.meta?.short || ''

    // Steps are kept only for a traced or a failed run; none is an answer
    frames.value = await $AutomationAPI
      .ngAutomationExecutionTrace({ automationID: r.automationID, executionID: r.runID })
      .catch(() => [])
  } catch (e) {
    $toast.toastErrorHandler(t('notification.session.fetch.error'))(e)
    router.push({ name: 'automation.sessions' })
  } finally {
    loading.value = false
  }
}

async function handleStop() {
  stopping.value = true
  try {
    await $AutomationAPI.ngAutomationStopExecution({
      automationID: run.value.automationID,
      executionID: run.value.runID,
    })
    $toast.toastSuccess(t('notification.taq.stopRun.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.taq.stopRun.error'))(e)
  } finally {
    stopping.value = false
  }
  await loadRun()
}

onMounted(loadRun)
</script>
